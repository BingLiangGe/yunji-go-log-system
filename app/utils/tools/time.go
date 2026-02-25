package tools

import (
	"fmt"
	"time"
)

func InTime(start string, end string, now time.Time) bool {

	// 获取今天的年月日
	year, month, day := now.Date()

	// 创建两个新的时间点，它们在今天的 19:00 和 24:00
	startTime, _ := time.Parse("2006-01-02 15:04", fmt.Sprintf("%d-%02d-%02d "+start, year, month, day))
	endTime, _ := time.Parse("2006-01-02 15:04", fmt.Sprintf("%d-%02d-%02d  "+end, year, month, day))
	// 判断当前时间是否在这两个时间点之间
	if now.After(startTime) && now.Before(endTime) {
		return true
	}
	return false
}

func NowWeek() int {
	dt := time.Now().Weekday()
	fmt.Println("int(dt))")
	fmt.Println(int(dt))
	return int(dt)
}

func NowDate() string {
	return time.Now().Format("2006-01-02")
}
