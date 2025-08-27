package internal

import (
	user "ZZ/rpc/proto"
	"ZZ/service/internal/login"
	"google.golang.org/grpc"
)

func Register(server grpc.ServiceRegistrar) {
	user.RegisterUserServer(server, login.UserServer{})
}
