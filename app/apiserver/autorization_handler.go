package apiserver

import (
	"errors"
	"gowebuiystu/app/model"
	"html/template"
	"log"
	"net/http"
)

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

			if req.password != req.repeatPassword || len(req.password) < 8 || len(req.repeatPassword) < 8 {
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
