package tools

import (
	"fmt"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

func GormHandler(DataSourceName string, prefix string) *gorm.DB {
	//启动Gorm支持
	db, err := gorm.Open(mysql.Open(DataSourceName), &gorm.Config{
		NowFunc: func() time.Time {
			return time.Now().Local()
		},
		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   prefix, // 表名前缀，`User` 的表名应该是 `t_users`
			SingularTable: true,   // 使用单数表名，启用该选项，此时，`User` 的表名应该是 `t_user`
		}, DisableForeignKeyConstraintWhenMigrating: true,
		Logger: logger.Default.LogMode(logger.Info),
	})
	//如果出错就GameOver了
	if err != nil {
		panic(err)
	}
	mysqldb, err := db.DB()
	if err != nil {
		panic(err)
	}
	// SetMaxIdleConns 设置空闲连接池中连接的最大数量
	mysqldb.SetMaxIdleConns(10)

	// SetMaxOpenConns 设置打开数据库连接的最大数量。
	mysqldb.SetMaxOpenConns(100)

	// SetConnMaxLifetime 设置了连接可复用的最大时间。
	mysqldb.SetConnMaxLifetime(time.Hour)
	go func() {
		for {

			fmt.Println(mysqldb.Ping())
			fmt.Println(222222)
			time.Sleep(10 * time.Second)
		}
	}()
	return db
}
