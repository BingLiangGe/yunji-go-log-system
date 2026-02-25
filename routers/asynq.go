package routers

import (
	"github.com/hibiken/asynq"
	"log"
	"yj/app/global/variable"
)

func InitAsynqTaskHandler() {

	if variable.ConfigYml.GetInt("Asynq.Enable") == 1 {
		mux := asynq.NewServeMux()
		//mux.HandleFunc(service.TypeExcelIn, service.HandleExcelInTask)
		go func(mux *asynq.ServeMux) {
			if err := variable.AsynqSrv.Run(mux); err != nil {
				log.Fatalf("could not run server: %v", err)
			}
		}(mux)
	}
}
