package main

import (
	"gowebuiystu/app/apiserver"
	"log"
)

var config = apiserver.Config{
	Addr:        ":8080",
	DatabaseURL: "postgres://postgres:an101978@127.0.0.1:5432/users?sslmode=disable",
}

func main() {
	err := apiserver.StartServer(config)
	if err != nil {
		log.Fatal(err)
	}
}
