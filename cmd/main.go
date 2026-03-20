package main

import (
	"fmt"
	"log"
	"task-manager/internal/config"
	"task-manager/internal/handler"
	"task-manager/internal/server"

	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Ошибка загрузки .env файла")
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Приложение успешно загружно по порту: " + cfg.AppPort)

	handler.InitRoutes()

	err = server.StartServer(cfg.AppPort)
	if err != nil {
		fmt.Println(err)
		return
	}

}
