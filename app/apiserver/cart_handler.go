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

// handle see cart
func (s *server) handleCart() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("templates/cart.html")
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

// handle get cart
func (s *server) handleViewCart() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := r.Context().Value(ctxKeyUser).(*model.User)
		if !ok {
			http.Error(w, "user autorization error", http.StatusNetworkAuthenticationRequired)
			return
		}

		items, err := s.store.BasketItem().GetAllBasketItems(u.ID)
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

// update cart
func (s *server) handleUpdateCart() http.HandlerFunc {
	type request struct {
		Quantity int `json:"quantity"`
	}

	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := r.Context().Value(ctxKeyUser).(*model.User)
		if !ok {
			http.Error(w, "user autorization error", http.StatusNetworkAuthenticationRequired)
			return
		}

		product_id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			log.Println(err)
			return
		}

		req := &request{}
		if err := json.NewDecoder(r.Body).Decode(req); err != nil {
			log.Println(err)
			return
		}
		if req.Quantity < 1 {
			http.Error(w, "quantity < 1 error", http.StatusBadRequest)
			return
		}

		if err := s.store.BasketItem().Update(u.ID, product_id, req.Quantity); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.Error(w, "Product not in cart!", http.StatusNotFound)
				return
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}

// add product in cart
func (s *server) handleAddCart() http.HandlerFunc {

	type requestCart struct {
		ProductID int `json:"product_id"`
		Quantity  int `json:"quantity"`
	}

	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := r.Context().Value(ctxKeyUser).(*model.User)
		if !ok {
			http.Error(w, "user autorization error", http.StatusNetworkAuthenticationRequired)
			return
		}

		req := &requestCart{}
		if err := json.NewDecoder(r.Body).Decode(req); err != nil {
			log.Println(err)
			return
		}

		b := &model.BasketItem{
			User_id:    u.ID,
			Product_id: req.ProductID,
			Quantity:   req.Quantity,
		}

		if err := s.store.BasketItem().Create(b); err != nil {
			log.Println(err)
			return
		}

		w.WriteHeader(http.StatusCreated)
	}
}

// delete product cart
func (s *server) handleDeleteCart() http.HandlerFunc {

	type request struct {
		ProductID int `json:"product_id"`
	}

	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := r.Context().Value(ctxKeyUser).(*model.User)
		if !ok {
			http.Error(w, "user autorization error", http.StatusNetworkAuthenticationRequired)
			return
		}

		req := &request{}

		if err := json.NewDecoder(r.Body).Decode(req); err != nil {
			log.Println(err)
			return
		}

		if err := s.store.BasketItem().Delete(u.ID, req.ProductID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.Error(w, "Product not in cart!", http.StatusNotFound)
				return
			}
			log.Println(err)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
