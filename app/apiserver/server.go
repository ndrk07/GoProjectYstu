package apiserver

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"gowebuiystu/app/model"
	"gowebuiystu/app/store/sqlstore"
	"html/template"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/sessions"
)

const (
	sessionName      = "ystuwebui"
	ctxKeyUser  int8 = iota
)

var (
	errAutorization = errors.New("Autorization error")
)

type server struct {
	router       *http.ServeMux
	store        *sqlstore.Store
	sessionStore sessions.Store
}

func NewServer(db *sqlstore.Store, sessionStore sessions.Store) *server {
	s := &server{
		router:       http.NewServeMux(),
		store:        db,
		sessionStore: sessionStore,
	}

	s.configurate()

	return s
}

func (s *server) configurate() {
	s.router.HandleFunc("/", s.handleStart())
	s.router.HandleFunc("/signup", s.handleSignUp())
	s.router.HandleFunc("/signin", s.handleSignIn())
	s.router.HandleFunc("/logout", s.handleLogout())

	s.router.HandleFunc("/catalog", s.handleCatalog())
	s.router.HandleFunc("/api/products", s.handleGetCatalog())

	s.router.HandleFunc("/cart", s.handleCart())
	s.router.HandleFunc("POST /api/cart", s.handleAddCart())
	s.router.HandleFunc("GET /api/cart", s.handleViewCart())
	s.router.HandleFunc("PUT /api/cart/{id}", s.handleUpdateCart())

	s.router.HandleFunc("/order", s.handleOrder())
	// s.router.HandleFunc("GET /api/orders/{id}", s.handleViewOrder())
	s.router.HandleFunc("POST /api/orders", s.handleNewOrder())
}

func (s *server) handleStart() http.HandlerFunc {
	tmpl, err := template.ParseFiles("templates/mainpage.html")
	if err != nil {
		log.Println(err)
		return nil
	}

	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := r.Context().Value(ctxKeyUser).(*model.User)
		data := map[string]any{
			"IsAuthenticated": ok,
			"User":            u,
		}

		if err := tmpl.Execute(w, data); err != nil {
			log.Println(err)
			return
		}
	}
}

// middleware to check autorization
func (s *server) middlewareAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var currentUser any = 0
		session, err := s.sessionStore.Get(r, sessionName)
		if err != nil {
			http.Error(w, "Error server read session", http.StatusInternalServerError)
		}

		id, ok := session.Values["user_id"]
		if ok {
			u, err := s.store.User().Find(id.(int))
			if err == nil {
				currentUser = u
			}
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKeyUser, currentUser)))
	})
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

func (s *server) handleSignUp() http.HandlerFunc {
	tmpl, err := template.ParseFiles("templates/signup.html")
	if err != nil {
		log.Println(err)
		return nil
	}

	type request struct {
		name           string
		password       string
		repeatPassword string
		role           string
	}

	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			req := &request{
				name:           r.FormValue("name"),
				password:       r.FormValue("pw"),
				repeatPassword: r.FormValue("pw_ag"),
				role:           "client",
			}

			if req.password != req.repeatPassword {
				s.errorTmpl(w, tmpl, errors.New("Passwords must be same and bigger than 8"))
				return
			}

			u := &model.User{
				Name:     req.name,
				Password: req.password,
				Role:     req.role,
			}

			if err := s.store.User().Create(u); err != nil {
				log.Println(err)
				return
			}
			u.Sanitize()
			http.Redirect(w, r, "/", http.StatusSeeOther)
		} else {
			_, ok := r.Context().Value(ctxKeyUser).(*model.User)
			data := map[string]any{
				"IsAuthenticated": ok,
				"HaveError":       nil,
			}
			if err := tmpl.Execute(w, data); err != nil {
				log.Println(err)
				return
			}
		}
	}
}

func (s *server) handleSignIn() http.HandlerFunc {
	tmpl, err := template.ParseFiles("templates/signin.html")
	if err != nil {
		log.Println(err)
		return nil
	}

	type request struct {
		name     string
		password string
	}

	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			req := &request{
				name:     r.FormValue("name"),
				password: r.FormValue("pw"),
			}

			u, err := s.store.User().FindByName(req.name)
			if err != nil || !u.ComparePassword(req.password) {
				s.errorTmpl(w, tmpl, errors.New("Autorization error"))
				return
			}

			session, err := s.sessionStore.Get(r, sessionName)
			if err != nil {
				http.Error(w, "Session error", http.StatusInternalServerError)
				return
			}

			session.Values["user_id"] = u.ID
			if err := s.sessionStore.Save(r, w, session); err != nil {
				http.Error(w, "Session save error", http.StatusInternalServerError)
				return
			}

			http.Redirect(w, r, "/", http.StatusSeeOther)
		} else {
			_, ok := r.Context().Value(ctxKeyUser).(*model.User)
			data := map[string]any{
				"IsAuthenticated": ok,
				"HaveError":       nil,
			}
			if err := tmpl.Execute(w, data); err != nil {
				log.Println(err)
				return
			}
		}
	}
}

func (s *server) handleLogout() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, err := s.sessionStore.Get(r, sessionName)
		if err != nil {
			http.Error(w, "Error get session", http.StatusInternalServerError)
			return
		}

		delete(session.Values, "user_id")
		session.Options.MaxAge = -1

		if err := s.sessionStore.Save(r, w, session); err != nil {
			http.Error(w, "Session save error", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func (s *server) errorTmpl(w http.ResponseWriter, tmpl *template.Template, err error) {
	data := map[string]any{
		"HaveError": err,
	}

	if err := tmpl.Execute(w, data); err != nil {
		log.Println(err)
		return
	}
}
