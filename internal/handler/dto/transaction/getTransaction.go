package transaction

type GetTransactionRequest struct {
	ID string `json:"id"`
}

type GetTransactionsFilterRequest struct {
	From     *string `query:"from"`
	To       *string `query:"to"`
	Type     *string `query:"type"`
	Category *string `query:"category"`
	Limit    *int    `query:"limit"`
	Offset   *int    `query:"offset"`
}

type GetTransactionResponse struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	Amount      string `json:"amount"`
	Date        string `json:"date"`
	Category    string `json:"category"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
}
