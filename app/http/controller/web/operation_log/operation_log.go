package operation_log

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"
	"yj/app/global/consts"
	"yj/app/global/variable"
	"yj/app/http/controller/web/common"
	"yj/app/http/validator/web/ope_log"
	"yj/app/model"
	"yj/app/model/ope_log_model"
	"yj/app/service/operation"
	"yj/app/utils/operation_redis"
	"yj/app/utils/response"
	"yj/app/utils/tools"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type ConciseXMSLog struct {
	System      string      `bson:"system"`    //系统--系统
	SystemCN    string      `bson:"system_cn"` //系统
	Platform    string      `bson:"platform"`
	UserId      int64       `bson:"user_id"`
	Nickname    string      `bson:"nickname"` //昵称--操作人
	Mobile      string      `bson:"mobile"`   //账号--账号
	Url         string      `bson:"url"`
	Ip          string      `bson:"ip"`
	Api         string      `bson:"api"`
	HttpMethod  string      `bson:"http_method"`
	RequestData interface{} `bson:"request_data"` //请求数据
	Content     string      `bson:"content"`
	OperateType string      `bson:"operate_type"` //增删改查
	OperateTime time.Time   `bson:"operate_time"`
	CreatedAt   time.Time   `bson:"created_at"` // 时间日期
}

type InfoId struct {
	ID string `json:"_id"`
}

// AddLog 插入数据（增）
func AddLog(redisData *model.LogRedisInfo) {
	// 获取数据库和集合
	collection := variable.MongoClient.Collection("log_info")

	//格式化数据
	ConciseData := model.FormatConciseData(redisData)

	// 插入数据到 MongoDB
	insertResult, err := collection.InsertOne(context.Background(), ConciseData)
	if err != nil {
		SystemCN := common.GetSystemCN(redisData.System) //系统类型
		fmt.Println(SystemCN+"保存错误", err.Error())
		return
	}

	operation.AddConciseLog(insertResult.InsertedID, redisData)
}

// XMSAddLog 插入纤模社数据（增）
func XMSAddLog(redisData *model.LogXMSInfo) {
	// 获取数据库和集合
	collection := variable.MongoClient.Collection("log_xms_info")
	// 解析字符串为 time.Time
	parsedTime, err := time.Parse(time.DateTime, redisData.OperateTime)
	if err != nil {
		fmt.Println("解析时间失败:", err)
		parsedTime = time.Now().Add(8 * time.Hour)
	}
	ConciseData := ConciseXMSLog{
		System:      redisData.System,
		SystemCN:    redisData.SystemCN,
		Platform:    redisData.Platform,
		UserId:      redisData.UserId,
		Nickname:    redisData.Nickname,
		Mobile:      redisData.Mobile,
		Url:         redisData.Url,
		Ip:          redisData.Ip,
		Api:         redisData.Api,
		HttpMethod:  redisData.HttpMethod,
		RequestData: redisData.RequestData,
		Content:     redisData.Content,
		OperateType: redisData.OperateType,
		OperateTime: parsedTime,
		CreatedAt:   redisData.CreatedAt,
	}

	// 插入数据到 MongoDB
	_, err = collection.InsertOne(context.Background(), ConciseData)
	if err != nil {
		fmt.Println("纤模社保存错误", err.Error())
		return
	}

}

// DetailLogList 查询数据（查）
func DetailLogList(cxt *gin.Context) {
	req := new(ope_log.ListReq)
	if err := cxt.ShouldBind(&req); err != nil {
		// 将表单参数验证器出现的错误直接交给错误翻译器统一处理即可
		response.ValidatorError(cxt, err)
		return
	}

	ids := operation.ScreeningLog(req) //筛查数据
	if ids == nil {
		response.Err(cxt, 200, "没有数据", "")
		return
	}
	// 构建查询条件
	filter := bson.M{
		"info_id": bson.M{
			"$in": ids, // 使用 $in 查询 info_id 是否在指定的数组内
		},
	}

	skip, pageSize := tools.Paging(req.Page, req.PageSize)
	//排序
	Sort := bson.M{
		"operate_time": -1,
	}

	// 分页
	findOptions := options.Find().
		SetSkip(skip).
		SetLimit(pageSize).
		SetSort(Sort) //对查询结果进行降序排序，入参为1升序，入参-1降序

	results, err := ope_log_model.MongoFind("log_concise", filter, findOptions) //查询
	if err != nil {
		response.Err(cxt, 400, err.Error(), "")
		return
	}

	for i, value := range results {
		operateTime, _ := value["operate_time"].(primitive.DateTime) // 日志时间
		createdAt, _ := value["created_at"].(primitive.DateTime)     // 创建时间
		// 转换为 time.Time
		ot := operateTime.Time()
		ct := createdAt.Time()
		// 减去 8 小时
		ot = ot.Add(-8 * time.Hour)
		ct = ct.Add(-8 * time.Hour)
		// 格式化为 "2006-01-02 15:04:05"（Go 的固定时间格式）
		operateTimes := ot.Format("2006-01-02 15:04:05")
		createdAts := ct.Format("2006-01-02 15:04:05")
		results[i]["operate_time"] = operateTimes
		results[i]["created_at"] = createdAts
	}
	count := ope_log_model.MongoCount(cxt, "log_concise", filter) //总数量
	response.Success(cxt, consts.CurdStatusOkMsg, gin.H{
		"count":  count,
		"page":   req.Page,
		"result": results,
	})

}

