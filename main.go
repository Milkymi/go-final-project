package main

import (
	"go1f/pkg/server"

	"go1f/pkg/db"
)

func main() {
	err := db.Init("scheduler.db")
	if err != nil {
		panic(err)
	}
	server.Run()
}
