package main

import (
	"go1f/pkg/server"
	"log"

	"go1f/pkg/db"
)

func main() {
	err := db.Init("scheduler.db")
	if err != nil {
		log.Fatal(err)
	}
	server.Run()
}
