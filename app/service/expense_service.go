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

// ExpenseService adalah kontrak use case untuk pengajuan dana dan voting.
type ExpenseService interface {
	Create(userID uint64, req *model.CreateExpenseRequest) (*model.ExpenseRequest, error)
	GetByID(id uint64) (*model.ExpenseRequest, error)
	EnsureApproved(id uint64) (*model.ExpenseRequest, error)
	List(status string) ([]model.ExpenseRequest, error)
	Vote(userID, requestID uint64, req *model.VoteRequest) (*model.ExpenseRequest, error)
}

type expenseService struct {
	budgetRepo         model.BudgetRepository
	expenseRepo        model.ExpenseRequestRepository
	userRepo           model.UserRepository
	notificationClient *asynq.Client
	validate           *validator.Validate
}

// NewExpenseService membuat instance expenseService baru.
func NewExpenseService(
	budgetRepo model.BudgetRepository,
	expenseRepo model.ExpenseRequestRepository,
	userRepo model.UserRepository,
	notificationClient *asynq.Client,
) ExpenseService {
	return &expenseService{
		budgetRepo:         budgetRepo,
		expenseRepo:        expenseRepo,
		userRepo:           userRepo,
		notificationClient: notificationClient,
		validate:           validator.New(),
	}
}

// Create mengajukan penggunaan dana.
func (uc *expenseService) Create(userID uint64, req *model.CreateExpenseRequest) (*model.ExpenseRequest, error) {
	// 1. Validasi input
	if err := uc.validate.Struct(req); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			return nil, errors.New(buildValidationMessage(ve[0]))
		}
		return nil, errors.New("input tidak valid")
	}

	// 2. Pos anggaran harus ada
	budget, err := uc.budgetRepo.FindByID(req.BudgetID)
	if err != nil {
		return nil, err
	}

	// 3. Tanggal hari ini harus berada dalam periode anggaran
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)

	if today.Before(budget.StartDate) || today.After(budget.EndDate) {
		return nil, model.ErrOutsideBudgetPeriod
	}

	// 4. Periksa sisa dana
	amount := roundRupiah(req.Amount)

	remaining, err := uc.budgetRepo.GetRemainingAmount(budget.ID)
	if err != nil {
		return nil, err
	}

	if amount > remaining {
		return nil, fmt.Errorf("%w (sisa dana: Rp%.2f)", model.ErrAmountExceedsRemaining, remaining)
	}

	// 5. Simpan pengajuan dana
	expense, err := uc.expenseRepo.Create(&model.ExpenseRequest{
		BudgetID:    budget.ID,
		RequestedBy: userID,
		Title:       strings.TrimSpace(req.Title),
		Amount:      amount,
		Reason:      strings.TrimSpace(req.Reason),
		Status:      model.ExpenseStatusPending,
	})
	if err != nil {
		return nil, err
	}

	// 6. Masukkan notifikasi pengajuan baru ke antrean Redis
	uc.notifyExpenseCreated(expense)

	return expense, nil
}

// GetByID mengambil detail pengajuan dana.
func (uc *expenseService) GetByID(id uint64) (*model.ExpenseRequest, error) {
	return uc.expenseRepo.FindByID(id)
}

// EnsureApproved memastikan pengajuan sudah disetujui.
func (uc *expenseService) EnsureApproved(id uint64) (*model.ExpenseRequest, error) {
	req, err := uc.expenseRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.Status != model.ExpenseStatusApproved {
		return nil, model.ErrRequestNotApproved
	}

	return req, nil
}

// List mengambil daftar pengajuan berdasarkan status.
func (uc *expenseService) List(status string) ([]model.ExpenseRequest, error) {
	status = strings.ToLower(strings.TrimSpace(status))

	switch status {
	case "", model.ExpenseStatusPending, model.ExpenseStatusApproved, model.ExpenseStatusRejected:
	default:
		return nil, errors.New("status tidak valid, gunakan pending, approved, atau rejected")
	}

	return uc.expenseRepo.FindAll(status)
}

