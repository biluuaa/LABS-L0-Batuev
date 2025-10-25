package cache

import (
	"log"
	"sync"

	"order-service/internal/db"
	"order-service/internal/model"
)

type Cache struct {
	data map[string]model.Order
	mu   sync.RWMutex
}

var Instance *Cache

func Init() {
	Instance = &Cache{
		data: make(map[string]model.Order),
	}
	log.Println("🧠 Инициализация кэша...")
	cache, err := db.GetAllOrders()
	if err != nil {
		log.Println("⚠️ Не удалось восстановить кэш из БД:", err)
	} else {
		Instance.data = cache
		log.Printf("✅ Кэш восстановлен из БД: %d записей", len(cache))
	}
}

func (c *Cache) Set(id string, order model.Order) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[id] = order
}

func (c *Cache) Get(id string) (model.Order, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	order, ok := c.data[id]
	return order, ok
}
