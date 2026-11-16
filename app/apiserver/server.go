package apiserver

import (
	"gowebuiystu/app/store/sqlstore"
	"io"
	"net/http"
)

type server struct {
	router *http.ServeMux
	store  *sqlstore.Store
}

func NewServer(db *sqlstore.Store) *server {
	s := &server{
		router: http.NewServeMux(),
		store:  db,
	}

	s.configurate()

	return s
}

func (s *server) configurate() {
	s.router.HandleFunc("/", s.handleStart())
}

func (s *server) handleStart() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "hello")
	}
}
