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

	if len(os.Args) > 1 && os.Args[1] == "add-editor" {
		if err := addEditor(context.Background(), database, os.Args[2:]); err != nil {
			log.Fatal(err)
		}

		log.Println("page editor added")

		return
	}

	activities := activity.NewHandler(database)
	authenticator := auth.New(database)

	router := gin.Default()
	_ = router.SetTrustedProxies(nil)

	api := router.Group("/api")
	{
		api.GET("/activities", activities.List)
		api.GET("/activities/filters", activities.Filters)
		api.GET("/activities/:id", activities.Get)
		api.GET("/activities/:id/related", activities.Related)
		api.POST("/login", authenticator.Login)
		api.PUT("/activities/:id", authenticator.Require(), activities.Update)
	}

	router.StaticFile("/", "./public/index.html")
	router.Static("/css", "./public/css")
	router.Static("/components", "./public/components")
	router.Static("/img", "./public/img")

	log.Println("Server running on http://localhost:8080")
	if err := router.Run(); err != nil {
		log.Fatal(err)
	}
}
