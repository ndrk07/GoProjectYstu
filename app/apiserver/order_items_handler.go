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

func (s *server) handleAdminViewOrderItems() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("templates/admin_order_details.html")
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

// create order item
func (s *server) handleCreateOrderItem() http.HandlerFunc {

	type request struct {
		OrderID   int `json:"order_id"`
		ProductID int `json:"product_id"`
		Quantity  int `json:"quantity"`
	}

	return func(w http.ResponseWriter, r *http.Request) {

		req := &request{}

		if err := json.NewDecoder(r.Body).Decode(req); err != nil {
			log.Println(err)
			return
		}

		product, err := s.store.Product().GetById(req.ProductID)
		if err != nil {
			log.Println(err)
			return
		}

		orderItem := &model.OrderItem{
			Order_id:   req.OrderID,
			Product_id: req.ProductID,
			Quantity:   req.Quantity,
			Price:      product.Price,
		}

		if err := s.store.OrderItem().Create(orderItem); err != nil {
			log.Println(err)
			return
		}

		if err := s.store.OrderItem().NewSum(orderItem.Order_id); err != nil {
			log.Println(err)
			return
		}

		w.WriteHeader(http.StatusCreated)
	}
}

// update
func (s *server) handleUpdateOrderItem() http.HandlerFunc {
	type request struct {
		OrderID   int `json:"order_id"`
		ProductID int `json:"product_id"`
		Quantity  int `json:"quantity"`
	}

	return func(w http.ResponseWriter, r *http.Request) {

		req := &request{}

		if err := json.NewDecoder(r.Body).Decode(req); err != nil {
			log.Println(err)
			return
		}
		if req.Quantity < 1 {
			http.Error(w, "quantity < 1 error", http.StatusBadRequest)
			return
		}

		if err := s.store.OrderItem().Update(req.OrderID, req.ProductID, req.Quantity); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.Error(w, "Product not in Order", http.StatusNotFound)
				return
			}
			log.Println(err)
			return
		}

		if err := s.store.OrderItem().NewSum(req.OrderID); err != nil {
			log.Println(err)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}

// delete
func (s *server) handleDeleteOrderItem() http.HandlerFunc {

	type request struct {
		OrderID   int `json:"order_id"`
		ProductID int `json:"product_id"`
	}

	return func(w http.ResponseWriter, r *http.Request) {

		req := &request{}

		if err := json.NewDecoder(r.Body).Decode(req); err != nil {
			log.Println(err)
			return
		}

		if err := s.store.OrderItem().Delete(req.OrderID, req.ProductID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.Error(w, "Product not in Order", http.StatusNotFound)
				return
			}
			log.Println(err)
			return
		}

		if err := s.store.OrderItem().NewSum(req.OrderID); err != nil {
			log.Println(err)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
