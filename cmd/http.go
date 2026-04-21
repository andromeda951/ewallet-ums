package cmd

import (
	"ewallet-ums/helper"
	"ewallet-ums/internal/api"
	"ewallet-ums/internal/services"
	"log"

	"github.com/gin-gonic/gin"
)

func ServeHTTP() {
	healtccheckService := &services.Healthcheck{}
	healthcheckAPI := &api.Healthcheck{
		HealthcheckServices: healtccheckService,
	}

	r := gin.Default()

	r.GET("/health", healthcheckAPI.HealthcheckHandlerHTTP)

	port := helper.GetEnv("PORT", "")
	err := r.Run(":" + port)
	if err != nil {
		log.Fatal(err)
	}
}
