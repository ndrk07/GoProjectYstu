package apiserver

import (
	"database/sql"
	"encoding/json"
	"errors"
	"gowebuiystu/app/model"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

func (s *server) handleMyOrders() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("templates/user_orders.html")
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

// handle see order
func (s *server) handleOrder() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("templates/order.html")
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

// post orders
func (s *server) handleNewOrder() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := r.Context().Value(ctxKeyUser).(*model.User)
		if !ok {
			http.Error(w, "user autorization error", http.StatusNetworkAuthenticationRequired)
			return
		}

		order, err := s.store.Order().Create(u.ID)
		if err != nil {
			log.Println(err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(order); err != nil {
			log.Println(err)
			return
		}
	}
}

func (s *server) handleGetByIdOrder() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := r.Context().Value(ctxKeyUser).(*model.User)
		if !ok {
			http.Error(w, "user autorization error", http.StatusNetworkAuthenticationRequired)
			return
		}

		orders, err := s.store.Order().GetOrderById(u.ID)
		if err != nil {
			log.Println(err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(orders); err != nil {
			log.Println(err)
			return
		}
	}
}

// admin orders
func (s *server) handleAdminOrders() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("templates/admin_orders.html")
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

// get all orders admin
func (s *server) handleAdminViewOrders() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orders, err := s.store.Order().GetOrders()
		if err != nil {
			log.Println(err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(orders); err != nil {
			log.Println(err)
			return
		}
	}
}

func (s *server) handleUpdateOrder() http.HandlerFunc {

	type request struct {
		Status string `json:"status"`
	}

	return func(w http.ResponseWriter, r *http.Request) {
		orderID, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			log.Println(err)
			return
		}

		req := &request{}

		if err := json.NewDecoder(r.Body).Decode(req); err != nil {
			log.Println(err)
			return
		}

		if err := s.store.Order().UpdateStatus(orderID, req.Status); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				log.Println("error no rows update")
				return
			}
			log.Println(err)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}

func (s *server) handleDeleteOrder() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orderID, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			log.Println(err)
			return
		}

		if err := s.store.Order().Delete(orderID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				log.Println("error no rows update")
				return
			}
			log.Println(err)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
