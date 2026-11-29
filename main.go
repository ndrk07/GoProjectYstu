package main

import (
	"gowebuiystu/app/apiserver"
	"log"
)

func main() {
	err := apiserver.StartServer(config)
	if err != nil {
		log.Fatal(err)
	}
}
