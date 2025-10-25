package nats

import (
	"encoding/json"
	"log"

	"order-service/internal/cache"
	"order-service/internal/db"
	"order-service/internal/model"

	stan "github.com/nats-io/stan.go"
)

const (
	clusterID = "test-cluster"
	clientID  = "order-subscriber"
	channel   = "orders"
)

func StartSubscriber() {
	sc, err := stan.Connect(clusterID, clientID, stan.NatsURL(stan.DefaultNatsURL))
	if err != nil {
		log.Fatal("❌ Не удалось подключиться к NATS Streaming:", err)
	}
	defer sc.Close()

	_, err = sc.Subscribe(channel, func(msg *stan.Msg) {
		var order model.Order
		if err := json.Unmarshal(msg.Data, &order); err != nil {
			log.Printf("❌ Ошибка парсинга JSON: %v", err)
			return
		}

		if order.OrderUID == "" {
			log.Println("⚠️ Получен заказ без order_uid — пропускаем")
			return
		}

		if err := db.SaveOrder(order); err != nil {
			log.Printf("❌ Ошибка сохранения в БД: %v", err)
			return
		}

		cache.Instance.Set(order.OrderUID, order)
		log.Printf("✅ Заказ %s сохранён и закэширован", order.OrderUID)
	}, stan.DurableName("order-durable"))
	if err != nil {
		log.Fatal("❌ Ошибка подписки:", err)
	}

	log.Println("📡 Подписка на канал 'orders' активна")
	select {}
}
