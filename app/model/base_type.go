package model

import (
	"fmt"
	"go.mongodb.org/mongo-driver/bson"
	"time"
)

type LogRedisInfo struct {
	Success           bool          `bson:"success"` //
	Ip                string        `bson:"ip"`
	Url               string        `bson:"url"`
	RequestMapping    string        `bson:"request_mapping"`
	HttpMethod        string        `bson:"http_method"`
	ClassMethod       string        `bson:"class_method"`
	RequestId         string        `bson:"request_id"`    //请求数据唯一ID 和响应数据同一个ID
	RequestData       bson.M        `bson:"request_data"`  //请求数据
	ResponseData      bson.M        `bson:"response_data"` // 响应数据
	Api               string        `bson:"api"`
	ApiOperation      string        `bson:"api_operation"`
	Username          string        `bson:"username"`     //账号--账号
	Nickname          string        `bson:"nickname"`     //昵称--操作人
	BelongTo          string        `bson:"belong_to"`    //所属单位--所属单位
	System            string        `bson:"system"`       //系统--系统
	RelativeUri       string        `bson:"relative_uri"` //日志key
	TableName         string        `bson:"table_name"`   //表名
	MenuNameList      []interface{} `bson:"menu_name_list"`
	MenuLength        int           `bson:"menu_length"`
	RequestUri        string        `bson:"request_uri"`
	RequestMappingUri string        `bson:"request_mapping_uri"`
	RequestBasePath   string        `bson:"request_base_path"`
	RequestType       string        `bson:"request_type "`
	OperateType       string        `bson:"operate_type"` //增删改查
	OperateTime       string        `bson:"operate_time"`
	AspectTime        int           `bson:"aspect_time"` // 切面时间
	CostTime          int           `bson:"cost_time"`   // 总消耗时间
	CreatedAt         time.Time     `bson:"created_at"`  // 时间日期直接按照字符串处理即可
}

type LogXMSInfo struct {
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
	OperateTime string      `bson:"operate_time"`
	CreatedAt   time.Time   `bson:"created_at"` // 时间日期
}

type ConciseFormat struct {
	Success           bool          `bson:"success"` //
	Ip                string        `bson:"ip"`
	Url               string        `bson:"url"`
	RequestMapping    string        `bson:"request_mapping"`
	HttpMethod        string        `bson:"http_method"`
	ClassMethod       string        `bson:"class_method"`
	RequestId         string        `bson:"request_id"`    //请求数据唯一ID 和响应数据同一个ID
	RequestData       bson.M        `bson:"request_data"`  //请求数据
	ResponseData      bson.M        `bson:"response_data"` // 响应数据
	Api               string        `bson:"api"`
	ApiOperation      string        `bson:"api_operation"`
	Username          string        `bson:"username"`     //账号--账号
	Nickname          string        `bson:"nickname"`     //昵称--操作人
	BelongTo          string        `bson:"belong_to"`    //所属单位--所属单位
	System            string        `bson:"system"`       //系统--系统
	RelativeUri       string        `bson:"relative_uri"` //日志key
	TableName         string        `bson:"table_name"`   //表名
	MenuNameList      []interface{} `bson:"menu_name_list"`
	MenuLength        int           `bson:"menu_length"`
	RequestUri        string        `bson:"request_uri"`
	RequestMappingUri string        `bson:"request_mapping_uri"`
	RequestBasePath   string        `bson:"request_base_path"`
	RequestType       string        `bson:"request_type "`
	OperateType       string        `bson:"operate_type"` //增删改查
	OperateTime       time.Time     `bson:"operate_time"`
	AspectTime        int           `bson:"aspect_time"` // 切面时间
	CostTime          int           `bson:"cost_time"`   // 总消耗时间
	CreatedAt         time.Time     `bson:"created_at"`  // 时间日期直接按照字符串处理即可
}

func FormatConciseData(redisData *LogRedisInfo) (ConciseData ConciseFormat) {
	parsedTime, err := time.Parse(time.DateTime, redisData.OperateTime)
	if err != nil {
		fmt.Println("解析时间失败:", err)
		parsedTime = time.Now().Add(8 * time.Hour)
	}
	ConciseData = ConciseFormat{
		Success:           redisData.Success,
		Ip:                redisData.Ip,
		Url:               redisData.Url,
		RequestMapping:    redisData.RequestMapping,
		HttpMethod:        redisData.HttpMethod,
		ClassMethod:       redisData.ClassMethod,
		RequestId:         redisData.RequestId,
		RequestData:       redisData.RequestData,
		ResponseData:      redisData.ResponseData,
		Api:               redisData.Api,
		ApiOperation:      redisData.ApiOperation,
		Username:          redisData.Username,
		Nickname:          redisData.Nickname,
		BelongTo:          redisData.BelongTo,
		System:            redisData.System,
		RelativeUri:       redisData.RelativeUri,
		TableName:         redisData.TableName,
		MenuNameList:      redisData.MenuNameList,
		MenuLength:        redisData.MenuLength,
		RequestUri:        redisData.RequestUri,
		RequestMappingUri: redisData.RequestMappingUri,
		RequestBasePath:   redisData.RequestBasePath,
		RequestType:       redisData.RequestType,
		OperateType:       redisData.OperateType,
		OperateTime:       parsedTime,
		AspectTime:        redisData.AspectTime,
		CostTime:          redisData.CostTime,
		CreatedAt:         redisData.CreatedAt,
	}
	return ConciseData
}
