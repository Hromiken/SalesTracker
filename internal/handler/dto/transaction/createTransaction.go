package transaction

type CreateTransactionRequest struct {
	Type        string `json:"type"`
	Amount      string `json:"amount"` // string → decimal
	Date        string `json:"date"`   // ISO
	Category    string `json:"category"`
	Description string `json:"description"`
}

type CreateTransactionResponse struct {
	ID string `json:"id"`
}
