package route

import (
	"github.com/gofiber/fiber/v2"
	"github.com/transpara/backend/app/model"
	"github.com/transpara/backend/app/service"
)

// CategoryRoute menangani request HTTP untuk kategori transaksi.
// Tidak ada business logic di sini, semua diteruskan ke service.
type CategoryRoute struct {
	categoryService service.CategoryService
}

func NewCategoryRoute(categoryService service.CategoryService) *CategoryRoute {
	return &CategoryRoute{categoryService: categoryService}
}

// Create godoc
// @Summary Buat kategori transaksi
// @Description Membuat kategori transaksi baru. Khusus pengguna dengan role bendahara.
// @Tags Category
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body model.CreateCategoryRequest true "Data kategori transaksi"
// @Success 201 {object} map[string]interface{} "Kategori berhasil dibuat"
// @Failure 400 {object} map[string]interface{} "Format request tidak valid atau pembuatan gagal"
// @Failure 401 {object} map[string]interface{} "Sesi tidak valid"
// @Failure 403 {object} map[string]interface{} "Tidak memiliki hak akses"
// @Router /categories [post]
func (h *CategoryRoute) Create(c *fiber.Ctx) error {
	var req model.CreateCategoryRequest
	if err := c.BodyParser(&req); err != nil {
		return respondFail(c, fiber.StatusBadRequest, "Format request tidak valid, pastikan body berupa JSON")
	}

	result, err := h.categoryService.Create(&req)
	if err != nil {
		return respondDomainError(c, err)
	}

	return respondOK(c, fiber.StatusCreated, "Kategori berhasil dibuat", result)
}

// List godoc
// @Summary Filter Kategori Transaksi
// @Description Mengambil daftar kategori transaksi berdasarkan tipe income atau expense. Jika tipe tidak diisi, semua kategori ditampilkan.
// @Tags Category
// @Security BearerAuth
// @Produce json
// @Param type query string false "Tipe kategori" Enums(income, expense)
// @Success 200 {object} map[string]interface{} "Daftar kategori berhasil diambil"
// @Failure 401 {object} map[string]interface{} "Sesi tidak valid"
// @Router /categories [get]
func (h *CategoryRoute) List(c *fiber.Ctx) error {
	result, err := h.categoryService.List(c.Query("type"))
	if err != nil {
		return respondDomainError(c, err)
	}

	return respondOK(c, fiber.StatusOK, "Daftar kategori berhasil diambil", result)
}