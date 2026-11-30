package main

import (
	"log"
	"os"

	_ "github.com/Sent128/candidate-insurance-go.git/docs"
	"github.com/Sent128/candidate-insurance-go.git/internal/adapter/in/http/handler"
	"github.com/Sent128/candidate-insurance-go.git/internal/adapter/in/http/router"
	"github.com/Sent128/candidate-insurance-go.git/internal/adapter/out/persistence/memory"
	"github.com/Sent128/candidate-insurance-go.git/internal/core/domain"
	"github.com/Sent128/candidate-insurance-go.git/internal/core/service"
)

// @title           PolicyHub API
// @version         1.0
// @description     Example CRUD API with validation and RFC7807 ProblemDetails.
// @host            localhost:8080
// @BasePath        /api/v1
// @schemes         http
func main() {
	clock := domain.RealClock{}
	customerRepo := memory.NewCustomerRepository(clock)
	policyRepo := memory.NewPolicyRepository(clock)

	customerSvc := service.NewCustomerService(customerRepo, policyRepo, clock)
	policySvc := service.NewPolicyService(policyRepo, customerRepo, clock)

	customerHandler := handler.NewCustomerHandler(customerSvc)
	policyHandler := handler.NewPolicyHandler(policySvc)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r := router.New(customerHandler, policyHandler)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
