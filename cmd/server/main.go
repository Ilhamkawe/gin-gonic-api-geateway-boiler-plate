package main

import (
	"crowdfunding-gateway/internal/app"
	"log"
)

// @title Crowdfunding Gateway API
// @version 1.0
// @description A clean architecture API Gateway for crowdfunding platform
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.example.com/support
// @contact.email support@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api/v1

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
// @description Bearer token authentication

func main() {
	if err := app.Start(); err != nil {
		log.Fatal("Failed to start application:", err)
	}
}
