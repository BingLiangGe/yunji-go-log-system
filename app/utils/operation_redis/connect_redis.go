package operation_redis

import (
	"context"
	"yj/app/utils/redis_factory"
)

func GetZNGRedisInfo() string {
	// 从redis连接池获取一个连接
	manager := redis_factory.InitZNGRedisClients()
	if manager == nil {
		return ""
	}
	defer manager.ZNGRedis.Close()

	// 上下文
	ctx := context.Background()

	res := manager.ZNGRedis.LPop(ctx, "WEB_LOG_QUEUE")
	return res.Val()
}

// GetXMSRedisInfo 在Redis获取-纤模社-日志信息
func GetXMSRedisInfo() string {
	// 从redis连接池获取一个连接
	manager := redis_factory.InitXMSRedisClients()
	if manager == nil {
		return ""
	}
	defer manager.XMSRedis.Close()

	// 上下文
	ctx := context.Background()

	res := manager.XMSRedis.LPop(ctx, "XIAN_MO_SHE")
	return res.Val()
}

func GetWSGRedisInfo() string {
	// 从redis连接池获取一个连接
	manager := redis_factory.InitWSGRedisClients()
	if manager == nil {
		return ""
	}
	defer manager.WSGRedis.Close()

	// 上下文
	ctx := context.Background()

	res := manager.WSGRedis.LPop(ctx, "WEB_LOG_QUEUE")
	return res.Val()
}

func GetLBJRedisInfo() string {
	// 从redis连接池获取一个连接
	manager := redis_factory.InitLBJRedisClients()
	if manager == nil {
		return ""
	}
	defer manager.LBJRedis.Close()

	// 上下文
	ctx := context.Background()

	res := manager.LBJRedis.LPop(ctx, "WEB_LOG_QUEUE")
	return res.Val()
}
