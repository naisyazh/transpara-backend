package route

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/transpara/backend/app/model"
	"github.com/transpara/backend/app/service"
)

// TransactionRoute menangani request HTTP untuk transaksi keuangan.
// Tidak ada business logic di sini, semua diteruskan ke service.
type TransactionRoute struct {
	transactionService service.TransactionService
}

func NewTransactionRoute(transactionService service.TransactionService) *TransactionRoute {
	return &TransactionRoute{transactionService: transactionService}
}

// Create godoc
// @Summary Buat transaksi keuangan
// @Description Mencatat transaksi keuangan baru. Khusus pengguna dengan role bendahara.
// @Tags Transaction
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body model.CreateTransactionRequest true "Data transaksi keuangan"
// @Success 201 {object} map[string]interface{} "Transaksi berhasil dicatat"
// @Failure 400 {object} map[string]interface{} "Format request tidak valid atau transaksi gagal"
// @Failure 401 {object} map[string]interface{} "Sesi tidak valid"
// @Failure 403 {object} map[string]interface{} "Tidak memiliki hak akses"
// @Router /transactions [post]
func (h *TransactionRoute) Create(c *fiber.Ctx) error {
	userID, ok := getAuthUserID(c)
	if !ok {
		return respondFail(c, fiber.StatusUnauthorized, "Sesi tidak valid, silakan login kembali")
	}

	var req model.CreateTransactionRequest
	if err := c.BodyParser(&req); err != nil {
		return respondFail(c, fiber.StatusBadRequest, "Format request tidak valid, pastikan body berupa JSON")
	}

	result, err := h.transactionService.Create(userID, &req)
	if err != nil {
		return respondDomainError(c, err)
	}

	return respondOK(c, fiber.StatusCreated, "Transaksi berhasil dicatat", result)
}

// GetByID godoc
// @Summary Ambil detail transaksi
// @Description Mengambil detail transaksi keuangan berdasarkan ID.
// @Tags Transaction
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID transaksi"
// @Success 200 {object} map[string]interface{} "Detail transaksi berhasil diambil"
// @Failure 400 {object} map[string]interface{} "ID transaksi tidak valid"
// @Failure 401 {object} map[string]interface{} "Sesi tidak valid"
// @Failure 404 {object} map[string]interface{} "Transaksi tidak ditemukan"
// @Router /transactions/{id} [get]
func (h *TransactionRoute) GetByID(c *fiber.Ctx) error {
	id, ok := parsePathID(c)
	if !ok {
		return respondFail(c, fiber.StatusBadRequest, "ID transaksi tidak valid")
	}

	result, err := h.transactionService.GetByID(id)
	if err != nil {
		return respondDomainError(c, err)
	}

	return respondOK(c, fiber.StatusOK, "Detail transaksi berhasil diambil", result)
}

// List godoc
// @Summary Ambil daftar transaksi
// @Description Mengambil daftar transaksi keuangan dengan filter opsional berdasarkan tipe, kategori, dan rentang tanggal.
// @Tags Transaction
// @Security BearerAuth
// @Produce json
// @Param type query string false "Filter tipe transaksi" Enums(income, expense)
// @Param category_id query int false "Filter berdasarkan ID kategori"
// @Param from query string false "Tanggal awal (YYYY-MM-DD)"
// @Param to query string false "Tanggal akhir (YYYY-MM-DD)"
// @Success 200 {object} map[string]interface{} "Daftar transaksi berhasil diambil"
// @Failure 400 {object} map[string]interface{} "category_id tidak valid"
// @Failure 401 {object} map[string]interface{} "Sesi tidak valid"
// @Router /transactions [get]
func (h *TransactionRoute) List(c *fiber.Ctx) error {
	var categoryID uint64
	if raw := c.Query("category_id"); raw != "" {
		id, err := strconv.ParseUint(raw, 10, 64)
		if err != nil || id == 0 {
			return respondFail(c, fiber.StatusBadRequest, "category_id tidak valid")
		}
		categoryID = id
	}

	result, err := h.transactionService.List(
		c.Query("type"), categoryID, c.Query("from"), c.Query("to"),
	)
	if err != nil {
		return respondDomainError(c, err)
	}

	return respondOK(c, fiber.StatusOK, "Daftar transaksi berhasil diambil", result)
}

// Summary godoc
// @Summary Ambil ringkasan saldo
// @Description Mengambil ringkasan saldo dan transaksi keuangan.
// @Tags Transaction
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]interface{} "Ringkasan saldo berhasil diambil"
// @Failure 401 {object} map[string]interface{} "Sesi tidak valid"
// @Router /transactions/summary [get]
func (h *TransactionRoute) Summary(c *fiber.Ctx) error {
	result, err := h.transactionService.GetSummary()
	if err != nil {
		return respondDomainError(c, err)
	}

	return respondOK(c, fiber.StatusOK, "Ringkasan saldo berhasil diambil", result)
}