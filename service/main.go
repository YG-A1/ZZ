package main

import (
	"ZZ/rpc/grpc"
	"ZZ/rpc/init/mysql"
	"ZZ/rpc/init/redis"
	"ZZ/service/appconfig"
	"ZZ/service/internal"
	grpc2 "google.golang.org/grpc"
)

func main() {
	appconfig.Init()
	mysql.MysqlInit()
	redis.RedisInit()
	grpc.Register("127.0.0.1", 8083, func(server *grpc2.Server) {
		internal.Register(server)
	})
}
