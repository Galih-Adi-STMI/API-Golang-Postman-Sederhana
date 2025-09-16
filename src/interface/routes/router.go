package routes

import (
	"encoding/json"
	"net/http"

	"github.com/faidfadjri/gostart/src/app/bootstrap"
	"github.com/go-chi/chi/v5"
)

func InitRouter(deps *bootstrap.Dependencies) http.Handler {
	r := chi.NewRouter()

	// Endpoint GET /
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Latihan API dengan Golang dan Postman!!"))
	})

	// Endpoint POST /api/message
	r.Post("/api/message", func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Message string `json:"message"`
		}

		// Decode body JSON
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		// Response JSON
		response := map[string]string{
			"received": payload.Message,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})

	return r
}
