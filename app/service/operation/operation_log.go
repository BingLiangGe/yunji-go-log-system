package operation

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"strconv"
	"time"
	"unicode"
	"yj/app/http/validator/web/ope_log"
	"yj/app/model"
	"yj/app/model/ope_log_model"
	"yj/app/utils/tools"
)

func LogList(cxt *gin.Context, req *ope_log.AdminReq, System string) (int64, any, error) {
	// 构建查询条件（如果为空则查询所有文档）
	filter := bson.M{"menu": bson.D{{"$ne", "[数据字典信息]"}}}
	filter["system"] = System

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

	pipeline := mongo.Pipeline{
		{{"$match", filter}},             //条件
		{{"$sort", bson.D{{"_id", -1}}}}, //排序
		{{"$skip", skip}},                //页码
		{{"$limit", pageSize}},           //每页数量
		{{"$lookup", bson.D{
			{"from", "log_info"},      // 要连接的集合名
			{"localField", "info_id"}, // 本集合中用于匹配的字段
			{"foreignField", "_id"},   // 外集合中用于匹配的字段
			{"as", "log_data"},        // 查询结果的输出数组字段名
		}}},
		{{"$unwind", "$log_data"}},
		{{"$project", bson.D{
			// 保留主集合所有字段
			{"_id", 1},
			{"info_id", 1},
			{"system", 1},
			{"system_cn", 1},
			{"operator", 1},
			{"account", 1},
			{"belong_to", 1},
			{"menu", 1},
			{"api_operation", 1},
			{"request_mapping_uri", 1},
			{"content", 1},
			{"ip", 1},
			{"relative_uri", 1},
			{"operate_type", 1},
			{"operate_time", 1},
			{"aspect_time", 1},
			{"cost_time", 1},
			{"created_at", 1},
			// 仅保留外集合的指定字段
			{"log_data._id", 1},
			{"log_data.request_data", 1},
			{"log_data.response_data", 1},
		}}},
	}

	results, err := ope_log_model.MongoAggregate("log_concise", pipeline) //查询

	count := ope_log_model.MongoCount(cxt, "log_concise", filter) //总数量

	return count, results, err

}

// ScreeningLog 筛查数据
func ScreeningLog(req *ope_log.ListReq) (ids []any) {
	where := bson.M{}
	// 判断 FiledValue 是否是数字，如果是，则转换为 int
	if FiledValueInt, err := strconv.Atoi(req.FiledValue); err == nil {
		where = bson.M{
			"$or": []bson.D{
				{{"request_data." + req.FieldKey, FiledValueInt}},
				{{"request_data.id", FiledValueInt}},
				{{"response_data.data", FiledValueInt}},
				{{"response_data.data." + req.FieldKey, FiledValueInt}},
				{{"response_data.data.id", FiledValueInt}},
			},
		}
	} else {
		where = bson.M{
			"$or": []bson.D{
				{{"request_data." + req.FieldKey, req.FiledValue}},
				{{"request_data.id", req.FiledValue}},
				{{"response_data.data", req.FiledValue}},
				{{"response_data.data." + req.FieldKey, req.FiledValue}},
				{{"response_data.data.id", req.FiledValue}},
			},
		}
	}
	where["relative_uri"] = req.RelativeUri
	where["system"] = req.System

	// 查询数据库
	dataInfo, _ := ope_log_model.MongoFindId("log_info", where, options.Find())

	// 遍历 dataInfo 中的每个文档，提取 ID 字段
	for _, doc := range dataInfo {
		ids = append(ids, doc.ID) // 直接使用结构体的 ID 字段
	}

	return ids
}

// CamelToSnake 驼峰命名转下划线命名
func CamelToSnake(name string) string {
	var result string

	for i, ch := range name {
		// 如果是大写字母，并且不是第一个字母，则插入下划线并转换为小写
		if i > 0 && unicode.IsUpper(ch) {
			result += "_" + string(unicode.ToLower(ch))
		} else {
			// 否则直接添加字母，确保都是小写
			result += string(unicode.ToLower(ch))
		}
	}
	return result
}

// MappingCN 映射中存在该字段的中文名称
func MappingCN(data interface{}, results model.ConciseFormat) []map[string]any {
	// 检查 data 是否为 primitive.M 类型
	if fieldMap, ok := data.(primitive.M); ok {
		// 创建一个新的 map 来存储最终的结果
		result := make([]map[string]interface{}, 0)

		// 遍历原始数据并进行字段名替换
		for key, value := range results.RequestData {
			// 跳过不需要展示的字段，如 id
			if key == "id" {
				continue
			}

			// 如果 value 是 nil 或者值是 null，直接跳过
			if value == nil {
				continue
			}
			// 转换字段名为下划线命名（并确保小写）
			snakeKey := CamelToSnake(key)

			// 如果映射中存在该字段的中文名称，则使用它
			if chineseName, ok := fieldMap[snakeKey]; ok {
				// 强制转换中文名称为字符串类型
				if strValue, ok := chineseName.(string); ok {
					result = append(result, map[string]interface{}{
						"key":   strValue,
						"value": value,
					})
				} else {
					// 如果字段映射不是字符串，直接使用原字段名
					result = append(result, map[string]interface{}{
						"key":   snakeKey,
						"value": value,
					})
				}
			} else {
				// 否则，直接使用原字段名作为 key
				result = append(result, map[string]interface{}{
					"key":   snakeKey,
					"value": value,
				})
			}
		}
		// 返回成功响应
		return result

	} else {
		// 如果映射数据格式不正确，返回错误
		return nil
	}
}
