package tools

import (
	"fmt"
	"strings"
)

func BuildCondition(where map[string]interface{}) (whereSql string,
	values []interface{}, err error) {
	for key, value := range where {
		conditionKey := strings.Split(key, " ")
		if len(conditionKey) > 2 {
			return "", nil, fmt.Errorf("" +
				"map构建的条件格式不对，类似于'age >'")
		}
		if whereSql != "" {
			whereSql += " AND "
		}
		switch len(conditionKey) {
		case 1:
			whereSql += fmt.Sprint(conditionKey[0], " = ?")
			values = append(values, value)
		case 2:
			field := conditionKey[0]
			switch conditionKey[1] {
			case "=":
				whereSql += fmt.Sprint(field, " = ?")
				values = append(values, value)
			case ">":
				whereSql += fmt.Sprint(field, " > ?")
				values = append(values, value)
			case ">=":
				whereSql += fmt.Sprint(field, " >= ?")
				values = append(values, value)
			case "<":
				whereSql += fmt.Sprint(field, " < ?")
				values = append(values, value)
			case "<=":
				whereSql += fmt.Sprint(field, " <= ?")
				values = append(values, value)
			case "in":
				whereSql += fmt.Sprint(field, " in (?)")
				values = append(values, value)
			case "like":
				whereSql += fmt.Sprint(field, " like ?")
				values = append(values, "%"+value.(string)+"%")
			case "<>":
				whereSql += fmt.Sprint(field, " != ?")
				values = append(values, value)
			case "!=":
				whereSql += fmt.Sprint(field, " != ?")
				values = append(values, value)
			}
		}
	}
	return
}

// demo

// conditionString, values, _ := tool.BuildCondition(map[string]interface{}{
//     "itemNO":        "02WZ05133",
//     "itemName like": "%22220",
//     "id in":         []int{20, 19, 30},
//     "num !=" : 20,
// })
// var student model.Student
// db.where(conditionString,values).Find(&student)
