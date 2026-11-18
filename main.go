package main

import (
	"greenport/activity"
	"greenport/db"
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	dbPath := os.Getenv("GREENPORT_DB")
	if dbPath == "" {
		dbPath = "greenport.db"
	}

	database := db.Connect("file:" + dbPath + "?cache=shared&_pragma=foreign_keys(1)")
	defer database.Close()

	repo := activity.NewRepository(database)
	handler := activity.NewHandler(repo)

	r := gin.Default()
	_ = r.SetTrustedProxies(nil)

	api := r.Group("/api")
	{
		api.GET("/activities", handler.List)
		api.GET("/activities/facets", handler.Facets)
		api.GET("/activities/:id", handler.Get)
		api.GET("/activities/:id/related", handler.Related)
	}

	// Writes are only registered when an admin token is configured, so they stay off by default.
	if token := os.Getenv("GREENPORT_ADMIN_TOKEN"); token != "" {
		admin := api.Group("", requireAdmin(token))
		admin.PUT("/activities/:id", handler.Update)
	} else {
		log.Println("GREENPORT_ADMIN_TOKEN not set: activity editing is disabled")
	}

	r.StaticFile("/", "./public/index.html")
	r.Static("/css", "./public/css")
	r.Static("/components", "./public/components")
	r.Static("/img", "./public/img")

	log.Println("Server running on http://localhost:8080")
	if err := r.Run(); err != nil {
		log.Fatal(err)
	}
}