// ZNGLogList 智能柜数据（查）
func ZNGLogList(cxt *gin.Context) {
	req := new(ope_log.AdminReq)
	if err := cxt.ShouldBind(&req); err != nil {
		// 将表单参数验证器出现的错误直接交给错误翻译器统一处理即可
		response.ValidatorError(cxt, err)
		return
	}

	count, results, err := operation.LogList(cxt, req, "CABINET")
	if err != nil {
		response.Fail(cxt, consts.FilesUploadFailCode, err.Error(), "")
		return
	}

	response.Success(cxt, consts.CurdStatusOkMsg, gin.H{
		"count":  count,
		"page":   req.Page,
		"result": results,
	})
}

// WSGLogList 卫生柜数据（查）
func WSGLogList(cxt *gin.Context) {
	req := new(ope_log.AdminReq)
	if err := cxt.ShouldBind(&req); err != nil {
		// 将表单参数验证器出现的错误直接交给错误翻译器统一处理即可
		response.ValidatorError(cxt, err)
		return
	}

	count, results, err := operation.LogList(cxt, req, "HYGIENE")
	if err != nil {
		response.Fail(cxt, consts.FilesUploadFailCode, err.Error(), "")
		return
	}

	response.Success(cxt, consts.CurdStatusOkMsg, gin.H{
		"count":  count,
		"page":   req.Page,
		"result": results,
	})
}

// LBJLogList 落杯机数据（查）
func LBJLogList(cxt *gin.Context) {
	req := new(ope_log.AdminReq)
	if err := cxt.ShouldBind(&req); err != nil {
		// 将表单参数验证器出现的错误直接交给错误翻译器统一处理即可
		response.ValidatorError(cxt, err)
		return
	}

	count, results, err := operation.LogList(cxt, req, "DROP_CUP")
	if err != nil {
		response.Fail(cxt, consts.FilesUploadFailCode, err.Error(), "")
		return
	}

	response.Success(cxt, consts.CurdStatusOkMsg, gin.H{
		"count":  count,
		"page":   req.Page,
		"result": results,
	})
}

// XMSLogList 查询数据（查）
func XMSLogList(cxt *gin.Context) {
	req := new(ope_log.AdminReq)
	if err := cxt.ShouldBind(&req); err != nil {
		// 将表单参数验证器出现的错误直接交给错误翻译器统一处理即可
		response.ValidatorError(cxt, err)
		return
	}

	// 构建查询条件（如果为空则查询所有文档）
	filter := bson.M{
		"system": "XianMoShe",
		"content": bson.M{
			"$ne": "",
		},
	}

	if req.StartTimeStr != "" && req.EndTimeStr != "" {
		// 解析时间字符串
		startTime, err := time.Parse(time.DateTime, req.StartTimeStr)
		if err != nil {
			fmt.Println("解析开始时间失败:", err)
		}
		endTime, err := time.Parse(time.DateTime, req.EndTimeStr)
		if err != nil {
			fmt.Println("解析结束时间失败:", err)
		}
		filter["operate_time"] = bson.M{
			"$gte": startTime, // 大于等于开始时间
			"$lt":  endTime,   // 小于结束时间
		}
	}

	skip, pageSize := tools.Paging(req.Page, req.Limit)
	//排序
	Sort := bson.M{
		"_id": -1,
	}
	// 分页
	findOptions := options.Find().
		SetSkip(skip).
		SetLimit(pageSize).
		SetSort(Sort) //对查询结果进行降序排序，入参为1升序，入参-1降序

	results, err := ope_log_model.MongoFind("log_xms_info", filter, findOptions) //查询
	if err != nil {
		response.Fail(cxt, consts.FilesUploadFailCode, err.Error(), "")
		return
	}
	count := ope_log_model.MongoCount(cxt, "log_xms_info", filter) //总数量
	response.Success(cxt, consts.CurdStatusOkMsg, gin.H{
		"count":  count,
		"page":   req.Page,
		"result": results,
	})
}

