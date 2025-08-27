package client

import (
	user "ZZ/rpc/proto"
	"context"
	"google.golang.org/grpc"
)

type Handler func(ctx context.Context, client user.UserClient) (interface{}, error)

func UserClient(ctx context.Context, handler Handler) (interface{}, error) {
	dial, err := grpc.Dial("127.0.0.1:8083", grpc.WithInsecure())
	if err != nil {
		return nil, err
	}
	client := user.NewUserClient(dial)
	res, err := handler(ctx, client)
	if err != nil {
		return nil, err
	}
	return res, nil
}
func UserRegister(ctx context.Context, i *user.UserRegisterReq) (*user.UserRegisterResp, error) {
	client, err := UserClient(ctx, func(ctx context.Context, client user.UserClient) (interface{}, error) {
		register, err := client.UserRegister(ctx, i)
		if err != nil {
			return nil, err
		}
		return register, nil
	})
	if err != nil {
		return nil, err
	}
	return client.(*user.UserRegisterResp), nil
}
func UserLogin(ctx context.Context, i *user.UserLoginReq) (*user.UserLoginResp, error) {
	client, err := UserClient(ctx, func(ctx context.Context, client user.UserClient) (interface{}, error) {
		login, err := client.UserLogin(ctx, i)
		if err != nil {
			return nil, err
		}
		return login, nil
	})
	if err != nil {
		return nil, err
	}
	return client.(*user.UserLoginResp), nil
}
func SendSms(ctx context.Context, i *user.SendSmsReq) (*user.SendSmsResp, error) {
	client, err := UserClient(ctx, func(ctx context.Context, client user.UserClient) (interface{}, error) {
		send, err := client.SendSms(ctx, i)
		if err != nil {
			return nil, err
		}
		return send, nil
	})
	if err != nil {
		return nil, err
	}
	return client.(*user.SendSmsResp), nil
}
func GoodAdd(ctx context.Context, i *user.GoodAddReq) (*user.GoodAddResp, error) {
	client, err := UserClient(ctx, func(ctx context.Context, client user.UserClient) (interface{}, error) {
		add, err := client.GoodAdd(ctx, i)
		if err != nil {
			return nil, err
		}
		return add, nil
	})
	if err != nil {
		return nil, err
	}
	return client.(*user.GoodAddResp), nil
}
func GoodList(ctx context.Context, i *user.GoodListReq) (*user.GoodListResp, error) {
	client, err := UserClient(ctx, func(ctx context.Context, client user.UserClient) (interface{}, error) {
		list, err := client.GoodList(ctx, i)
		if err != nil {
			return nil, err
		}
		return list, nil
	})
	if err != nil {
		return nil, err
	}
	return client.(*user.GoodListResp), nil

}
func GoodShow(ctx context.Context, i *user.GoodShowReq) (*user.GoodShowResp, error) {
	client, err := UserClient(ctx, func(ctx context.Context, client user.UserClient) (interface{}, error) {
		show, err := client.GoodShow(ctx, i)
		if err != nil {
			return nil, err
		}
		return show, nil
	})
	if err != nil {
		return nil, err
	}
	return client.(*user.GoodShowResp), nil
}
