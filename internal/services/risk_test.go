package services

import (
	"testing"

	"github.com/quinelatogq-bit/transaction-risk-engine/internal/models"
)

func TestEvaluateTransactionApproved(t *testing.T) {
	req := models.TransactionRequest{
		TransactionID: "tx-500",
		UserID:        "user-001",
		Amount:        500,
		Currency:      "BRL",
		RiskScore:     20,
		UserBlocked:   false,
	}

	response := EvaluateTransaction(req)

	if response.Decision != "approved" {
		t.Errorf("expected approved, got %s", response.Decision)
	}
}

func TestEvaluateTransactionBlockedUser(t *testing.T) {
	req := models.TransactionRequest{
		TransactionID: "tx-501",
		UserID:        "user-002",
		Amount:        500,
		Currency:      "BRL",
		RiskScore:     20,
		UserBlocked:   true,
	}

	response := EvaluateTransaction(req)

	if response.Decision != "rejected" {
		t.Errorf("expected rejected, got %s", response.Decision)
	}

	if response.Reason != "user is blocked" {
		t.Errorf("expected user is blocked, got %s", response.Reason)
	}
}

func TestEvaluateTransactionHighAmount(t *testing.T) {
	req := models.TransactionRequest{
		TransactionID: "tx-502",
		UserID:        "user-003",
		Amount:        15000,
		Currency:      "BRL",
		RiskScore:     20,
		UserBlocked:   false,
	}

	response := EvaluateTransaction(req)

	if response.Decision != "manual_review" {
		t.Errorf("expected manual_review, got %s", response.Decision)
	}

	if response.Reason != "high amount transaction" {
		t.Errorf("expected high amount transaction, got %s", response.Reason)
	}
}

func TestEvaluateTransactionDuplicate(t *testing.T) {
	req := models.TransactionRequest{
		TransactionID: "tx-dup-001",
		UserID:        "user-004",
		Amount:        500,
		Currency:      "BRL",
		RiskScore:     20,
		UserBlocked:   false,
	}

	response := EvaluateTransaction(req)

	if response.Decision != "rejected" {
		t.Errorf("expected rejected, got %s", response.Decision)
	}

	if response.Reason != "duplicate transaction detected" {
		t.Errorf("expected duplicate transaction detected, got %s", response.Reason)
	}
}
