package main

import (
	"log"

	_ "github.com/Sent128/candidate-insurance-go.git/docs"
	"github.com/Sent128/candidate-insurance-go.git/internal/application"
	"github.com/Sent128/candidate-insurance-go.git/internal/domain"
	"github.com/Sent128/candidate-insurance-go.git/internal/infrastructure/http/handler"
	"github.com/Sent128/candidate-insurance-go.git/internal/infrastructure/http/router"
	"github.com/Sent128/candidate-insurance-go.git/internal/infrastructure/persistence/memory"
)

// @title           PolicyHub API
// @version         1.0
// @description     Example CRUD API with validation and RFC7807 ProblemDetails.
// @host            localhost:8080
// @BasePath        /api/v1
// @schemes         http
func main() {
	clock := domain.RealClock{}
	customerRepo := memory.NewCustomerRepository()
	policyRepo := memory.NewPolicyRepository()

	customerSvc := application.NewCustomerService(customerRepo, clock)
	policySvc := application.NewPolicyService(policyRepo, customerRepo, clock)

	customerHandler := handler.NewCustomerHandler(customerSvc)
	policyHandler := handler.NewPolicyHandler(policySvc)

	r := router.New(customerHandler, policyHandler)
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
