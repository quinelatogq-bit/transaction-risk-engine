package server

import (
	"encoding/json"
	"net/http"

	"github.com/quinelatogq-bit/transaction-risk-engine/internal/handlers"
)

func NewRouter() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		response := map[string]interface{}{
			"project":     "Transaction Risk Engine",
			"status":      "running",
			"description": "Backend API in Go for transaction risk analysis with validation, business rules, duplicate detection and demo endpoints",
			"endpoints": []string{
				"/health",
				"/demo",
				"/rules",
				"/simulate",
				"/analyze",
			},
		}

		_ = json.NewEncoder(w).Encode(response)
	})

	mux.HandleFunc("/health", handlers.HealthHandler)
	mux.HandleFunc("/demo", handlers.DemoHandler)
	mux.HandleFunc("/rules", handlers.RulesHandler)
	mux.HandleFunc("/simulate", handlers.SimulateHandler)
	mux.HandleFunc("/analyze", handlers.AnalyzeTransactionHandler)

	return mux
}
