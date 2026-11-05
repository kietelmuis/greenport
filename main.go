package main

import (
	"greenport/activity"
	"greenport/db"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	database := db.Connect("file:greenport.db?cache=shared&_pragma=foreign_keys(1)")
	defer database.Close()

	repo := activity.NewRepository(database)
	handler := activity.NewHandler(repo)

	r := gin.Default()

	api := r.Group("/api")
	{
		api.GET("/activities", handler.List)
		api.GET("/activities/facets", handler.Facets)
		api.GET("/activities/:id", handler.Get)
	}

	r.StaticFile("/", "./public/index.html")
	r.Static("/css", "./public/css")
	r.Static("/components", "./public/components")

	log.Println("Server running on http://localhost:8080")
	if err := r.Run(); err != nil {
		log.Fatal(err)
	}
}
