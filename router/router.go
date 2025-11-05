package router

import (
	"net/http"

	"go_customer_test/internal/customer/handler"

	"github.com/gorilla/mux"
)

func SetupRouter(customerHandler *handler.CustomerHandler, familyHandler *handler.CustomerFamilyHandler,
	nationalityHandler *handler.NationalityHandler) *mux.Router {

	r := mux.NewRouter()

	// Customer endpoints
	r.HandleFunc("/customers", customerHandler.GetAll).Methods("GET")
	r.HandleFunc("/customers/{id:[0-9]+}", customerHandler.GetByID).Methods("GET")
	r.HandleFunc("/customers", customerHandler.Create).Methods("POST")
	r.HandleFunc("/customers/{id:[0-9]+}", customerHandler.Update).Methods("PUT")
	r.HandleFunc("/customers/{id:[0-9]+}", customerHandler.Delete).Methods("DELETE")

	r.HandleFunc("/customers/{customer_id:[0-9]+}/family", familyHandler.GetAllByCustomerID).Methods("GET")
	r.HandleFunc("/customers-family/{id:[0-9]+}", familyHandler.GetByID).Methods("GET")
	r.HandleFunc("/customers-family", familyHandler.Create).Methods("POST")
	r.HandleFunc("/customers-family/{id:[0-9]+}", familyHandler.Update).Methods("PUT")
	r.HandleFunc("/customers-family/{id:[0-9]+}", familyHandler.Delete).Methods("DELETE")

	r.HandleFunc("/nationality", nationalityHandler.GetAll).Methods("GET")
	r.HandleFunc("/nationality/{id:[0-9]+}", nationalityHandler.GetByID).Methods("GET")
	r.HandleFunc("/nationality", nationalityHandler.Create).Methods("POST")
	r.HandleFunc("/nationality/{id:[0-9]+}", nationalityHandler.Update).Methods("PUT")
	r.HandleFunc("/nationality/{id:[0-9]+}", nationalityHandler.Delete).Methods("DELETE")

	// Health check endpoint
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")

	return r
}
