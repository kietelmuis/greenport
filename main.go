package main

import (
	"context"
	"greenport/activity"
	"greenport/auth"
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

	database := db.Connect("file:" + dbPath + "?cache=shared&_pragma=foreign_keys(1)&_time_format=sqlite")
	defer database.Close()

	if len(os.Args) > 1 && os.Args[1] == "add-editor" {
		if err := addEditor(context.Background(), database, os.Args[2:]); err != nil {
			log.Fatal(err)
		}

		log.Println("page editor added")

		return
	}

	repo := activity.NewRepository(database)
	handler := activity.NewHandler(repo)
	authn := auth.New(database)

	r := gin.Default()
	_ = r.SetTrustedProxies(nil)

	api := r.Group("/api")
	{
		api.GET("/activities", handler.List)
		api.GET("/activities/facets", handler.Facets)
		api.GET("/activities/:id", handler.Get)
		api.GET("/activities/:id/related", handler.Related)
		api.POST("/login", authn.Login)
		api.PUT("/activities/:id", authn.Require(), handler.Update)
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
