package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"salesTracker/internal/storage/entity"
)

type TransactionRepo struct {
	db *sql.DB
}

func NewTransactionRepo(db *sql.DB) *TransactionRepo {
	return &TransactionRepo{db: db}
}

// CreateTransaction - создать транзакцию.
func (t *TransactionRepo) CreateTransaction(
	ctx context.Context,
	transaction *entity.Transaction,
) (*entity.Transaction, error) {
	query := `
INSERT INTO wb.transactions ( type, amount, category, description, date) VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at`
	err := t.db.QueryRowContext(ctx, query,
		transaction.Type,
		transaction.Amount,
		transaction.Category,
		transaction.Description,
		transaction.Date,
	).
		Scan(&transaction.ID, &transaction.CreatedAt)
	if err != nil {
		return nil, err
	}

	return transaction, nil
}

// GetTransactionByID - получить событие по id.
func (t *TransactionRepo) GetTransactionByID(
	ctx context.Context,
	transaction *entity.Transaction,
) (*entity.Transaction, error) {
	query := `SELECT id, type, amount, date, category, description, created_at, updated_at  FROM wb.transactions WHERE id = $1`
	row := t.db.QueryRowContext(ctx, query, transaction.ID)

	var result entity.Transaction
	err := row.Scan(
		&result.ID,
		&result.Type,
		&result.Amount,
		&result.Date,
		&result.Category,
		&result.Description,
		&result.CreatedAt,
		&result.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrTransactionNotFound
		}
		return nil, err
	}
	return &result, nil
}

// GetTransactionsByFilter - получить все события.
func (t *TransactionRepo) GetTransactionsByFilter(
	ctx context.Context,
	filter *entity.TransactionFilter,
) ([]*entity.Transaction, error) {
	query := `
SELECT id, type, amount, date, category, description, created_at, updated_at
FROM wb.transactions
WHERE 1=1
`
	var args []any
	argPos := 1

	if filter.Type != nil {
		query += fmt.Sprintf(" AND type = $%d", argPos)
		args = append(args, *filter.Type)
		argPos++
	}

	if filter.Category != nil {
		query += fmt.Sprintf(" AND category = $%d", argPos)
		args = append(args, *filter.Category)
		argPos++
	}

	if filter.From != nil {
		query += fmt.Sprintf(" AND date >= $%d", argPos)
		args = append(args, *filter.From)
		argPos++
	}

	if filter.To != nil {
		query += fmt.Sprintf(" AND date <= $%d", argPos)
		args = append(args, *filter.To)
		argPos++
	}

	query += fmt.Sprintf(" ORDER BY date DESC LIMIT $%d OFFSET $%d", argPos, argPos+1)
	args = append(args, filter.Limit, filter.Offset)

	rows, err := t.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*entity.Transaction
	for rows.Next() {
		var tx entity.Transaction
		err = rows.Scan(
			&tx.ID,
			&tx.Type,
			&tx.Amount,
			&tx.Date,
			&tx.Category,
			&tx.Description,
			&tx.CreatedAt,
			&tx.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		result = append(result, &tx)
	}

	return result, nil
}

// UpdateTransaction - обновить транзакцию.
func (t *TransactionRepo) UpdateTransaction(
	ctx context.Context,
	transaction *entity.Transaction,
) (*entity.Transaction, error) {
	query := `UPDATE wb.transactions
SET
    type = $1,
    amount = $2,
    category = $3,
    description = $4,
    date = $5,
    updated_at = NOW()
WHERE id = $6

`

	result, err := t.db.ExecContext(ctx, query, transaction.Type, transaction.Amount, transaction.Category, transaction.Description, transaction.Date, transaction.ID)
	if err != nil {
		return nil, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rowsAffected == 0 {
		return nil, entity.ErrNoArrowsAffected
	}

	return transaction, nil
}

// DeleteTransaction - удалить транзакцию.
func (t *TransactionRepo) DeleteTransaction(
	ctx context.Context,
	transaction *entity.Transaction) (*entity.Transaction, error) {
	query := `DELETE FROM wb.transactions WHERE id = $1`

	result, err := t.db.ExecContext(ctx, query, transaction.ID)
	if err != nil {
		return nil, err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rowsAffected == 0 {
		return nil, entity.ErrNoArrowsAffected
	}

	return transaction, nil
}
