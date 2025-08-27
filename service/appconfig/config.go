package appconfig

import (
	"fmt"
	"github.com/spf13/viper"
)

type Conf struct {
	Mysql struct {
		User     string
		Password string
		Host     string
		Port     int
		Database string
	}
	Redis struct {
		Addr   string
		Passwd string
		Db     int
	}
}

var AppConfig Conf

func Init() {
	viper.SetConfigFile("./appconfig/dev.yaml")
	err := viper.ReadInConfig()
	if err != nil {
		fmt.Println("配置读取失败")
		return
	} else {
		fmt.Println("配置读取成功")
	}
	err = viper.Unmarshal(&AppConfig)
	fmt.Println(AppConfig)
	if err != nil {
		fmt.Println("配置解析失败")
		return
	} else {
		fmt.Println("配置解析成功")
	}
}
