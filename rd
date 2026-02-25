git mod init yj
go mod tidy

go env -w GOOS=linux
go build -o admin_system_log cmd/web/main.go  //测试环境
go build -o admin_produce_log cmd/web/main.go    //正式环境
go build -o api_xxxxx cmd/api/main.go
go env -w GOOS=windows
