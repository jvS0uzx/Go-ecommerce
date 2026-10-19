package handler

import (
	"encoding/json" // Pacote para lidar com JSON
	"net/http"

	"github.com/go-chi/chi/v5"
)

func SetupRoutes(productHand *ProductHandler, userHand *UserHandler) *chi.Mux {
	r := chi.NewRouter()

	r.Use(cors)

	r.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		w.WriteHeader(http.StatusOK)

		response := map[string]string{
			"message": "pong! API respondendo.",
			"status": "success",
		}

		json.NewEncoder(w).Encode(response)

	})

	r.Get("/produtos", productHand.GetAllProducts)
	r.Get("/produtos/{id}", productHand.GetProduct)
	r.Post("/produtos", productHand.CreateProduct)
	r.Put("/produtos/{id}", productHand.UpdateProduct)
	r.Delete("/produtos/{id}", productHand.DeleteProduct)

	r.Post("/users", userHand.CreateUser)

	return r
}

// cors libera chamadas vindas do navegador, como o Postman web usando o Browser Agent
func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
