package ope_log_model

import (
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"time"
	"yj/app/global/variable"
	"yj/app/model"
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

type OperateApi struct {
	Platform    string    `gorm:"column:platform" json:"platform"` //系统--系统
	Api         string    `gorm:"column:api" json:"api"`
	OperateType string    `gorm:"column:operate_type" json:"operate_type"` //增删改查
	Content     string    `gorm:"column:content" json:"content"`
	CreatedAt   time.Time `bson:"created_at"` // 时间日期
}

func MongoFind(tableName string, filter bson.M, findOptions *options.FindOptions) ([]bson.M, error) {
	collection := variable.MongoClient.Collection(tableName) // 表名

	// 执行查询
	cursor, err := collection.Find(context.Background(), filter, findOptions)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background()) // 确保在函数返回前关闭游标

	// 遍历游标并处理结果
	var results []bson.M
	if err = cursor.All(context.Background(), &results); err != nil {
		return nil, err
	}
	return results, nil
}

func MongoAggregate(tableName string, pipeline mongo.Pipeline) ([]bson.M, error) {
	collection := variable.MongoClient.Collection(tableName) // 表名

	cursor, err := collection.Aggregate(context.Background(), pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background()) // 确保在函数返回前关闭游标

	// 遍历游标并处理结果
	var results []bson.M
	if err = cursor.All(context.Background(), &results); err != nil {
		return nil, err
	}
	return results, nil
}

// 定义结构体，用于接收 _id 字段
type IDResult struct {
	ID interface{} `bson:"_id"` // 对应 MongoDB 的 _id 字段
}

func MongoFindId(tableName string, filter bson.M, findOptions *options.FindOptions) ([]IDResult, error) {
	collection := variable.MongoClient.Collection(tableName) // 表名

	// 设置只返回 _id 字段
	if findOptions == nil {
		findOptions = options.Find()
	}
	findOptions.SetProjection(bson.M{"_id": 1}) // 只返回 _id 字段

	// 执行查询
	cursor, err := collection.Find(context.Background(), filter, findOptions)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background()) // 确保在函数返回前关闭游标

	// 遍历游标并处理结果
	var results []IDResult
	if err = cursor.All(context.Background(), &results); err != nil {
		return nil, err
	}
	return results, nil
}

func MongoFindOne(tableName string, filter bson.M) (model.ConciseFormat, error) {
	collection := variable.MongoClient.Collection(tableName) // 表名

	var result model.ConciseFormat

	err := collection.FindOne(context.TODO(), filter).Decode(&result)
	return result, err
}

func MongoCount(cxt *gin.Context, tableName string, filter bson.M) int64 {
	collection := variable.MongoClient.Collection(tableName) // 表名
	// 使用 CountDocuments 查询总数
	count, err := collection.CountDocuments(cxt, filter)
	if err != nil {
		fmt.Println("查询总数量失败", err)
		return 0
	}
	return count

}

func MysqlFindOne(Api string) (list OperateApi, err error) {
	err = variable.GormDbMysql.Debug().
		Where("api = ?", Api).
		First(&list).Error
	return
}
