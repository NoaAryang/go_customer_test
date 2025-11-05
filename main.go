package main

import (
	"log"
	"net/http"

	db "go_customer_test/config"
	"go_customer_test/internal/customer/handler"
	"go_customer_test/internal/customer/repo"
	"go_customer_test/internal/customer/usecase"
	"go_customer_test/router"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println(".env file not found, reading OS environment variables")
	}

	database := db.InitDB()

	customerRepo := repo.NewCustomerRepo(database)
	familyRepo := repo.NewCustomerFamilyRepo(database)
	customerUsecase := usecase.NewCustomerUsecase(customerRepo, familyRepo)
	customerHandler := handler.NewCustomerHandler(customerUsecase)

	familyUsecase := usecase.NewCustomerFamilyUsecase(familyRepo)
	familyHandler := handler.NewCustomerFamilyHandler(familyUsecase)

	nationalityRepo := repo.NewNationalityRepo(database)
	nationalityUsecase := usecase.NewNationalityUsecase(nationalityRepo)
	nationalityHandler := handler.NewNationalityHandler(nationalityUsecase)

	r := router.SetupRouter(customerHandler, familyHandler, nationalityHandler)

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
