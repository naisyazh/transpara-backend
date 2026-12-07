package service

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"log"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/hibiken/asynq"

	"github.com/transpara/backend/app/model"
	"github.com/transpara/backend/helper/notification"
)

const dateLayout = "2006-01-02"

// TransactionService adalah kontrak use case untuk transaksi keuangan.
type TransactionService interface {
	Create(userID uint64, req *model.CreateTransactionRequest) (*model.Transaction, error)
	GetByID(id uint64) (*model.Transaction, error)
	List(txType string, categoryID uint64, from, to string) ([]model.Transaction, error)
	GetSummary() (*model.BalanceSummary, error)
}

type transactionService struct {
	transactionRepo    model.TransactionRepository
	categoryRepo       model.CategoryRepository
	expenseService     ExpenseService
	userRepo           model.UserRepository
	notificationClient *asynq.Client
	validate           *validator.Validate
}

// NewTransactionService membuat instance transactionService baru.
func NewTransactionService(
	transactionRepo model.TransactionRepository,
	categoryRepo model.CategoryRepository,
	expenseService ExpenseService,
	userRepo model.UserRepository,
	notificationClient *asynq.Client,
) TransactionService {
	return &transactionService{
		transactionRepo:    transactionRepo,
		categoryRepo:       categoryRepo,
		expenseService:     expenseService,
		userRepo:           userRepo,
		notificationClient: notificationClient,
		validate:           validator.New(),
	}
}

// Create mencatat pemasukan atau pengeluaran.
func (uc *transactionService) Create(userID uint64, req *model.CreateTransactionRequest) (*model.Transaction, error) {
	// 1. Validasi input
	if err := uc.validate.Struct(req); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			return nil, errors.New(buildValidationMessage(ve[0]))
		}
		return nil, errors.New("input tidak valid")
	}

	// 2. Tanggal transaksi
	date, err := time.ParseInLocation(
		dateLayout,
		strings.TrimSpace(req.TransactionDate),
		time.Local,
	)
	if err != nil {
		return nil, model.ErrInvalidDate
	}

	// 3. Kategori harus ada dan tipenya sama dengan tipe transaksi
	category, err := uc.categoryRepo.FindByID(req.CategoryID)
	if err != nil {
		return nil, err
	}

	if category.Type != req.Type {
		return nil, model.ErrCategoryTypeMismatch
	}

	// 4. Aturan per tipe transaksi
	var amount float64
	var expenseRequestID *uint64

	switch req.Type {
	case model.TransactionTypeIncome:
		if req.ExpenseRequestID != nil {
			return nil, model.ErrIncomeHasExpenseRequest
		}

		if req.Amount <= 0 {
			return nil, model.ErrAmountRequired
		}

		amount = roundRupiah(req.Amount)

	case model.TransactionTypeExpense:
		if req.ExpenseRequestID == nil || *req.ExpenseRequestID == 0 {
			return nil, model.ErrExpenseRequestRequired
		}

		// Hanya pengajuan berstatus approved yang boleh dicairkan.
		approved, err := uc.expenseService.EnsureApproved(*req.ExpenseRequestID)
		if err != nil {
			return nil, err
		}

		amount = approved.Amount
		id := approved.ID
		expenseRequestID = &id
	}

	// 5. Simpan transaksi ke database.
	// Pencairan ganda tetap ditolak oleh UNIQUE KEY database.
	transaction, err := uc.transactionRepo.Create(&model.Transaction{
		CategoryID:       category.ID,
		CreatedBy:        userID,
		ExpenseRequestID: expenseRequestID,
		Type:             req.Type,
		Amount:           amount,
		Description:      strings.TrimSpace(req.Description),
		TransactionDate:  date,
	})
	if err != nil {
		return nil, err
	}

	// 6. Masukkan notifikasi transaksi ke antrean Redis.
	uc.notifyTransactionCreated(transaction)

	return transaction, nil
}

