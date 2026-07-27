package main

import (
	"log"
	"lost-and-found/config"
	_ "lost-and-found/docs"
	"lost-and-found/router"
)

// @title           LostAndFound API
// @version         1.0
// @description     失物招领系统后端 API 接口文档
// @host            localhost:9001
// @BasePath        /api/v1

func main() {

	config.InitConfig()

	r := router.SetupRouter()

	Port := config.AppConfig.App.Port
	if Port == "" {
		Port = ":8080"
	}

	err := r.Run(Port)
	if err != nil {
		log.Fatal(err)
	}
}
