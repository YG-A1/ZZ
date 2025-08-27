package server

import (
	"ZZ/rpc/init/mysql"
	"ZZ/rpc/init/redis"
	user "ZZ/rpc/proto"
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"
)

func UserRegister(in *user.UserRegisterReq) (*user.UserRegisterResp, error) {
	u := mysql.Users{
		Password: in.Password,
		Phone:    in.Phone,
	}
	err := u.Created()
	if err != nil {
		log.Println("注册失败")
		return nil, err
	}
	return &user.UserRegisterResp{Greet: "注册成功"}, nil
}
func UserLogin(in *user.UserLoginReq) (*user.UserLoginResp, error) {
	u := mysql.Users{

		Phone:    in.Phone,
		Password: in.Password,
	}
	err := u.Find(in.Phone)
	if err != nil {
		fmt.Println("登录失败")
		return nil, err
	}
	get := redis.Rdb.Get(context.Background(), "sendSms"+"login"+in.Phone)
	if get.Val() != in.SendCode {
		fmt.Println("验证码错误")
	}
	return &user.UserLoginResp{Greet: "登录成功", Id: int64(u.UserId)}, nil
}
func SendSms(in *user.SendSmsReq) (*user.SendSmsResp, error) {
	limitKey := "send_limit" + in.Source + in.Phone
	if val := redis.Rdb.Get(context.Background(), limitKey).Val(); val != "" {
		return nil, nil
	}
	code := rand.Intn(9000) + 1000
	redis.Rdb.Set(context.Background(), limitKey, "1", 60*time.Second)
	key := "sendSms" + in.Source + in.Phone
	redis.Rdb.Set(context.Background(), key, code, 10*time.Minute)
	return &user.SendSmsResp{Greet: "发送成功"}, nil

}
func GoodAdd(in *user.GoodAddReq) (*user.GoodAddResp, error) {
	g := mysql.Goods{
		GoodId:              uint64(in.GoodId),
		GoodName:            in.GoodName,
		Description:         in.Description,
		BrandId:             int32(in.BrandId),
		CategoryId:          int32(in.CategoryId),
		Price:               float64(in.Price),
		Stock:               int32(in.Stock),
		SalesCount:          int32(in.SalesCount),
		BatteryHealth:       in.BatteryHealth,
		AppearanceGrade:     in.AppearanceGrade,
		FunctionalGrade:     in.FunctionalGrade,
		ConditionId:         in.ConditionId,
		IsOfficialCertified: in.IsOffcialCertified,
		DeliveryTag:         in.DeliveryTag,
	}
	err := g.Create()
	if err != nil {
		log.Println("发布失败")
		return nil, err
	}
	return &user.GoodAddResp{Greet: "发布成功"}, nil
}
func GoodList(in *user.GoodListReq) (*user.GoodListResp, error) {
	g := mysql.Goods{}
	list, err := g.List()
	if err != nil {
		return nil, err
	}
	lis := []*user.GoodList{}
	for _, li := range list {
		lists := &user.GoodList{
			GoodId:             int64(li.GoodId),
			GoodName:           li.GoodName,
			Description:        li.Description,
			BrandId:            int64(li.BrandId),
			CategoryId:         int64(li.CategoryId),
			Price:              float32(li.Price),
			Stock:              int64(li.Stock),
			SalesCount:         int64(li.SalesCount),
			BatteryHealth:      li.BatteryHealth,
			AppearanceGrade:    li.AppearanceGrade,
			FunctionalGrade:    li.FunctionalGrade,
			ConditionId:        li.ConditionId,
			IsOffcialCertified: li.IsOfficialCertified,
			DeliveryTag:        li.DeliveryTag,
		}
		lis = append(lis, lists)
	}
	return &user.GoodListResp{List: lis}, nil
}
func GoodShow(in *user.GoodShowReq) (*user.GoodShowResp, error) {
	g := mysql.Goods{}
	list, err := g.Show(in.GoodName)
	if err != nil {
		return nil, err
	}
	lis := []*user.GoodList{}
	for _, li := range list {
		lists := &user.GoodList{
			GoodId:             int64(li.GoodId),
			GoodName:           li.GoodName,
			Description:        li.Description,
			BrandId:            int64(li.BrandId),
			CategoryId:         int64(li.CategoryId),
			Price:              float32(li.Price),
			Stock:              int64(li.Stock),
			SalesCount:         int64(li.SalesCount),
			BatteryHealth:      li.BatteryHealth,
			AppearanceGrade:    li.AppearanceGrade,
			FunctionalGrade:    li.FunctionalGrade,
			ConditionId:        li.ConditionId,
			IsOffcialCertified: li.IsOfficialCertified,
			DeliveryTag:        li.DeliveryTag,
		}
		lis = append(lis, lists)
	}
	return &user.GoodShowResp{List: lis}, nil
}
