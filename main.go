package main

import (
	"log"

	"github.com/Skalette1/subscriptionService/internal/db"
	"github.com/Skalette1/subscriptionService/internal/routes"
)

func main() {
	database, err := db.ConnectDB()
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	r := routes.InitRouter()
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
