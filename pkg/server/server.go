package server

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"go1f/pkg/api"
	"go1f/pkg/db"
)

func Run() {
	err := db.Init("scheduler.db")
	if err != nil {
		panic(err)
	}

	api.Init()

	http.Handle("/", http.FileServer(http.Dir("./web")))

	fmt.Println("Запускаем сервер")

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	err = http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal(err)
	}
}
