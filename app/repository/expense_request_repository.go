
package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
	"github.com/transpara/backend/app/model"
)

type expenseRequestRepository struct {
	db *sql.DB
}

// NewExpenseRequestRepository membuat instance expenseRequestRepository baru.
func NewExpenseRequestRepository(db *sql.DB) model.ExpenseRequestRepository {
	return &expenseRequestRepository{db: db}
}

const expenseColumns = `id, budget_id, requested_by, title, amount, reason, status,
	yes_votes, no_votes, decided_at, created_at, updated_at`

func scanExpense(s rowScanner) (*model.ExpenseRequest, error) {
	e := &model.ExpenseRequest{}
	var decidedAt sql.NullTime

	err := s.Scan(
		&e.ID, &e.BudgetID, &e.RequestedBy, &e.Title, &e.Amount, &e.Reason, &e.Status,
		&e.YesVotes, &e.NoVotes, &decidedAt, &e.CreatedAt, &e.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if decidedAt.Valid {
		t := decidedAt.Time
		e.DecidedAt = &t
	}

	return e, nil
}

// Create menyimpan pengajuan baru dalam transaksi.
func (r *expenseRequestRepository) Create(req *model.ExpenseRequest) (*model.ExpenseRequest, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("gagal memulai transaksi: %w", err)
	}
	defer tx.Rollback()

	var lockedID uint64

	err = tx.QueryRow(
		`SELECT id FROM budgets WHERE id = $1 FOR UPDATE`,
		req.BudgetID,
	).Scan(&lockedID)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrBudgetNotFound
		}
		return nil, fmt.Errorf("gagal mengunci pos anggaran: %w", err)
	}

	remaining, err := remainingAmount(tx, req.BudgetID)
	if err != nil {
		return nil, err
	}

	if req.Amount > remaining {
		return nil, model.ErrAmountExceedsRemaining
	}

	query := `
		INSERT INTO expense_requests (
			budget_id, requested_by, title, amount, reason, status
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`

	err = tx.QueryRow(
		query,
		req.BudgetID,
		req.RequestedBy,
		req.Title,
		req.Amount,
		req.Reason,
		req.Status,
	).Scan(&req.ID)

	if err != nil {
		return nil, fmt.Errorf("gagal menyimpan pengajuan: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("gagal menyimpan transaksi: %w", err)
	}

	return r.FindByID(req.ID)
}

// FindByID mencari pengajuan berdasarkan ID.
func (r *expenseRequestRepository) FindByID(id uint64) (*model.ExpenseRequest, error) {
	query := `
		SELECT ` + expenseColumns + `
		FROM expense_requests
		WHERE id = $1
		LIMIT 1`

	e, err := scanExpense(r.db.QueryRow(query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrExpenseNotFound
		}
		return nil, fmt.Errorf("gagal mencari pengajuan: %w", err)
	}

	return e, nil
}

// FindAll mengembalikan daftar pengajuan.
func (r *expenseRequestRepository) FindAll(status string) ([]model.ExpenseRequest, error) {
	query := `SELECT ` + expenseColumns + ` FROM expense_requests`
	args := []any{}

	if status != "" {
		query += ` WHERE status = $1`
		args = append(args, status)
	}

	query += ` ORDER BY created_at DESC, id DESC`

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar pengajuan: %w", err)
	}
	defer rows.Close()

	list := make([]model.ExpenseRequest, 0)

	for rows.Next() {
		e, err := scanExpense(rows)
		if err != nil {
			return nil, fmt.Errorf("gagal membaca pengajuan: %w", err)
		}
		list = append(list, *e)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca daftar pengajuan: %w", err)
	}

	return list, nil
}

// HasVoted mengecek apakah user sudah memberi suara.
func (r *expenseRequestRepository) HasVoted(requestID, userID uint64) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1
			FROM expense_votes
			WHERE expense_request_id = $1 AND user_id = $2
		)`

	var voted bool

	if err := r.db.QueryRow(query, requestID, userID).Scan(&voted); err != nil {
		return false, fmt.Errorf("gagal mengecek status vote: %w", err)
	}

	return voted, nil
}

// CountVotingMembers menghitung total anggota yang sudah terverifikasi.
func (r *expenseRequestRepository) CountVotingMembers() (int, error) {
	var total int

	err := r.db.QueryRow(
		`SELECT COUNT(*) FROM users WHERE is_verified = TRUE`,
	).Scan(&total)

	if err != nil {
		return 0, fmt.Errorf("gagal menghitung jumlah anggota: %w", err)
	}

	return total, nil
}

// CastVote menyimpan suara dalam satu transaksi.
func (r *expenseRequestRepository) CastVote(
	requestID, userID uint64,
	vote string,
	decide model.DecideFunc,
) (*model.ExpenseRequest, error) {

	tx, err := r.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("gagal memulai transaksi: %w", err)
	}
	defer tx.Rollback()

	// 1. Kunci baris pengajuan.
	current, err := scanExpense(tx.QueryRow(
		`SELECT `+expenseColumns+`
		 FROM expense_requests
		 WHERE id = $1
		 FOR UPDATE`,
		requestID,
	))

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrExpenseNotFound
		}
		return nil, fmt.Errorf("gagal mengunci pengajuan: %w", err)
	}

	// 2. Hitung suara.
	yes, no := current.YesVotes, current.NoVotes

	if vote == model.VoteYes {
		yes++
	} else {
		no++
	}

	// 3. Tentukan status baru.
	newStatus, err := decide(current, yes, no)
	if err != nil {
		return nil, err
	}

	// 4. Simpan suara.
	_, err = tx.Exec(
		`INSERT INTO expense_votes (expense_request_id, user_id, vote)
		 VALUES ($1, $2, $3)`,
		requestID, userID, vote,
	)

	if err != nil {
		if isDuplicateVoteError(err) {
			return nil, model.ErrAlreadyVoted
		}
		return nil, fmt.Errorf("gagal menyimpan suara: %w", err)
	}

	// 5. Perbarui hasil voting.
	if newStatus == model.ExpenseStatusPending {
		_, err = tx.Exec(
			`UPDATE expense_requests
			 SET yes_votes = $1,
			     no_votes = $2,
			     updated_at = CURRENT_TIMESTAMP
			 WHERE id = $3`,
			yes, no, requestID,
		)
	} else {
		_, err = tx.Exec(
			`UPDATE expense_requests
			 SET yes_votes = $1,
			     no_votes = $2,
			     status = $3,
			     decided_at = CURRENT_TIMESTAMP,
			     updated_at = CURRENT_TIMESTAMP
			 WHERE id = $4`,
			yes, no, newStatus, requestID,
		)
	}

	if err != nil {
		return nil, fmt.Errorf("gagal memperbarui hasil voting: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("gagal menyimpan transaksi voting: %w", err)
	}

	return r.FindByID(requestID)
}

// isDuplicateVoteError memeriksa error UNIQUE violation PostgreSQL.
func isDuplicateVoteError(err error) bool {
	var pqErr *pq.Error

	if errors.As(err, &pqErr) {
		return pqErr.Code == "23505"
	}

	return false
}
