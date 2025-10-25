package db

import (
	"database/sql"
	"encoding/json"
	"log"
	"time"

	"order-service/internal/model"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func InitDB() {
	var err error
	psqlInfo := "host=localhost port=5432 user=orderuser password=orderpass dbname=orderdb sslmode=disable"
	DB, err = sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatal("❌ Не удалось подключиться к БД:", err)
	}
	if err = DB.Ping(); err != nil {
		log.Fatal("❌ Не удалось пингануть БД:", err)
	}

	createTable := `
	CREATE TABLE IF NOT EXISTS orders (
		order_uid TEXT PRIMARY KEY,
		track_number TEXT,
		entry TEXT,
		delivery JSONB,
		payment JSONB,
		items JSONB,
		locale TEXT,
		internal_signature TEXT,
		customer_id TEXT,
		delivery_service TEXT,
		shardkey TEXT,
		sm_id INTEGER,
		date_created TIMESTAMP WITH TIME ZONE,
		oof_shard TEXT
	);`
	_, err = DB.Exec(createTable)
	if err != nil {
		log.Fatal("❌ Ошибка создания таблицы:", err)
	}
	log.Println("✅ БД инициализирована")
}

func SaveOrder(order model.Order) error {
	deliveryJSON, _ := json.Marshal(order.Delivery)
	paymentJSON, _ := json.Marshal(order.Payment)
	itemsJSON, _ := json.Marshal(order.Items)

	_, err := DB.Exec(`
		INSERT INTO orders (
			order_uid, track_number, entry, delivery, payment, items,
			locale, internal_signature, customer_id, delivery_service,
			shardkey, sm_id, date_created, oof_shard
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		ON CONFLICT (order_uid) DO NOTHING`,
		order.OrderUID,
		order.TrackNumber,
		order.Entry,
		deliveryJSON,
		paymentJSON,
		itemsJSON,
		order.Locale,
		order.InternalSignature,
		order.CustomerID,
		order.DeliveryService,
		order.Shardkey,
		order.SmID,
		order.DateCreated,
		order.OofShard,
	)
	return err
}

func GetAllOrders() (map[string]model.Order, error) {
	rows, err := DB.Query(`
		SELECT order_uid, track_number, entry, delivery::text, payment::text, items::text,
		       locale, internal_signature, customer_id, delivery_service,
		       shardkey, sm_id, date_created, oof_shard
		FROM orders`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cache := make(map[string]model.Order)
	for rows.Next() {
		var o model.Order
		var deliveryStr, paymentStr, itemsStr string
		var dateCreated time.Time

		err := rows.Scan(
			&o.OrderUID,
			&o.TrackNumber,
			&o.Entry,
			&deliveryStr,
			&paymentStr,
			&itemsStr,
			&o.Locale,
			&o.InternalSignature,
			&o.CustomerID,
			&o.DeliveryService,
			&o.Shardkey,
			&o.SmID,
			&dateCreated,
			&o.OofShard,
		)
		if err != nil {
			return nil, err
		}
		o.DateCreated = dateCreated

		json.Unmarshal([]byte(deliveryStr), &o.Delivery)
		json.Unmarshal([]byte(paymentStr), &o.Payment)
		json.Unmarshal([]byte(itemsStr), &o.Items)

		cache[o.OrderUID] = o
	}
	return cache, nil
}
