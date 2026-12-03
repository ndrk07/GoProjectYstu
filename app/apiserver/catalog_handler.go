package apiserver

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
)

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
