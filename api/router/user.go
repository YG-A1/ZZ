package router

import (
	"ZZ/api/client"
	"ZZ/api/consts"
	"ZZ/api/request"
	user "ZZ/rpc/proto"
	"ZZ/service/pkg"
	"github.com/gin-gonic/gin"
	"net/http"
)

func UserRegister(c *gin.Context) {
	var data request.Users
	err := c.ShouldBind(&data)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": 500,
			"msg":  "未接收到参数",
			"data": nil,
		})
		return
	}
	register, err := client.UserRegister(c, &user.UserRegisterReq{
		Phone:    data.Phone,
		Password: data.Password,
	})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": 500,
			"msg":  "注册失败",
			"data": nil,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "注册成功",
		"data": register,
	})
}
func UserLogin(c *gin.Context) {
	var data request.Users
	err := c.ShouldBind(&data)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": 500,
			"msg":  "未接收到参数",
			"data": nil,
		})
		return
	}
	login, err := client.UserLogin(c, &user.UserLoginReq{
		Phone:    data.Phone,
		Password: data.Password,
	})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": 500,
			"msg":  "登录失败",
			"data": nil,
		})
		return
	}
	token, err := pkg.NewJWT(consts.JWTSecretKey).CreateToken(pkg.CustomClaims{ID: uint(login.Id)})

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "登录成功",
		"data": token,
	})
}
func SendSms(c *gin.Context) {
	var data request.Users
	err := c.ShouldBind(&data)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": 500,
			"msg":  "未接收到参数",
			"data": nil,
		})
		return
	}
	sms, err := client.SendSms(c, &user.SendSmsReq{
		Phone: data.Phone,
	})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": 500,
			"msg":  "发送失败",
			"data": nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "发送成功",
		"data": sms,
	})
}
func GoodAdd(c *gin.Context) {
	var data request.Goods
	err := c.ShouldBind(&data)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": 500,
			"msg":  "未接收到参数",
			"data": nil,
		})
		return
	}
	add, err := client.GoodAdd(c, &user.GoodAddReq{
		GoodId:             int64(data.GoodId),
		GoodName:           data.GoodName,
		Description:        data.Description,
		BrandId:            int64(data.BrandId),
		CategoryId:         int64(data.CategoryId),
		Price:              float32(data.Price),
		Stock:              int64(data.Stock),
		SalesCount:         int64(data.SalesCount),
		BatteryHealth:      data.BatteryHealth,
		AppearanceGrade:    data.AppearanceGrade,
		FunctionalGrade:    data.FunctionalGrade,
		ConditionId:        data.ConditionId,
		IsOffcialCertified: data.IsOfficialCertified,
		DeliveryTag:        data.DeliveryTag,
	})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": 500,
			"msg":  "添加失败",
			"data": nil,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "添加成功",
		"data": add,
	})
}
func GoodList(c *gin.Context) {
	var data request.Goods
	err := c.ShouldBind(&data)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": 500,
			"msg":  "未找到参数",
			"data": nil,
		})
		return
	}
	list, err := client.GoodList(c, &user.GoodListReq{})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": 500,
			"msg":  "展示失败",
			"data": nil,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "展示成功",
		"data": list,
	})
}
func GoodShow(c *gin.Context) {
	var data request.Goods
	err := c.ShouldBind(&data)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": 500,
			"msg":  "未接收到参数",
			"data": nil,
		})
		return
	}
	show, err := client.GoodShow(c, &user.GoodShowReq{GoodName: data.GoodName})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": 500,
			"msg":  "展示失败",
			"data": nil,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "展示成功",
		"data": show,
	})
}
