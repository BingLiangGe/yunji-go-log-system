package tools

import (
	"github.com/hibiken/asynq"
)

func AsynqServer(rconfig asynq.RedisClientOpt) *asynq.Server {
	srv := asynq.NewServer(
		rconfig,
		asynq.Config{
			Concurrency: 10,
			Queues: map[string]int{
				"critical": 6,
				"default":  3,
				"low":      1,
			},
		},
	)

	return srv
}

func AsynqClient(rconfig asynq.RedisClientOpt) *asynq.Client {

	asynqClient := asynq.NewClient(rconfig)
	return asynqClient
}

func AsynqScheduler(rconfig asynq.RedisClientOpt) *asynq.Scheduler {
	scheduler := asynq.NewScheduler(rconfig, nil)
	return scheduler
}