// Vote memproses suara anggota terhadap pengajuan dana.
func (uc *expenseService) Vote(userID, requestID uint64, req *model.VoteRequest) (*model.ExpenseRequest, error) {
	// 1. Validasi input
	if err := uc.validate.Struct(req); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			return nil, errors.New(buildValidationMessage(ve[0]))
		}
		return nil, errors.New("input tidak valid")
	}

	// 2. Periksa pengajuan
	current, err := uc.expenseRepo.FindByID(requestID)
	if err != nil {
		return nil, err
	}

	if current.Status != model.ExpenseStatusPending {
		return nil, model.ErrRequestNotPending
	}

	// 3. Periksa apakah anggota sudah melakukan voting
	voted, err := uc.expenseRepo.HasVoted(requestID, userID)
	if err != nil {
		return nil, err
	}

	if voted {
		return nil, model.ErrAlreadyVoted
	}

	// 4. Hitung jumlah anggota yang berhak melakukan voting
	totalMembers, err := uc.expenseRepo.CountVotingMembers()
	if err != nil {
		return nil, err
	}

	if totalMembers <= 0 {
		return nil, errors.New("belum ada anggota terverifikasi untuk voting")
	}

	// 5. Tentukan hasil voting
	decide := func(cur *model.ExpenseRequest, yesAfter, noAfter int) (string, error) {
		if cur.Status != model.ExpenseStatusPending {
			return "", model.ErrRequestNotPending
		}

		return decideVoteStatus(yesAfter, noAfter, totalMembers), nil
	}

	result, err := uc.expenseRepo.CastVote(requestID, userID, req.Vote, decide)
	if err != nil {
		return nil, err
	}

	// 6. Kirim notifikasi hanya ketika voting sudah menghasilkan keputusan
	if current.Status == model.ExpenseStatusPending &&
		(result.Status == model.ExpenseStatusApproved ||
			result.Status == model.ExpenseStatusRejected) {
		uc.notifyVotingResult(result)
	}

	return result, nil
}

// notifyExpenseCreated mengirim notifikasi pengajuan dana baru.
func (uc *expenseService) notifyExpenseCreated(expense *model.ExpenseRequest) {
	if expense == nil {
		return
	}

	subject := fmt.Sprintf("Pengajuan Dana Baru #%d", expense.ID)

	body := renderExpenseEmail(
		"Pengajuan Dana Baru",
		expense,
		"Pengajuan dana baru telah dibuat dan menunggu proses voting.",
	)

	uc.enqueueNotificationToMembers(subject, body)
}

// notifyVotingResult mengirim hasil akhir voting.
func (uc *expenseService) notifyVotingResult(expense *model.ExpenseRequest) {
	if expense == nil {
		return
	}

	var message string

	if expense.Status == model.ExpenseStatusApproved {
		message = "Pengajuan dana telah DISETUJUI berdasarkan hasil voting anggota."
	} else if expense.Status == model.ExpenseStatusRejected {
		message = "Pengajuan dana telah DITOLAK berdasarkan hasil voting anggota."
	} else {
		return
	}

	subject := fmt.Sprintf("Hasil Voting Pengajuan Dana #%d", expense.ID)

	body := renderExpenseEmail(
		"Hasil Voting Pengajuan Dana",
		expense,
		message,
	)

	uc.enqueueNotificationToMembers(subject, body)
}

// enqueueNotificationToMembers memasukkan email semua anggota terverifikasi
// ke antrean Redis.
func (uc *expenseService) enqueueNotificationToMembers(subject, body string) {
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

	log.Printf("[NOTIFICATION] Notifikasi berhasil dimasukkan ke antrean")
}

// renderExpenseEmail membuat isi email HTML.
// html/template otomatis melakukan escaping terhadap data dinamis.
func renderExpenseEmail(title string, expense *model.ExpenseRequest, message string) string {
	const emailTemplate = `
	<html>
	<body style="font-family: Arial, sans-serif; color: #333;">
		<h2>{{.Heading}}</h2>
		<p>{{.Message}}</p>
		<hr>
		<p><strong>ID Pengajuan:</strong> #{{.ID}}</p>
		<p><strong>Judul:</strong> {{.Title}}</p>
		<p><strong>Nominal:</strong> Rp{{printf "%.0f" .Amount}}</p>
		<p><strong>Alasan:</strong> {{.Reason}}</p>
		<p><strong>Status:</strong> {{.Status}}</p>
		<hr>
		<p>Informasi ini dikirim secara otomatis oleh sistem Transpara.</p>
	</body>
	</html>
	`

	data := struct {
		Heading string
		Message string
		ID      uint64
		Title   string
		Amount  float64
		Reason  string
		Status  string
	}{
		Heading: title,
		Message: message,
		ID:      expense.ID,
		Title:   expense.Title,
		Amount:  expense.Amount,
		Reason:  expense.Reason,
		Status:  expense.Status,
	}

	tmpl, err := template.New("expense-email").Parse(emailTemplate)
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

// decideVoteStatus menentukan status pengajuan dari hitungan suara.
func decideVoteStatus(yes, no, total int) string {
	switch {
	case yes*2 > total:
		return model.ExpenseStatusApproved
	case no*2 >= total:
		return model.ExpenseStatusRejected
	default:
		return model.ExpenseStatusPending
	}
}
