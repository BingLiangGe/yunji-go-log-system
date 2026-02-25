package main

import (
	"fmt"
	"yj/app/global/variable"
	"yj/app/http/controller/web/operation_log"
	_ "yj/bootstrap"
	"yj/routers"
)

// 这里可以存放后端路由（例如后台管理系统）
func main() {

	router := routers.InitWebRouter()
	routers.InitAsynqTaskHandler()
	//operation_log.ExecuteLog() //检测外来数据
	//operation_log.GetTable()   //缓存各表字段及注释
	//_ = router.Run(variable.ConfigYml.GetString("HttpServer.Web.Port"))
	// 启动 HTTP 服务（异步执行）
	go func() {
		err := router.Run(variable.ConfigYml.GetString("HttpServer.Web.Port"))
		if err != nil {
			fmt.Println("HTTP 服务启动失败:", err)
		}
	}()

	operation_log.TableInfo()  // 执行外部数据检测（异步执行）
	operation_log.ExecuteLog() // 你可以在这里执行它，这时它会在后台运行

	// 让主 goroutine 程序等待
	select {} // 使主 goroutine 持续运行
}
