package router

import "github.com/gin-gonic/gin"

func Register(c *gin.Engine) {
	c.POST("/register", UserRegister)
	c.POST("/login", UserLogin)
	c.POST("/sendSms", SendSms)
	c.POST("/add", GoodAdd)
	c.POST("/list", GoodList)
	c.POST("/show", GoodShow)
}
