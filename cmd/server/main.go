package main

import (
	"homework/internal/config"
	"homework/internal/dao"
	"homework/internal/pkg/logger"
	"homework/internal/router"
	"strconv"
)

func main() {
	//初始化配置
	//config.InitConfig()

	// 加载配置
	if err := config.Load(); err != nil {
		panic(err)
	}
	// 初始化logger
	logger.InitLogger(config.Cfg.Log.Level)
	//初始化数据库
	dao.InitMySQL(config.Cfg.MySQL.DSN)
	//初始化路由
	r := router.InitRouter()
	//启动服务
	err := r.Run(":" + strconv.Itoa(config.Cfg.App.Port))
	if err != nil {
		return
	}

}
