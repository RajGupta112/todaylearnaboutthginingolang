package main

import (
	"log"

	"ginmastery/internal/routes"
)

func main() {

	r := routes.RegisteredRoutes()

	log.Println("🚀 Gin server running on :8080")
	r.Run(":8080") 

}
