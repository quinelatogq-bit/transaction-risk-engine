package handlers

import (
	"encoding/json"
	"net/http"
)

func DemoHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := map[string]interface{}{
		"service": "transaction-risk-engine",
		"endpoints": []map[string]string{
			{
				"method":      "GET",
				"path":        "/",
				"description": "API root message",
			},
			{
				"method":      "GET",
				"path":        "/health",
				"description": "health check",
			},
			{
				"method":      "GET",
				"path":        "/demo",
				"description": "API overview for presentation",
			},
			{
				"method":      "GET",
				"path":        "/rules",
				"description": "business rules used in transaction analysis",
			},
			{
				"method":      "GET",
				"path":        "/simulate",
				"description": "sample request payloads",
			},
			{
				"method":      "POST",
				"path":        "/analyze",
				"description": "analyze a transaction risk",
			},
		},
	}

	_ = json.NewEncoder(w).Encode(response)
}

func RulesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := map[string]interface{}{
		"rules": []map[string]string{
			{
				"condition": "duplicate transaction_id",
				"decision":  "rejected",
				"reason":    "duplicate transaction detected",
			},
			{
				"condition": "user_blocked = true",
				"decision":  "rejected",
				"reason":    "user is blocked",
			},
			{
				"condition": "amount > 10000",
				"decision":  "manual_review",
				"reason":    "high amount transaction",
			},
			{
				"condition": "risk_score > 80",
				"decision":  "manual_review",
				"reason":    "high risk score",
			},
			{
				"condition": "valid transaction within accepted thresholds",
				"decision":  "approved",
				"reason":    "transaction within acceptable risk parameters",
			},
		},
	}

	_ = json.NewEncoder(w).Encode(response)
}

func SimulateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := map[string]interface{}{
		"examples": []map[string]interface{}{
			{
				"name": "approved transaction",
				"payload": map[string]interface{}{
					"transaction_id": "tx-100",
					"user_id":        "user-001",
					"amount":         500.0,
					"currency":       "BRL",
					"risk_score":     20,
					"user_blocked":   false,
				},
			},
			{
				"name": "high amount manual review",
				"payload": map[string]interface{}{
					"transaction_id": "tx-101",
					"user_id":        "user-002",
					"amount":         15000.0,
					"currency":       "BRL",
					"risk_score":     40,
					"user_blocked":   false,
				},
			},
			{
				"name": "blocked user rejected",
				"payload": map[string]interface{}{
					"transaction_id": "tx-102",
					"user_id":        "user-003",
					"amount":         900.0,
					"currency":       "BRL",
					"risk_score":     10,
					"user_blocked":   true,
				},
			},
			{
				"name": "duplicate transaction rejected",
				"payload": map[string]interface{}{
					"transaction_id": "tx-dup-001",
					"user_id":        "user-004",
					"amount":         600.0,
					"currency":       "BRL",
					"risk_score":     15,
					"user_blocked":   false,
				},
			},
		},
	}

	_ = json.NewEncoder(w).Encode(response)
}