// ModifyInfo 查询数据（查）
func ModifyInfo(cxt *gin.Context) {
	// 获取请求数据
	req := new(ope_log.ViewReq)
	if err := cxt.ShouldBind(&req); err != nil {
		// 如果绑定失败，返回验证错误
		response.ValidatorError(cxt, err)
		return
	}

	// 使用字符串 ID 转换为 ObjectID
	objectId, err := primitive.ObjectIDFromHex(req.InfoId)
	if err != nil {
		response.Err(cxt, 200, "对象ID无效", "")
		fmt.Println("对象ID无效:", err)
		return
	}
	filter := bson.M{
		"_id": objectId,
		//"system": req.System,
	}

	// 查询数据库，获取日志记录
	results, err := ope_log_model.MongoFindOne("log_info", filter)
	if err != nil {
		response.Err(cxt, 400, err.Error(), "")
		return
	}
	TableName := results.System + "_" + results.TableName
	// 获取映射数据
	data, exists := C.Get(TableName)
	if !exists {
		response.Err(cxt, 200, "表单映射不存在", "")
		return
	}
	result := operation.MappingCN(data, results)
	if result == nil {
		response.Err(cxt, 200, "映射数据格式无效", "")
		return
	}
	response.Success(cxt, consts.CurdStatusOkMsg, gin.H{
		"result": result, // 返回处理后的字段映射结果
	})
}

func ExecuteLog() {
	waitingTime := variable.ConfigYml.GetString("Redis.WaitingTime") // 设置队列等待时间
	seconds, _ := strconv.Atoi(waitingTime)                          // 将字符串转换为整数

	for {
		continueInnerLoop := true
		for continueInnerLoop {
			err := variable.MgClient.Ping(context.Background(), readpref.Primary())
			if err != nil {
				//fmt.Println("Ping 问题")
				log.Fatal(err)
			}
			// 获取 Redis 数据
			redisZNGData := operation_redis.GetZNGRedisInfo()
			redisXMSData := operation_redis.GetXMSRedisInfo()
			redisWSGData := operation_redis.GetWSGRedisInfo()
			redisLBJData := operation_redis.GetLBJRedisInfo()

			// 如果两个数据都为空，退出内层循环
			if redisZNGData == "" && redisXMSData == "" && redisWSGData == "" && redisLBJData == "" {
				continueInnerLoop = false
				break
			}

			// 处理智能柜数据
			if redisZNGData != "" {
				ZNGData, err := operation.RedisZNGJson(redisZNGData)
				if err != nil {
					log.Printf("处理智能柜数据时发生错误: %v\n", err)
				}
				if ZNGData != nil {
					AddLog(ZNGData)
				}
			}

			// 处理纤模社数据
			if redisXMSData != "" {
				XMSData, err := operation.RedisXMSJson(redisXMSData)
				if err != nil {
					log.Printf("处理纤模社数据时发生错误: %v\n", err)
				} else {
					XMSAddLog(XMSData)
				}
			}

			// 处理卫生柜数据
			if redisWSGData != "" {
				WSGData, err := operation.RedisWSGJson(redisWSGData)
				if err != nil {
					log.Printf("处理卫生柜数据时发生错误: %v\n", err)
				}
				if WSGData != nil {
					AddLog(WSGData)
				}
			}

			// 处理落杯机数据
			if redisLBJData != "" {
				LBJData, err := operation.RedisLBJJson(redisLBJData)
				if err != nil {
					log.Printf("处理落杯机数据时发生错误: %v\n", err)
				}
				if LBJData != nil {
					AddLog(LBJData)
				}
			}
		}

		// 外层循环等待
		log.Printf("Redis 数据为空，等待 %d 秒。\n", seconds)
		time.Sleep(time.Duration(seconds) * time.Second)
	}
}

// PingClient Ping连接
func PingClient(cxt *gin.Context) {
	if variable.MgClient == nil {
		response.Success(cxt, "Mongo客户端未初始化", "")
		return
	}
	err := variable.MgClient.Ping(cxt, readpref.Primary())
	if err != nil {
		response.Success(cxt, "Mongo服务不在线", "")
	} else {
		response.Success(cxt, "Mongo服务在线", "")
	}
}
