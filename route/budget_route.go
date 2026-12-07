package route

import (
	"github.com/gofiber/fiber/v2"
	"github.com/transpara/backend/app/model"
	"github.com/transpara/backend/app/service"
)

// BudgetRoute menangani request HTTP untuk pos anggaran.
// Tidak ada business logic di sini, semua diteruskan ke use case.
type BudgetRoute struct {
	budgetService service.BudgetService
}

func NewBudgetRoute(budgetService service.BudgetService) *BudgetRoute {
	return &BudgetRoute{budgetService: budgetService}
}

// Create godoc
// @Summary Buat pos anggaran
// @Description Membuat pos anggaran baru. Khusus pengguna dengan role bendahara.
// @Tags Budget
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body model.BudgetRequest true "Data pos anggaran"
// @Success 201 {object} map[string]interface{} "Pos anggaran berhasil dibuat"
// @Failure 400 {object} map[string]interface{} "Request tidak valid"
// @Failure 401 {object} map[string]interface{} "Sesi tidak valid"
// @Failure 403 {object} map[string]interface{} "Tidak memiliki hak akses"
// @Router /budgets [post]
func (h *BudgetRoute) Create(c *fiber.Ctx) error {
	userID, ok := getAuthUserID(c)
	if !ok {
		return respondFail(c, fiber.StatusUnauthorized, "Sesi tidak valid, silakan login kembali")
	}

	var req model.BudgetRequest
	if err := c.BodyParser(&req); err != nil {
		return respondFail(c, fiber.StatusBadRequest, "Format request tidak valid, pastikan body berupa JSON")
	}

	result, err := h.budgetService.Create(userID, &req)
	if err != nil {
		return respondDomainError(c, err)
	}

	return respondOK(c, fiber.StatusCreated, "Pos anggaran berhasil dibuat", result)
}

// Update godoc
// @Summary Perbarui pos anggaran
// @Description Memperbarui data pos anggaran berdasarkan ID. Khusus bendahara.
// @Tags Budget
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "ID pos anggaran"
// @Param request body model.BudgetRequest true "Data pos anggaran yang diperbarui"
// @Success 200 {object} map[string]interface{} "Pos anggaran berhasil diperbarui"
// @Failure 400 {object} map[string]interface{} "ID atau request tidak valid"
// @Failure 401 {object} map[string]interface{} "Sesi tidak valid"
// @Failure 403 {object} map[string]interface{} "Tidak memiliki hak akses"
// @Router /budgets/{id} [put]
func (h *BudgetRoute) Update(c *fiber.Ctx) error {
	id, ok := parsePathID(c)
	if !ok {
		return respondFail(c, fiber.StatusBadRequest, "ID pos anggaran tidak valid")
	}

	var req model.BudgetRequest
	if err := c.BodyParser(&req); err != nil {
		return respondFail(c, fiber.StatusBadRequest, "Format request tidak valid, pastikan body berupa JSON")
	}

	result, err := h.budgetService.Update(id, &req)
	if err != nil {
		return respondDomainError(c, err)
	}

	return respondOK(c, fiber.StatusOK, "Pos anggaran berhasil diperbarui", result)
}

// GetByID godoc
// @Summary Ambil detail pos anggaran
// @Description Mengambil detail pos anggaran berdasarkan ID.
// @Tags Budget
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID pos anggaran"
// @Success 200 {object} map[string]interface{} "Detail pos anggaran berhasil diambil"
// @Failure 400 {object} map[string]interface{} "ID tidak valid"
// @Failure 401 {object} map[string]interface{} "Sesi tidak valid"
// @Failure 404 {object} map[string]interface{} "Pos anggaran tidak ditemukan"
// @Router /budgets/{id} [get]
func (h *BudgetRoute) GetByID(c *fiber.Ctx) error {
	id, ok := parsePathID(c)
	if !ok {
		return respondFail(c, fiber.StatusBadRequest, "ID pos anggaran tidak valid")
	}

	result, err := h.budgetService.GetByID(id)
	if err != nil {
		return respondDomainError(c, err)
	}

	return respondOK(c, fiber.StatusOK, "Detail pos anggaran berhasil diambil", result)
}

// List godoc
// @Summary Ambil daftar pos anggaran
// @Description Mengambil seluruh daftar pos anggaran.
// @Tags Budget
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]interface{} "Daftar pos anggaran berhasil diambil"
// @Failure 401 {object} map[string]interface{} "Sesi tidak valid"
// @Router /budgets [get]
func (h *BudgetRoute) List(c *fiber.Ctx) error {
	result, err := h.budgetService.List()
	if err != nil {
		return respondDomainError(c, err)
	}

	return respondOK(c, fiber.StatusOK, "Daftar pos anggaran berhasil diambil", result)
}