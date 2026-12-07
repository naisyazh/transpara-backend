package route

import (
	"github.com/gofiber/fiber/v2"
	"github.com/transpara/backend/app/model"
	"github.com/transpara/backend/app/service"
)

// ExpenseRoute menangani request HTTP untuk pengajuan dana dan voting.
// Tidak ada business logic di sini, semua diteruskan ke use case.
type ExpenseRoute struct {
	expenseService service.ExpenseService
}

func NewExpenseRoute(expenseService service.ExpenseService) *ExpenseRoute {
	return &ExpenseRoute{expenseService: expenseService}
}

// Create godoc
// @Summary Buat pengajuan dana
// @Description Membuat pengajuan dana baru. Dapat dilakukan oleh anggota dan bendahara.
// @Tags Expense Request & Voting
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body model.CreateExpenseRequest true "Data pengajuan dana"
// @Success 201 {object} map[string]interface{} "Pengajuan dana berhasil dibuat"
// @Failure 400 {object} map[string]interface{} "Request tidak valid atau pengajuan gagal"
// @Failure 401 {object} map[string]interface{} "Sesi tidak valid"
// @Router /expense-requests [post]
func (h *ExpenseRoute) Create(c *fiber.Ctx) error {
	userID, ok := getAuthUserID(c)
	if !ok {
		return respondFail(c, fiber.StatusUnauthorized, "Sesi tidak valid, silakan login kembali")
	}

	var req model.CreateExpenseRequest
	if err := c.BodyParser(&req); err != nil {
		return respondFail(c, fiber.StatusBadRequest, "Format request tidak valid, pastikan body berupa JSON")
	}

	result, err := h.expenseService.Create(userID, &req)
	if err != nil {
		return respondDomainError(c, err)
	}

	return respondOK(c, fiber.StatusCreated, "Pengajuan dana berhasil dibuat, menunggu voting anggota", result)
}

// List godoc
// @Summary Ambil daftar pengajuan dana
// @Description Mengambil daftar pengajuan dana dengan filter status opsional.
// @Tags Expense Request & Voting
// @Security BearerAuth
// @Produce json
// @Param status query string false "Filter status pengajuan" Enums(pending, approved, rejected)
// @Success 200 {object} map[string]interface{} "Daftar pengajuan dana berhasil diambil"
// @Failure 401 {object} map[string]interface{} "Sesi tidak valid"
// @Router /expense-requests [get]
func (h *ExpenseRoute) List(c *fiber.Ctx) error {
	result, err := h.expenseService.List(c.Query("status"))
	if err != nil {
		return respondDomainError(c, err)
	}

	return respondOK(c, fiber.StatusOK, "Daftar pengajuan dana berhasil diambil", result)
}

// GetByID godoc
// @Summary Ambil detail pengajuan dana
// @Description Mengambil detail pengajuan dana berdasarkan ID.
// @Tags Expense Request & Voting
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID pengajuan dana"
// @Success 200 {object} map[string]interface{} "Detail pengajuan dana berhasil diambil"
// @Failure 400 {object} map[string]interface{} "ID pengajuan tidak valid"
// @Failure 401 {object} map[string]interface{} "Sesi tidak valid"
// @Failure 404 {object} map[string]interface{} "Pengajuan tidak ditemukan"
// @Router /expense-requests/{id} [get]
func (h *ExpenseRoute) GetByID(c *fiber.Ctx) error {
	id, ok := parsePathID(c)
	if !ok {
		return respondFail(c, fiber.StatusBadRequest, "ID pengajuan tidak valid")
	}

	result, err := h.expenseService.GetByID(id)
	if err != nil {
		return respondDomainError(c, err)
	}

	return respondOK(c, fiber.StatusOK, "Detail pengajuan dana berhasil diambil", result)
}

// Vote godoc
// @Summary Berikan suara pada pengajuan dana
// @Description Memberikan suara setuju (yes) atau tidak setuju (no) terhadap pengajuan dana.
// @Tags Expense Request & Voting
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "ID pengajuan dana"
// @Param request body model.VoteRequest true "Pilihan voting: yes atau no"
// @Success 200 {object} map[string]interface{} "Suara berhasil dicatat"
// @Failure 400 {object} map[string]interface{} "ID atau request tidak valid, atau voting gagal"
// @Failure 401 {object} map[string]interface{} "Sesi tidak valid"
// @Router /expense-requests/{id}/vote [post]
func (h *ExpenseRoute) Vote(c *fiber.Ctx) error {
	userID, ok := getAuthUserID(c)
	if !ok {
		return respondFail(c, fiber.StatusUnauthorized, "Sesi tidak valid, silakan login kembali")
	}

	requestID, ok := parsePathID(c)
	if !ok {
		return respondFail(c, fiber.StatusBadRequest, "ID pengajuan tidak valid")
	}

	var req model.VoteRequest
	if err := c.BodyParser(&req); err != nil {
		return respondFail(c, fiber.StatusBadRequest, "Format request tidak valid, pastikan body berupa JSON")
	}

	result, err := h.expenseService.Vote(userID, requestID, &req)
	if err != nil {
		return respondDomainError(c, err)
	}

	message := "Suara Anda tercatat, voting masih berjalan"
	switch result.Status {
	case model.ExpenseStatusApproved:
		message = "Suara Anda tercatat, pengajuan disetujui"
	case model.ExpenseStatusRejected:
		message = "Suara Anda tercatat, pengajuan ditolak"
	}

	return respondOK(c, fiber.StatusOK, message, result)
}