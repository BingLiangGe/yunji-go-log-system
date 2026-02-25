package operation_log

import (
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/patrickmn/go-cache"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
	"sync"
	"time"
	"yj/app/global/consts"
	"yj/app/global/variable"
	"yj/app/model/ope_log_model"
	"yj/app/utils/response"
)

type CabinetMall struct {
	TableName    string            `bson:"table_name"`    //表名
	System       string            `bson:"system"`        //系统类型
	FieldContent map[string]string `bson:"field_content"` //字段内容
}

// 创建一个全局的缓存实例
var C = cache.New(5*time.Minute, 10*time.Minute)

// GetTable 获取所有表数据并并发处理
func GetTable(*gin.Context) {
	//GormDbMysql2 是智能柜的数据库结构 数据库名cabinet_mall
	//GormDbMysql3 是卫生柜的数据库结构 数据库名hygiene
	//GormDbMysql4 是卫生柜的数据库结构 数据库名drop_cup
	tableDB := "drop_cup"
	// 使用GORM的Raw方法执行原生SQL查询
	rows, err := variable.GormDbMysql4.Raw(`SELECT TABLE_NAME FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_SCHEMA = ?`, tableDB).Rows()
	if err != nil {
		fmt.Println("查询表", err.Error())
		return
	}
	defer rows.Close()

	// 创建一个带缓冲的channel来传递表名
	tableNameChan := make(chan string, 100) // 缓冲大小可以根据实际情况调整
	var wg sync.WaitGroup

	// 启动goroutines来并发处理表名
	const numWorkers = 10 // 根据CPU核心数或实际需求调整worker数量
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for tableName := range tableNameChan {
				//TableInfo(tableName)
				TableAdd(tableName, tableDB)
			}
		}()
	}

	// 收集表名并发送到channel
	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			fmt.Println("处理查询结果", err.Error())
			return
		}
		tableNameChan <- tableName
	}

	// 检查是否有错误发生
	if err := rows.Err(); err != nil {
		fmt.Println("出现错误:", err.Error())
		return
	}

	// 关闭channel，通知所有goroutines停止工作
	close(tableNameChan)

	// 等待所有goroutines完成
	wg.Wait()
}

// TableAdd 当没有这表的数据就插入文档，则有数据就更新文档
func TableAdd(TableName string, TableDB string) {
	//GormDbMysql2 是智能柜的数据库结构 数据库名cabinet_mall
	//GormDbMysql3 是卫生柜的数据库结构 数据库名hygiene
	//GormDbMysql4 是落杯机的数据库结构 数据库名drop_cup

	// 如果缓存中没有数据，则从数据库中查询
	sql := `SELECT COLUMN_NAME, COLUMN_COMMENT FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?`
	rows, err := variable.GormDbMysql4.Raw(sql, TableDB, TableName).Rows()
	if err != nil {
		fmt.Println("查询表", err.Error())
		return
	}
	defer rows.Close()

	columnInfo := make(map[string]string)
	for rows.Next() {
		var fieldKey, notesName string //字段Key,注释名
		if err := rows.Scan(&fieldKey, &notesName); err != nil {
			fmt.Println("columnInfo", err.Error())
			return
		}
		columnInfo[fieldKey] = notesName
	}
	if err := rows.Err(); err != nil {
		fmt.Println("有异常", err.Error())
		return
	}

	System := "" // 默认值
	switch TableDB {
	case "cabinet_mall":
		System = "CABINET"
	case "hygiene":
		System = "HYGIENE"
	case "drop_cup":
		System = "DROP_CUP"
	}

	// 构建数据
	ConciseData := CabinetMall{
		TableName:    TableName,
		System:       System,
		FieldContent: columnInfo,
	}

	// 获取数据库和集合
	collection := variable.MongoClient.Collection("sys_dic_table")

	// 构建查询条件
	filter := bson.M{
		"table_name": TableName,
		"system":     System,
	}

	// 执行插入或更新操作
	update := bson.M{
		"$set": ConciseData, // 使用 $set 保留字段内容的其他部分
	}

	opts := options.Update().SetUpsert(true) // 如果找不到文档，则插入新文档

	updateResult, err := collection.UpdateOne(context.Background(), filter, update, opts)
	if err != nil {
		fmt.Println("保存数据错误", err.Error())
		return
	}

	if updateResult.UpsertedCount > 0 {
		fmt.Println("插入新文档成功:", updateResult.UpsertedID)
	} else {
		fmt.Println("更新文档成功:", updateResult.MatchedCount, "文档被更新")
	}
}

// TableInfo 数据储存到缓存
func TableInfo() {
	filter := bson.M{}
	results, err := ope_log_model.MongoFind("sys_dic_table", filter, options.Find()) //查询
	if err != nil {
		fmt.Println("查询表", err.Error())
		return
	}

	for _, value := range results {
		tableName, _ := value["table_name"].(string) // 获取表名
		fieldContent, _ := value["field_content"]
		fmt.Println(value["system"].(string) + "_" + tableName)
		C.Set(value["system"].(string)+"_"+tableName, fieldContent, -1)
	}

	//response.Success(cxt, "数据", results)

}

// TableFields 查询缓存数据
func TableFields(cxt *gin.Context) {
	TableName := cxt.PostForm("TableName")

	fmt.Println("传参", TableName)
	data, f := C.Get(TableName)
	if f {
		response.Success(cxt, consts.CurdStatusOkMsg, data)
		return
	}
	response.Success(cxt, consts.CurdStatusOkMsg, "没有数据？")
}
