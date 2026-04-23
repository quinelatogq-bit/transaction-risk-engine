package services

import (
	"time"

	"github.com/quinelatogq-bit/transaction-risk-engine/internal/models"
)

var duplicateTransactions = map[string]bool{
	"tx-dup-001": true,
	"tx-dup-002": true,
}

func EvaluateTransaction(req models.TransactionRequest) models.TransactionResponse {
	response := models.TransactionResponse{
		TransactionID: req.TransactionID,
		Decision:      "approved",
		Reason:        "transaction within acceptable risk parameters",
		AnalyzedAt:    time.Now().Format(time.RFC3339),
	}

	if duplicateTransactions[req.TransactionID] {
		response.Decision = "rejected"
		response.Reason = "duplicate transaction detected"
	} else if req.UserBlocked {
		response.Decision = "rejected"
		response.Reason = "user is blocked"
	} else if req.Amount > 10000 {
		response.Decision = "manual_review"
		response.Reason = "high amount transaction"
	} else if req.RiskScore > 80 {
		response.Decision = "manual_review"
		response.Reason = "high risk score"
	}

	return response
}
