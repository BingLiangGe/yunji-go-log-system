package bootstrap

import (
	"context"
	"log"
	"os"
	_ "yj/app/core/destroy" // 监听程序退出信号，用于资源的释放
	"yj/app/global/my_errors"
	"yj/app/global/variable"
	"yj/app/http/validator/common/register_validator"
	"yj/app/service/sys_log_hook"
	"yj/app/utils/casbin_v2"
	"yj/app/utils/gorm_v2"
	"yj/app/utils/snow_flake"
	"yj/app/utils/tools"
	"yj/app/utils/validator_translation"
	"yj/app/utils/websocket/core"
	"yj/app/utils/yml_config"
	"yj/app/utils/zap_factory"

	"github.com/hibiken/asynq"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// 检查项目必须的非编译目录是否存在，避免编译后调用的时候缺失相关目录
func checkRequiredFolders() {
	//1.检查配置文件是否存在
	if _, err := os.Stat(variable.BasePath + "/config/config.yml"); err != nil {
		log.Fatal(my_errors.ErrorsConfigYamlNotExists + err.Error())
	}
	if _, err := os.Stat(variable.BasePath + "/config/gorm_v2.yml"); err != nil {
		log.Fatal(my_errors.ErrorsConfigGormNotExists + err.Error())
	}
	//2.检查public目录是否存在
	if _, err := os.Stat(variable.BasePath + "/public/"); err != nil {
		log.Fatal(my_errors.ErrorsPublicNotExists + err.Error())
	}
	//3.检查Storage/logs 目录是否存在
	if _, err := os.Stat(variable.BasePath + "/storage/logs/"); err != nil {
		log.Fatal(my_errors.ErrorsStorageLogsNotExists + err.Error())
	}
	// 4.自动创建软连接、更好的管理静态资源
	//if _, err := os.Stat(variable.BasePath + "/public/storage"); err == nil {
	//	if err = os.RemoveAll(variable.BasePath + "/public/storage"); err != nil {
	//		log.Fatal(my_errors.ErrorsSoftLinkDeleteFail + err.Error())
	//	}
	//}
	//if err := os.Symlink(variable.BasePath+"/storage/app", variable.BasePath+"/public/storage"); err != nil {
	//	log.Fatal(my_errors.ErrorsSoftLinkCreateFail + err.Error())
	//}
}

func init() {
	// 1. 初始化 项目根路径，参见 variable 常量包，相关路径：app\global\variable\variable.go

	//2.检查配置文件以及日志目录等非编译性的必要条件
	checkRequiredFolders()

	//3.初始化表单参数验证器，注册在容器
	register_validator.WebRegisterValidator()
	register_validator.ApiRegisterValidator()

	// 4.启动针对配置文件(confgi.yml、gorm_v2.yml、raw_sql.yml)变化的监听， 配置文件操作指针，初始化为全局变量
	variable.ConfigYml = yml_config.CreateYamlFactory()
	variable.ConfigYml.ConfigFileChangeListen()
	// config>gorm_v2.yml 启动文件变化监听事件
	variable.ConfigGormv2Yml = variable.ConfigYml.Clone("gorm_v2")
	variable.ConfigGormv2Yml.ConfigFileChangeListen()

	// 5.初始化全局日志句柄，并载入日志钩子处理函数
	variable.ZapLog = zap_factory.CreateZapFactory(sys_log_hook.ZapLogHandler)

	// 6.// 根据配置初始化 gorm mysql 全局 *gorm.Db
	if variable.ConfigGormv2Yml.GetInt("Gormv2.Mysql.IsInitGlobalGormMysql") == 1 {
		if dbMysql, err := gorm_v2.GetOneMysqlClient(); err != nil {
			log.Fatal(my_errors.ErrorsGormInitFail + err.Error())
		} else {
			variable.GormDbMysql = dbMysql
		}
	}

	if variable.ConfigGormv2Yml.GetInt("Gormv2.ForeignMysql") == 1 {
		if dbMysql, err := gorm_v2.GetDsns("mysql2"); err != nil {
			log.Fatal(my_errors.ErrorsGormInitFail + err.Error())
		} else {
			variable.GormDbMysql2 = dbMysql
		}
	}
	if variable.ConfigGormv2Yml.GetInt("Gormv2.ForeignMysql") == 1 {
		if dbMysql, err := gorm_v2.GetDsns("mysql3"); err != nil {
			log.Fatal(my_errors.ErrorsGormInitFail + err.Error())
		} else {
			variable.GormDbMysql3 = dbMysql
		}
	}
	if variable.ConfigGormv2Yml.GetInt("Gormv2.ForeignMysql") == 1 {
		if dbMysql, err := gorm_v2.GetDsns("mysql4"); err != nil {
			log.Fatal(my_errors.ErrorsGormInitFail + err.Error())
		} else {
			variable.GormDbMysql4 = dbMysql
		}
	}
	// 根据配置初始化 gorm sqlserver 全局 *gorm.Db
	if variable.ConfigGormv2Yml.GetInt("Gormv2.Sqlserver.IsInitGlobalGormSqlserver") == 1 {
		if dbSqlserver, err := gorm_v2.GetOneSqlserverClient(); err != nil {
			log.Fatal(my_errors.ErrorsGormInitFail + err.Error())
		} else {
			variable.GormDbSqlserver = dbSqlserver
		}
	}
	// 根据配置初始化 gorm postgresql 全局 *gorm.Db
	if variable.ConfigGormv2Yml.GetInt("Gormv2.PostgreSql.IsInitGlobalGormPostgreSql") == 1 {
		if dbPostgre, err := gorm_v2.GetOnePostgreSqlClient(); err != nil {
			log.Fatal(my_errors.ErrorsGormInitFail + err.Error())
		} else {
			variable.GormDbPostgreSql = dbPostgre
		}
	}

	// 7.雪花算法全局变量
	variable.SnowFlake = snow_flake.CreateSnowflakeFactory()

	// 8.websocket Hub中心启动
	if variable.ConfigYml.GetInt("Websocket.Start") == 1 {
		// websocket 管理中心hub全局初始化一份
		variable.WebsocketHub = core.CreateHubFactory()
		if Wh, ok := variable.WebsocketHub.(*core.Hub); ok {
			go Wh.Run()
		}
	}

	// 9.casbin 依据配置文件设置参数(IsInit=1)初始化
	if variable.ConfigYml.GetInt("Casbin.IsInit") == 1 {
		var err error
		if variable.Enforcer, err = casbin_v2.InitCasbinEnforcer(); err != nil {
			log.Fatal(err.Error())
		}
	}
	//10.全局注册 validator 错误翻译器,zh 代表中文，en 代表英语
	if err := validator_translation.InitTrans("zh"); err != nil {
		log.Fatal(my_errors.ErrorsValidatorTransInitFail + err.Error())
	}
	//11 mini客户端注册
	if variable.ConfigYml.GetInt("Minio.Enable") == 1 {
		variable.MinioClient = tools.NewMinioClient(variable.ConfigYml.GetString("Minio.Endpoint"),
			variable.ConfigYml.GetString("Minio.Key"),
			variable.ConfigYml.GetString("Minio.Secret"),
			variable.ConfigYml.GetString("Minio.BuecktName"))
		if variable.MinioClient == nil {
			log.Fatal("minio 失败")
		}
	}
	//12 mongodb客户端注册
	if variable.ConfigYml.GetInt("MongoDB.Enable") == 1 {
		// 创建命令监控器
		//cmdMonitor := &event.CommandMonitor{
		//	Started: func(_ context.Context, evt *event.CommandStartedEvent) {
		//		// 这里会打印出所有MongoDB命令（包括查询语句）
		//		fmt.Printf("MongoDB Query: %v\n", evt.Command)
		//	},
		//}
		clientOptions := options.Client().ApplyURI(variable.ConfigYml.GetString("MongoDB.URI"))
		//SetMonitor(cmdMonitor)

		// 建立与MongoDB的连接
		mongoClient, err := mongo.Connect(context.Background(), clientOptions)
		if err != nil {
			log.Fatal(err)
		}

		err = mongoClient.Ping(context.Background(), readpref.Primary())
		if err != nil {
			log.Fatal(err)
		}

		//初始化服务
		variable.MgClient = mongoClient
		//初始化DB
		variable.MongoClient = mongoClient.Database(variable.ConfigYml.GetString("MongoDB.Database"))

	}

	//13 asynq客户端注册
	if variable.ConfigYml.GetInt("Asynq.Enable") == 1 {
		variable.AsynqClient = asynq.NewClient(asynq.RedisClientOpt{
			Addr:     variable.ConfigYml.GetString("Redis.Host") + ":" + variable.ConfigYml.GetString("Redis.Port"),
			Password: "",
			DB:       variable.ConfigYml.GetInt("Asynq.DB"),
		})

		variable.AsynqSrv = asynq.NewServer(
			asynq.RedisClientOpt{
				Addr:     variable.ConfigYml.GetString("Redis.Host") + ":" + variable.ConfigYml.GetString("Redis.Port"),
				Password: "",
				DB:       variable.ConfigYml.GetInt("Asynq.DB"),
			},
			asynq.Config{
				// 每个进程并发执行的worker数量
				Concurrency: 5,
				// Optionally specify multiple queues with different priority.
				Queues: map[string]int{
					"critical": 6,
					"default":  3,
					"low":      1,
				},
				// See the godoc for other configuration options
			},
		)

	}
}
