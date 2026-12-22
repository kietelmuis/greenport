package main

import (
	"greenport/activity"
	"greenport/auth"
	"greenport/db"
	"greenport/proposal"
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	loadEnv(".env")

	if len(os.Args) > 1 && os.Args[1] == "hash-password" {
		if err := hashPassword(); err != nil {
			log.Fatal(err)
		}

		return
	}

	dbPath := os.Getenv("GREENPORT_DB")

	if dbPath == "" {
		dbPath = "greenport.db"
	}

	database := db.Connect("file:" + dbPath + "?cache=shared&_pragma=foreign_keys(1)&_time_format=sqlite")

	authenticator, err := auth.New(database, os.Getenv("GREENPORT_EMAIL"), os.Getenv("GREENPORT_PASSWORD_HASH"))
	if err != nil {
		log.Fatal(err)
	}

	activities := activity.NewHandler(database)
	proposals := proposal.NewHandler(proposal.Config{
		Host:     os.Getenv("GREENPORT_SMTP_HOST"),
		Port:     os.Getenv("GREENPORT_SMTP_PORT"),
		User:     os.Getenv("GREENPORT_SMTP_USER"),
		Password: os.Getenv("GREENPORT_SMTP_PASSWORD"),
		From:     os.Getenv("GREENPORT_SMTP_FROM"),
		To:       os.Getenv("GREENPORT_PROPOSAL_TO"),

		PublicURL: os.Getenv("GREENPORT_PUBLIC_URL"),

		RecaptchaSiteKey: os.Getenv("GREENPORT_RECAPTCHA_SITE_KEY"),
		RecaptchaSecret:  os.Getenv("GREENPORT_RECAPTCHA_SECRET"),
	}, database)

	router := gin.Default()
	_ = router.SetTrustedProxies(nil)

	api := router.Group("/api")
	{
		api.GET("/activities", activities.List)
		api.GET("/activities/filters", activities.Filters)
		api.GET("/activities/:id", activities.Get)
		api.GET("/activities/:id/related", activities.Related)
		api.POST("/login", authenticator.Login)
		api.POST("/logout", authenticator.Require(), authenticator.Logout)
		api.GET("/proposals", proposals.Status)
		api.GET("/proposals/challenge", proposals.Challenge)
		api.POST("/proposals", proposals.Submit)
		api.POST("/proposals/review", proposals.Review)
		api.POST("/proposals/confirm", proposals.Confirm)
		api.POST("/proposals/reject", proposals.Reject)

		pending := api.Group("/proposals/pending", authenticator.Require())
		pending.GET("", proposals.List)
		pending.GET("/:id", proposals.Review)
		pending.POST("/:id/confirm", proposals.Confirm)
		pending.POST("/:id/reject", proposals.Reject)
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
