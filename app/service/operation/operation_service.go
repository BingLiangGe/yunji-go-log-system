package operation

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"yj/app/global/variable"
	"yj/app/http/controller/web/common"
	"yj/app/model"
	"yj/app/model/ope_log_model"
)

type ConciseLog struct {
	InfoId            interface{} `bson:"info_id"`             //日志信息ID
	System            string      `bson:"system"`              //系统
	SystemCN          string      `bson:"system_cn"`           //系统
	Operator          string      `bson:"operator"`            //操作人
	Account           string      `bson:"account"`             //账号
	BelongTo          string      `bson:"belong_to"`           //所属单位
	Menu              string      `bson:"menu"`                //菜单
	ApiOperation      string      `bson:"api_operation"`       //接口名称
	RequestMappingUri string      `bson:"request_mapping_uri"` //接口地址
	Content           string      `bson:"content"`             //操作内容
	Ip                string      `bson:"ip"`
	RelativeUri       string      `bson:"relative_uri"` //日志key
	OperateType       string      `bson:"operate_type"` //增删改查
	OperateTime       time.Time   `bson:"operate_time"` //操作时间
	AspectTime        int         `bson:"aspect_time"`  //切面时间
	CostTime          int         `bson:"cost_time"`    //总消耗时间
	CreatedAt         time.Time   `bson:"created_at"`   //时间日期直接按照字符串处理即可
}

// AddConciseLog 插入简化日志
func AddConciseLog(ID interface{}, redisData *model.LogRedisInfo) {
	// 获取数据库和集合
	collection := variable.MongoClient.Collection("log_concise")
	OperateTypeCN := "【" + common.GetOperateTypeCN(redisData.OperateType) + "】" //操作类型
	SystemCN := common.GetSystemCN(redisData.System)                            //系统类型
	Menu := common.FilterString(redisData.Api)                                  //过滤字眼

	// 解析字符串为 time.Time
	parsedTime, err := time.Parse(time.DateTime, redisData.OperateTime)
	if err != nil {
		fmt.Println("解析时间失败:", err)
		parsedTime = time.Now().Add(8 * time.Hour)
	}

	ConciseData := ConciseLog{
		InfoId:            ID,
		SystemCN:          SystemCN,
		System:            redisData.System,
		Operator:          redisData.Nickname,
		Account:           redisData.Username,
		BelongTo:          redisData.BelongTo,
		Menu:              redisData.Api,
		ApiOperation:      redisData.ApiOperation,
		RequestMappingUri: redisData.RequestMappingUri,
		Content:           OperateTypeCN + Menu,
		Ip:                redisData.Ip,
		RelativeUri:       redisData.RelativeUri,
		OperateType:       redisData.OperateType,
		OperateTime:       parsedTime,
		AspectTime:        redisData.AspectTime,
		CostTime:          redisData.CostTime,
		CreatedAt:         time.Now().Add(8 * time.Hour),
	}
	// 插入数据到 MongoDB
	_, err = collection.InsertOne(context.Background(), ConciseData)
	if err != nil {
		fmt.Println("保存简化数据错误", err.Error())
		return
	}

}

// RedisZNGJson 数据转换
func RedisZNGJson(res string) (*model.LogRedisInfo, error) {
	// 截取字符串，去掉开头的非JSON部分
	// 这里我们假设第一个'{'是JSON数据的开始
	startIndex := strings.Index(res, "{")
	if startIndex == -1 {
		fmt.Println("智能柜没有找到JSON数据的开始标记 '{'")
		return nil, nil
	}
	jsonStr := res[startIndex:]

	// 创建LogInfo实例
	var Response *model.LogRedisInfo

	// 解析JSON
	err := json.Unmarshal([]byte(jsonStr), &Response)
	if err != nil {
		fmt.Println("智能柜源数据:", res)
		fmt.Println("解析智能柜JSON时出错:", err.Error())
		return nil, err
	}

	//拦截过来的字典数据
	S := "SysDictDataController"
	if strings.Contains(Response.ClassMethod, S) {
		return nil, nil
	}

	Response.MenuLength = len(Response.MenuNameList)
	Response.CreatedAt = time.Now().Add(8 * time.Hour)
	return Response, nil
}

// RedisXMSJson 数据转换
func RedisXMSJson(res string) (*model.LogXMSInfo, error) {
	// 创建LogInfo实例
	var Response *model.LogXMSInfo

	// 解析JSON
	err := json.Unmarshal([]byte(res), &Response)
	if err != nil {
		fmt.Println("纤模社源数据:", res)
		fmt.Println("解析纤模社JSON时出错:", err.Error())
		return nil, err

	}
	if Response.Platform != "ADMIN" && Response.Platform != "SELLER" {
		Date, _ := ope_log_model.MysqlFindOne(Response.Api)
		Response.Content = Date.Content
		Response.OperateType = Date.OperateType
	}

	SystemCN := common.GetSystemCN(Response.System) //系统类型
	Response.SystemCN = SystemCN
	Response.CreatedAt = time.Now().Add(8 * time.Hour)
	return Response, nil
}

// RedisWSGJson 数据转换
func RedisWSGJson(res string) (*model.LogRedisInfo, error) {
	// 截取字符串，去掉开头的非JSON部分
	// 这里我们假设第一个'{'是JSON数据的开始
	startIndex := strings.Index(res, "{")
	if startIndex == -1 {
		fmt.Println("卫生柜没有找到JSON数据的开始标记 '{'")
		return nil, nil
	}
	jsonStr := res[startIndex:]

	// 创建LogInfo实例
	var Response *model.LogRedisInfo

	// 解析JSON
	err := json.Unmarshal([]byte(jsonStr), &Response)
	if err != nil {
		fmt.Println("卫生柜源数据:", res)
		fmt.Println("解析卫生柜JSON时出错:", err.Error())
		return nil, err
	}

	//拦截过来的字典数据
	S := "SysDictDataController"
	if strings.Contains(Response.ClassMethod, S) {
		return nil, nil
	}

	Response.MenuLength = len(Response.MenuNameList)
	Response.CreatedAt = time.Now().Add(8 * time.Hour)
	return Response, nil
}

// RedisLBJJson 数据转换
func RedisLBJJson(res string) (*model.LogRedisInfo, error) {
	// 截取字符串，去掉开头的非JSON部分
	// 这里我们假设第一个'{'是JSON数据的开始
	startIndex := strings.Index(res, "{")
	if startIndex == -1 {
		fmt.Println("落杯机没有找到JSON数据的开始标记 '{'")
		return nil, nil
	}
	jsonStr := res[startIndex:]

	// 创建LogInfo实例
	var Response *model.LogRedisInfo

	// 解析JSON
	err := json.Unmarshal([]byte(jsonStr), &Response)
	if err != nil {
		fmt.Println("落杯机源数据:", res)
		fmt.Println("解析落杯机JSON时出错:", err.Error())
		return nil, err
	}

	//拦截过来的字典数据
	S := "SysDictDataController"
	if strings.Contains(Response.ClassMethod, S) {
		return nil, nil
	}

	Response.MenuLength = len(Response.MenuNameList)
	Response.CreatedAt = time.Now().Add(8 * time.Hour)

	return Response, nil
}
