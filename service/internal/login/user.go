package login

import (
	user "ZZ/rpc/proto"
	"ZZ/service/server"
	"context"
)

type UserServer struct {
	user.UnimplementedUserServer
}

func (u UserServer) UserRegister(ctx context.Context, in *user.UserRegisterReq) (*user.UserRegisterResp, error) {
	register, err := server.UserRegister(in)
	if err != nil {
		return nil, err
	}
	return register, nil
}

func (u UserServer) UserLogin(ctx context.Context, in *user.UserLoginReq) (*user.UserLoginResp, error) {
	login, err := server.UserLogin(in)
	if err != nil {
		return nil, err
	}
	return login, nil
}
func (u UserServer) SendSms(ctx context.Context, in *user.SendSmsReq) (*user.SendSmsResp, error) {
	sms, err := server.SendSms(in)
	if err != nil {
		return nil, err
	}
	return sms, nil
}
func (u UserServer) GoodAdd(ctx context.Context, in *user.GoodAddReq) (*user.GoodAddResp, error) {
	sms, err := server.GoodAdd(in)
	if err != nil {
		return nil, err
	}
	return sms, nil
}
func (u UserServer) GoodList(ctx context.Context, in *user.GoodListReq) (*user.GoodListResp, error) {
	list, err := server.GoodList(in)
	if err != nil {
		return nil, err
	}
	return list, nil
}
func (u UserServer) GoodShow(ctx context.Context, in *user.GoodShowReq) (*user.GoodShowResp, error) {
	show, err := server.GoodShow(in)
	if err != nil {
		return nil, err
	}
	return show, nil
}
