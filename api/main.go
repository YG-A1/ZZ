package main

import (
	"ZZ/api/router"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	router.Register(r)
	r.Run("127.0.0.1:8080")
}
