package apiserver

import (
	"database/sql"
	"gowebuiystu/app/store/sqlstore"
	"net/http"

	_ "github.com/lib/pq"
)

func StartServer(cfg Config) error {
	db, err := NewDB(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	store := sqlstore.New(db)

	srv := NewServer(store)

	return http.ListenAndServe(cfg.Addr, srv.router)
}

func NewDB(dbURL string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}
