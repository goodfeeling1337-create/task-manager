package main

import (
	"context"
	"fmt"
	"log"
	"task-manager/internal/config"
	storage "task-manager/internal/database"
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

	db, err := storage.ConnectToDB(cfg)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("БД успешно загружена: ", db)

	h := handler.NewHandler(db, cfg.JWTSecret)
	h.InitRoutes()
	defer db.Close(context.Background())

	err = server.StartServer(cfg.AppPort)
	if err != nil {
		fmt.Println(err)
		return
	}

}
