package models

type TransactionRequest struct {
	TransactionID string  `json:"transaction_id"`
	UserID        string  `json:"user_id"`
	Amount        float64 `json:"amount"`
	Currency      string  `json:"currency"`
	RiskScore     int     `json:"risk_score"`
	UserBlocked   bool    `json:"user_blocked"`
}

type TransactionResponse struct {
	TransactionID string `json:"transaction_id"`
	Decision      string `json:"decision"`
	Reason        string `json:"reason"`
	AnalyzedAt    string `json:"analyzed_at"`
}
