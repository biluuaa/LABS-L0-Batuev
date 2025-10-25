package http

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"

	"order-service/internal/cache"
)

func StartServer() {
	r := http.NewServeMux()

	r.HandleFunc("/api/order/", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Path[len("/api/order/"):]
		if id == "" {
			http.Error(w, "order_uid не указан", http.StatusBadRequest)
			return
		}

		order, ok := cache.Instance.Get(id)
		if !ok {
			http.Error(w, "Заказ не найден", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(order)
	})

	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		tmpl := template.Must(template.ParseFiles("web/index.html"))
		tmpl.Execute(w, nil)
	})

	log.Println("🌐 HTTP-сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
