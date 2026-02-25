package common

import (
	"context"
	"fmt"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"time"
	"yj/app/global/variable"
)

// StartIndex 启动索引
func StartIndex() {
	//简化表-索引
	logConcise := variable.MongoClient.Collection("log_concise")
	LogConciseIndex(logConcise)
	//外来数据表-索引
	logInfo := variable.MongoClient.Collection("log_info")
	LogInfoIndex(logInfo)
}

// LogConciseIndex 创建log_concise索引
func LogConciseIndex(collection *mongo.Collection) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 定义单字段索引
	indexModel := mongo.IndexModel{
		Keys: bson.D{{Key: "info_id", Value: 1}}, // 按升序创建 InfoId 索引
		Options: options.Index().
			SetName("info_id_index"). // 自定义索引名称
			SetUnique(false), // 可选：是否设置为唯一索引
	}

	// 创建索引
	indexName, err := collection.Indexes().CreateOne(ctx, indexModel)
	if err != nil {
		fmt.Println("创建索引失败:", err)
		return
	}

	fmt.Println("成功创建索引:", indexName)
}

// LogInfoIndex 创建log_info索引
func LogInfoIndex(collection *mongo.Collection) {
	indexModels := mongo.IndexModel{
		Keys:    bson.D{{Key: "relative_uri", Value: 1}},
		Options: options.Index().SetName("relative_uri_index"),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	indexName, err := collection.Indexes().CreateOne(ctx, indexModels)
	if err != nil {
		fmt.Println("索引创建失败:", err)
		return
	}
	fmt.Println("索引创建成功", indexName)
}
