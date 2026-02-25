package common

import "strings"

// 操作类型输出为对应的中文字符串
func GetOperateTypeCN(OperateType string) string {
	switch OperateType {
	case "INSERT":
		return "新增"
	case "DELETE":
		return "删除"
	case "UPDATE":
		return "修改"
	case "SELECT":
		return "查询"
	default:
		return "操作"
	}
}

// 系统类型输出为对应的中文字符串
func GetSystemCN(OperateType string) string {
	switch OperateType {
	case "CABINET":
		return "智能柜"
	case "XianMoShe":
		return "纤模社"
	case "HYGIENE":
		return "卫生柜"
	case "DROP_CUP":
		return "落杯机"
	default:
		return "未知"
	}
}

// FilterString 过滤字眼
func FilterString(input string) string {
	// 定义要替换的词汇和字符
	toReplace := []string{"管理端-", "移动端-", "管理", "模块", "操作", "详情", "[", "]"}

	// 遍历要替换的词汇并进行替换
	for _, word := range toReplace {
		input = strings.Replace(input, word, "", -1) // -1 表示替换所有匹配项
	}

	return input
}