// notifyTransactionCreated mengirim notifikasi transaksi baru.
func (uc *transactionService) notifyTransactionCreated(transaction *model.Transaction) {
	if transaction == nil {
		return
	}

	if uc.notificationClient == nil {
		log.Println("[NOTIFICATION] Asynq client belum tersedia")
		return
	}

	if uc.userRepo == nil {
		log.Println("[NOTIFICATION] User repository belum tersedia")
		return
	}

	users, err := uc.userRepo.FindVerifiedUsers()
	if err != nil {
		log.Printf("[NOTIFICATION] Gagal mengambil daftar anggota: %v", err)
		return
	}

	subject := fmt.Sprintf("Transaksi Keuangan Baru #%d", transaction.ID)
	body := renderTransactionEmail(transaction)

	if body == "" {
		return
	}

	for _, user := range users {
		if strings.TrimSpace(user.Email) == "" {
			continue
		}

		_, err := notification.EnqueueEmail(
			uc.notificationClient,
			user.Email,
			subject,
			body,
		)

		if err != nil {
			log.Printf(
				"[NOTIFICATION] Gagal memasukkan email untuk %s: %v",
				user.Email,
				err,
			)
			continue
		}
	}

	log.Printf(
		"[NOTIFICATION] Notifikasi transaksi #%d berhasil dimasukkan ke antrean",
		transaction.ID,
	)
}

// renderTransactionEmail membuat isi email HTML.
func renderTransactionEmail(transaction *model.Transaction) string {
	const emailTemplate = `
	<html>
	<body style="font-family: Arial, sans-serif; color: #333;">
		<h2>Transaksi Keuangan Baru</h2>
		<p>Transaksi keuangan baru telah dicatat dalam sistem Transpara.</p>
		<hr>
		<p><strong>ID Transaksi:</strong> #{{.ID}}</p>
		<p><strong>Tipe:</strong> {{.Type}}</p>
		<p><strong>Kategori:</strong> {{.Category}}</p>
		<p><strong>Nominal:</strong> Rp{{printf "%.0f" .Amount}}</p>
		<p><strong>Deskripsi:</strong> {{.Description}}</p>
		<p><strong>Tanggal:</strong> {{.Date}}</p>
		<hr>
		<p>Informasi ini dikirim secara otomatis oleh sistem Transpara.</p>
	</body>
	</html>
	`

	data := struct {
		ID          uint64
		Type        string
		Category    string
		Amount      float64
		Description string
		Date        string
	}{
		ID:          transaction.ID,
		Type:        transaction.Type,
		Category:    transaction.CategoryName,
		Amount:      transaction.Amount,
		Description: transaction.Description,
		Date:        transaction.TransactionDate.Format(dateLayout),
	}

	tmpl, err := template.New("transaction-email").Parse(emailTemplate)
	if err != nil {
		log.Printf("[NOTIFICATION] Gagal membuat template email: %v", err)
		return ""
	}

	var buffer bytes.Buffer

	if err := tmpl.Execute(&buffer, data); err != nil {
		log.Printf("[NOTIFICATION] Gagal merender template email: %v", err)
		return ""
	}

	return buffer.String()
}

// GetByID mengambil detail satu transaksi.
func (uc *transactionService) GetByID(id uint64) (*model.Transaction, error) {
	return uc.transactionRepo.FindByID(id)
}

// List mengambil daftar transaksi dengan filter opsional.
func (uc *transactionService) List(txType string, categoryID uint64, from, to string) ([]model.Transaction, error) {
	filter := model.TransactionFilter{CategoryID: categoryID}

	txType = strings.ToLower(strings.TrimSpace(txType))

	switch txType {
	case "", model.TransactionTypeIncome, model.TransactionTypeExpense:
		filter.Type = txType
	default:
		return nil, errors.New("tipe tidak valid, gunakan income atau expense")
	}

	if from = strings.TrimSpace(from); from != "" {
		t, err := time.ParseInLocation(dateLayout, from, time.Local)
		if err != nil {
			return nil, model.ErrInvalidDate
		}
		filter.From = &t
	}

	if to = strings.TrimSpace(to); to != "" {
		t, err := time.ParseInLocation(dateLayout, to, time.Local)
		if err != nil {
			return nil, model.ErrInvalidDate
		}
		filter.To = &t
	}

	if filter.From != nil && filter.To != nil && filter.From.After(*filter.To) {
		return nil, errors.New("tanggal awal tidak boleh setelah tanggal akhir")
	}

	return uc.transactionRepo.FindAll(filter)
}

// GetSummary mengembalikan total pemasukan, pengeluaran, dan saldo kas.
func (uc *transactionService) GetSummary() (*model.BalanceSummary, error) {
	return uc.transactionRepo.GetSummary()
}
