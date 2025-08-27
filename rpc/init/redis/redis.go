package redis

import (
	"ZZ/service/appconfig"
	"context"
	"fmt"
	"github.com/go-redis/redis/v8"
)

var Rdb *redis.Client

func RedisInit() {
	Rdb = redis.NewClient(&redis.Options{
		Addr:     appconfig.AppConfig.Redis.Addr,
		Password: appconfig.AppConfig.Redis.Passwd,
		DB:       appconfig.AppConfig.Redis.Db,
	})
	pong, err := Rdb.Ping(context.Background()).Result()
	if err != nil {
		fmt.Println("redis连接失败")
		return
	} else {
		fmt.Println("redis连接成功")
	}
	fmt.Println(pong, err)
	// Output: PONG <nil>
}
