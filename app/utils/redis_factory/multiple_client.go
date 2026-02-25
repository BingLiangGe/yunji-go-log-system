package redis_factory

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
)

// Redis 客户端结构体
type ZNGRedisClientManager struct {
	ZNGRedis *redis.Client
}

type XMSRedisClientManager struct {
	XMSRedis *redis.Client
}

type WSGRedisClientManager struct {
	WSGRedis *redis.Client
}

type LBJRedisClientManager struct {
	LBJRedis *redis.Client
}

// 初始化 智能柜Redis 客户端
func InitZNGRedisClients() *ZNGRedisClientManager {

	manager := &ZNGRedisClientManager{
		ZNGRedis: redis.NewClient(&redis.Options{
			Addr:     configYml.GetString("ZNGRedis.Addr"),     // Redis 地址
			Password: configYml.GetString("ZNGRedis.Password"), // Redis 密码
			DB:       configYml.GetInt("ZNGRedis.DB"),          // Redis 数据库编号
		}),
	}

	// 测试连接
	ctx := context.Background()
	if err := manager.ZNGRedis.Ping(ctx).Err(); err != nil {
		fmt.Println(fmt.Sprintf("无法连接 ZNGRedis: %v", err))
		return nil
	}

	return manager
}

// 初始化 纤模社Redis 客户端
func InitXMSRedisClients() *XMSRedisClientManager {
	manager := &XMSRedisClientManager{
		XMSRedis: redis.NewClient(&redis.Options{
			Addr:     configYml.GetString("XMSRedis.Addr"),     // Redis 地址
			Password: configYml.GetString("XMSRedis.Password"), // Redis 密码
			DB:       configYml.GetInt("XMSRedis.DB"),          // Redis 数据库编号
		}),
	}

	// 测试连接
	ctx := context.Background()
	if err := manager.XMSRedis.Ping(ctx).Err(); err != nil {
		fmt.Println(fmt.Sprintf("无法连接 XMSRedis: %v", err))
		return nil
	}

	return manager
}

// 初始化 卫生柜Redis 客户端
func InitWSGRedisClients() *WSGRedisClientManager {
	manager := &WSGRedisClientManager{
		WSGRedis: redis.NewClient(&redis.Options{
			Addr:     configYml.GetString("WSGRedis.Addr"),     // Redis 地址
			Password: configYml.GetString("WSGRedis.Password"), // Redis 密码
			DB:       configYml.GetInt("WSGRedis.DB"),          // Redis 数据库编号
		}),
	}

	// 测试连接
	ctx := context.Background()
	if err := manager.WSGRedis.Ping(ctx).Err(); err != nil {
		fmt.Println(fmt.Sprintf("无法连接 WSGRedis: %v", err))
		return nil
	}

	return manager
}

// 初始化 落杯机Redis 客户端
func InitLBJRedisClients() *LBJRedisClientManager {
	manager := &LBJRedisClientManager{
		LBJRedis: redis.NewClient(&redis.Options{
			Addr:     configYml.GetString("LBJRedis.Addr"),     // Redis 地址
			Password: configYml.GetString("LBJRedis.Password"), // Redis 密码
			DB:       configYml.GetInt("LBJRedis.DB"),          // Redis 数据库编号
		}),
	}

	// 测试连接
	ctx := context.Background()
	if err := manager.LBJRedis.Ping(ctx).Err(); err != nil {
		fmt.Println(fmt.Sprintf("无法连接 LBJRedis: %v", err))
		return nil
	}

	return manager
}
