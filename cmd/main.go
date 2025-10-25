package main

import (
	"log"

	"order-service/internal/cache"
	"order-service/internal/db"
	"order-service/internal/http"
	"order-service/internal/nats"
)

func main() {
	log.Println("🗄️ Инициализация БД...")
	db.InitDB()

	log.Println("🧠 Инициализация кэша...")
	cache.Init()

	go func() {
		log.Println("📡 Запуск NATS-подписчика...")
		nats.StartSubscriber()
	}()

	log.Println("🚀 Запуск HTTP-сервера...")
	http.StartServer()
}
