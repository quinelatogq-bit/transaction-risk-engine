package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/quinelatogq-bit/transaction-risk-engine/internal/models"
	"github.com/quinelatogq-bit/transaction-risk-engine/internal/services"
)

func AnalyzeTransactionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "method not allowed",
		})
		return
	}

	var req models.TransactionRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "invalid request body",
		})
		return
	}

	if strings.TrimSpace(req.TransactionID) == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "transaction_id is required",
		})
		return
	}

	if strings.TrimSpace(req.UserID) == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "user_id is required",
		})
		return
	}

	if req.Amount <= 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "amount must be greater than zero",
		})
		return
	}

	if strings.TrimSpace(req.Currency) == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "currency is required",
		})
		return
	}

	response := services.EvaluateTransaction(req)

	log.Printf("transaction_id=%s decision=%s reason=%s", response.TransactionID, response.Decision, response.Reason)

	statusCode := http.StatusOK

	if response.Reason == "duplicate transaction detected" {
		statusCode = http.StatusConflict
	} else if response.Reason == "user is blocked" {
		statusCode = http.StatusForbidden
	} else if response.Decision == "manual_review" {
		statusCode = http.StatusAccepted
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(response)
}
