package apiserver

import (
	"gowebuiystu/app/model"
	"gowebuiystu/app/store/sqlstore"
	"html/template"
	"io"
	"log"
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
	s.router.HandleFunc("/signup", s.handleSignUp())
	s.router.HandleFunc("/signin", s.handleSignIn())
}

func (s *server) handleStart() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "hello")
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
				s.errorTmpl(w, tmpl, "Passwords must be same and bigger than 8")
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
			if err := tmpl.Execute(w, nil); err != nil {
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
				s.errorTmpl(w, tmpl, "Autorization error")
				return
			}

			http.Redirect(w, r, "/", http.StatusSeeOther)
		} else {
			if err := tmpl.Execute(w, nil); err != nil {
				log.Println(err)
				return
			}
		}
	}
}

func (s *server) errorTmpl(w http.ResponseWriter, tmpl *template.Template, err string) {
	if err := tmpl.Execute(w, err); err != nil {
		log.Println(err)
		return
	}
}
