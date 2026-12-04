package apiserver

import (
	"context"
	"errors"
	"gowebuiystu/app/model"
	"gowebuiystu/app/store/sqlstore"
	"html/template"
	"log"
	"net/http"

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
	s.router.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))
	s.router.HandleFunc("/", s.handleStart())
	// autorization
	s.router.HandleFunc("/signup", s.handleSignUp())
	s.router.HandleFunc("/signin", s.handleSignIn())
	s.router.HandleFunc("/logout", s.handleLogout())
	// catalog
	s.router.HandleFunc("/catalog", s.handleCatalog())
	s.router.HandleFunc("GET /api/products", s.handleGetCatalog())
	s.router.Handle("GET /admin/products", s.middlewareCheckAdmin(s.handleAdminCatalog()))
	s.router.Handle("POST /api/admin/products", s.middlewareCheckAdmin(s.handleCreateProductCatalog()))
	s.router.Handle("PUT /api/admin/products", s.middlewareCheckAdmin(s.handleUpdateProductCatalog()))
	s.router.Handle("DELETE /api/admin/products", s.middlewareCheckAdmin(s.handleDeleteProductCatalog()))
	// cart
	s.router.HandleFunc("/cart", s.handleCart())
	s.router.HandleFunc("POST /api/cart", s.handleAddCart())
	s.router.HandleFunc("GET /api/cart", s.handleViewCart())
	s.router.HandleFunc("PUT /api/cart", s.handleUpdateCart())
	s.router.HandleFunc("DELETE /api/cart", s.handleDeleteCart())
	// orders
	s.router.HandleFunc("GET /myorders", s.handleMyOrders())
	s.router.HandleFunc("GET /api/myorders", s.handleGetByIdOrder())

	s.router.HandleFunc("/order", s.handleOrder())
	s.router.HandleFunc("POST /api/orders", s.handleNewOrder())

	s.router.Handle("/admin/orders", s.middlewareCheckAdmin(s.handleAdminOrders()))
	s.router.Handle("GET /api/admin/orders", s.middlewareCheckAdmin(s.handleAdminViewOrders()))
	s.router.Handle("PUT /api/admin/orders", s.middlewareCheckAdmin(s.handleUpdateOrder()))
	s.router.Handle("DELETE /api/admin/orders", s.middlewareCheckAdmin(s.handleDeleteOrder()))
	// order items
	s.router.HandleFunc("GET /order-details", s.handleOrderItems())
	s.router.HandleFunc("GET /api/order-details/{id}", s.handleGetOrderItemsById())

	s.router.Handle("/admin/order-details", s.middlewareCheckAdmin(s.handleAdminViewOrderItems()))
	s.router.Handle("POST /api/admin/order-details", s.middlewareCheckAdmin(s.handleCreateOrderItem()))
	s.router.Handle("PUT /api/admin/order-details", s.middlewareCheckAdmin(s.handleUpdateOrderItem()))
	s.router.Handle("DELETE /api/admin/order-details", s.middlewareCheckAdmin(s.handleDeleteOrderItem()))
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

// middleware to check admin
func (s *server) middlewareCheckAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, ok := r.Context().Value(ctxKeyUser).(*model.User)
		if !ok || u.Role != "admin" {
			http.Error(w, "Admin: insufficient permissions", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// middleware to check autorization
func (s *server) middlewareAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var currentUser any = 0
		session, err := s.sessionStore.Get(r, sessionName)
		if err != nil {
			http.Error(w, "Error server read session", http.StatusInternalServerError)
			return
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

func (s *server) errorTmpl(w http.ResponseWriter, tmpl *template.Template, err error) {
	data := map[string]any{
		"HaveError": err,
	}

	if err := tmpl.Execute(w, data); err != nil {
		log.Println(err)
		return
	}
}
