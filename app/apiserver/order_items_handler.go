package apiserver

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

func (s *server) handleOrderItems() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("templates/order_details.html")
		if err != nil {
			log.Println(err)
			return
		}
		if err := tmpl.Execute(w, nil); err != nil {
			log.Println(err)
			return
		}
	}
}

func (s *server) handleGetOrderItemsById() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orderID, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			log.Println(err)
			return
		}

		items, err := s.store.OrderItem().GetOrderItemsById(orderID)
		if err != nil {
			log.Println(err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(items); err != nil {
			log.Println(err)
			return
		}
	}
}
