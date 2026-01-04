package main

import (
	"web-scraping/db"
	"web-scraping/routes"

	"github.com/gin-gonic/gin"
)

func main() {

	err := db.InitDb()
	if err != "" {
		panic(err)
	}
	server := gin.Default()
	routes.RegisterRoutes(server)
	server.Run(":8080")

}
