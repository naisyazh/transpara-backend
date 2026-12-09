package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
	"github.com/transpara/backend/app/model"
)

type transactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) model.TransactionRepository {
	return &transactionRepository{db: db}
}

const transactionSelect = `
	SELECT t.id, t.category_id, c.name, t.created_by, t.expense_request_id,
	       t.type, t.amount, t.description, t.transaction_date,
	       t.created_at, t.updated_at
	FROM transactions t
	JOIN categories c ON c.id = t.category_id`

const dateLayout = "2006-01-02"

func scanTransaction(s rowScanner) (*model.Transaction, error) {
	t := &model.Transaction{}
	var expenseRequestID sql.NullInt64

	err := s.Scan(
		&t.ID, &t.CategoryID, &t.CategoryName, &t.CreatedBy, &expenseRequestID,
		&t.Type, &t.Amount, &t.Description, &t.TransactionDate,
		&t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if expenseRequestID.Valid {
		id := uint64(expenseRequestID.Int64)
		t.ExpenseRequestID = &id
	}

	return t, nil
}

// Create menyimpan transaksi baru.
func (r *transactionRepository) Create(t *model.Transaction) (*model.Transaction, error) {
	query := `
		INSERT INTO transactions
			(category_id, created_by, expense_request_id, type, amount, description, transaction_date)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id`

	var newID uint64

	err := r.db.QueryRow(
		query,
		t.CategoryID,
		t.CreatedBy,
		t.ExpenseRequestID,
		t.Type,
		t.Amount,
		t.Description,
		t.TransactionDate.Format(dateLayout),
	).Scan(&newID)

	if err != nil {
		if isDuplicateKeyError(err) {
			return nil, model.ErrAlreadyDisbursed
		}
		return nil, fmt.Errorf("gagal menyimpan transaksi: %w", err)
	}

	return r.FindByID(newID)
}

// FindByID mencari transaksi berdasarkan ID.
func (r *transactionRepository) FindByID(id uint64) (*model.Transaction, error) {
	query := transactionSelect + ` WHERE t.id = $1 LIMIT 1`

	t, err := scanTransaction(r.db.QueryRow(query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrTransactionNotFound
		}
		return nil, fmt.Errorf("gagal mencari transaksi: %w", err)
	}

	return t, nil
}

// FindAll mengembalikan daftar transaksi berdasarkan filter.
func (r *transactionRepository) FindAll(filter model.TransactionFilter) ([]model.Transaction, error) {
	query := transactionSelect
	conditions := []string{}
	args := []any{}

	if filter.Type != "" {
		args = append(args, filter.Type)
		conditions = append(conditions, fmt.Sprintf("t.type = $%d", len(args)))
	}

	if filter.CategoryID != 0 {
		args = append(args, filter.CategoryID)
		conditions = append(conditions, fmt.Sprintf("t.category_id = $%d", len(args)))
	}

	if filter.From != nil {
		args = append(args, filter.From.Format(dateLayout))
		conditions = append(conditions, fmt.Sprintf("t.transaction_date >= $%d", len(args)))
	}

	if filter.To != nil {
		args = append(args, filter.To.Format(dateLayout))
		conditions = append(conditions, fmt.Sprintf("t.transaction_date <= $%d", len(args)))
	}

	for i, cond := range conditions {
		if i == 0 {
			query += ` WHERE ` + cond
		} else {
			query += ` AND ` + cond
		}
	}

	query += ` ORDER BY t.transaction_date DESC, t.id DESC`

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar transaksi: %w", err)
	}
	defer rows.Close()

	list := make([]model.Transaction, 0)

	for rows.Next() {
		t, err := scanTransaction(rows)
		if err != nil {
			return nil, fmt.Errorf("gagal membaca transaksi: %w", err)
		}
		list = append(list, *t)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca daftar transaksi: %w", err)
	}

	return list, nil
}

// GetSummary menghitung total pemasukan, pengeluaran, dan saldo.
func (r *transactionRepository) GetSummary() (*model.BalanceSummary, error) {
	query := `
		SELECT
			COALESCE(SUM(CASE WHEN type = 'income' THEN amount END), 0),
			COALESCE(SUM(CASE WHEN type = 'expense' THEN amount END), 0),
			COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE -amount END), 0)
		FROM transactions`

	s := &model.BalanceSummary{}

	err := r.db.QueryRow(query).Scan(
		&s.TotalIncome,
		&s.TotalExpense,
		&s.Balance,
	)
	if err != nil {
		return nil, fmt.Errorf("gagal menghitung saldo: %w", err)
	}

	return s, nil
}

// isDuplicateKeyError memeriksa error UNIQUE constraint PostgreSQL.
func isDuplicateKeyError(err error) bool {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return pqErr.Code == "23505"
	}
	return false
}
