package apiserver

import (
	"encoding/json"
	"gowebuiystu/app/model"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

type request struct {
	Name     string  `json:"name"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
}

// see catalog
func (s *server) handleCatalog() http.HandlerFunc {
	tmpl, err := template.ParseFiles("templates/catalog.html")
	if err != nil {
		log.Println(err)
		return nil
	}

	return func(w http.ResponseWriter, r *http.Request) {
		if err := tmpl.Execute(w, nil); err != nil {
			log.Println(err)
			return
		}
	}
}

// get catalog
func (s *server) handleGetCatalog() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		products, err := s.store.Product().GetAllProducts()
		if err != nil {
			log.Println(err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(products); err != nil {
			log.Println(err)
			return
		}
	}
}

func (s *server) handleAdminCatalog() http.HandlerFunc {
	tmpl, err := template.ParseFiles("templates/admin.html")
	if err != nil {
		log.Println(err)
		return nil
	}

	return func(w http.ResponseWriter, r *http.Request) {
		if err := tmpl.Execute(w, nil); err != nil {
			log.Println(err)
			return
		}
	}
}

// admin create product
func (s *server) handleCreateProductCatalog() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req := &request{}

		if err := json.NewDecoder(r.Body).Decode(req); err != nil {
			log.Println(err)
			return
		}

		p := &model.Product{
			Name:     req.Name,
			Quantity: req.Quantity,
			Price:    req.Price,
		}

		if err := s.store.Product().Create(p); err != nil {
			log.Println(err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(p); err != nil {
			log.Println(err)
			return
		}
	}
}

func (s *server) handleUpdateProductCatalog() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		productID, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			log.Println(err)
			return
		}

		req := &request{}

		if err := json.NewDecoder(r.Body).Decode(req); err != nil {
			log.Println(err)
			return
		}

		p := &model.Product{
			ID:       productID,
			Name:     req.Name,
			Quantity: req.Quantity,
			Price:    req.Price,
		}

		if err := s.store.Product().Update(p); err != nil {
			log.Println(err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(p); err != nil {
			log.Println(err)
			return
		}
	}
}
