package handler

import (
	"errors"
	"strconv"

	"kafe-backend/internal/dto"
	"kafe-backend/internal/model"
	"kafe-backend/internal/service"
	"kafe-backend/internal/utils"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type PesananHandler struct {
	pesananService service.PesananService
}

func NewPesananHandler(pesananService service.PesananService) *PesananHandler {
	return &PesananHandler{pesananService: pesananService}
}

func (h *PesananHandler) DaftarPesanan(c fiber.Ctx) error {
	userID, role, ok := pesananAuth(c)
	if !ok {
		return utils.Gagal(c, fiber.StatusUnauthorized, "payload token tidak valid")
	}
	if !pesananRoleAllowed(role) {
		return utils.Gagal(c, fiber.StatusForbidden, "akses ditolak")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	} else if limit > 100 {
		limit = 100
	}

	pesanans, total, err := h.pesananService.Daftar(page, limit, c.Query("status"), userID, role)
	if err != nil {
		return gagalPesanan(c, err)
	}

	data := make([]dto.PesananResponse, 0, len(pesanans))
	for _, pesanan := range pesanans {
		data = append(data, pesananResponse(pesanan))
	}

	return utils.SuksesPaginasi(c, data, page, limit, total, "berhasil")
}

func (h *PesananHandler) DetailPesanan(c fiber.Ctx) error {
	userID, role, ok := pesananAuth(c)
	if !ok {
		return utils.Gagal(c, fiber.StatusUnauthorized, "payload token tidak valid")
	}
	if !pesananRoleAllowed(role) {
		return utils.Gagal(c, fiber.StatusForbidden, "akses ditolak")
	}

	id, err := parsePesananID(c)
	if err != nil {
		return utils.Gagal(c, fiber.StatusBadRequest, "id tidak valid")
	}

	pesanan, err := h.pesananService.Detail(id, userID, role)
	if err != nil {
		return gagalPesanan(c, err)
	}
	if pesanan == nil {
		return utils.Gagal(c, fiber.StatusInternalServerError, "terjadi kesalahan internal")
	}

	return utils.Sukses(c, pesananResponse(*pesanan), "berhasil")
}

func (h *PesananHandler) BuatPesanan(c fiber.Ctx) error {
	userID, role, ok := pesananAuth(c)
	if !ok {
		return utils.Gagal(c, fiber.StatusUnauthorized, "payload token tidak valid")
	}
	if !pesananRoleAllowed(role) {
		return utils.Gagal(c, fiber.StatusForbidden, "akses ditolak")
	}

	var req dto.PesananRequest
	if err := c.Bind().Body(&req); err != nil {
		return utils.Gagal(c, fiber.StatusBadRequest, "body tidak valid")
	}
	if validationErrors := utils.Validasi(req); len(validationErrors) > 0 {
		return utils.GagalValidasi(c, validationErrors)
	}

	pesanan, err := h.pesananService.Buat(userID, req)
	if err != nil {
		return gagalPesanan(c, err)
	}
	if pesanan == nil {
		return utils.Gagal(c, fiber.StatusInternalServerError, "terjadi kesalahan internal")
	}

	return utils.SuksesCreate(c, pesananResponse(*pesanan), "dibuat")
}

func (h *PesananHandler) UpdateStatusPesanan(c fiber.Ctx) error {
	id, err := parsePesananID(c)
	if err != nil {
		return utils.Gagal(c, fiber.StatusBadRequest, "id tidak valid")
	}

	var req struct {
		Status string `json:"status" validate:"required,oneof=menunggu diproses selesai"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return utils.Gagal(c, fiber.StatusBadRequest, "body tidak valid")
	}
	if validationErrors := utils.Validasi(req); len(validationErrors) > 0 {
		return utils.GagalValidasi(c, validationErrors)
	}

	pesanan, err := h.pesananService.UpdateStatus(id, req.Status)
	if err != nil {
		return gagalPesanan(c, err)
	}
	if pesanan == nil {
		return utils.Gagal(c, fiber.StatusInternalServerError, "terjadi kesalahan internal")
	}

	return utils.Sukses(c, pesananResponse(*pesanan), "berhasil")
}

func (h *PesananHandler) HapusPesanan(c fiber.Ctx) error {
	id, err := parsePesananID(c)
	if err != nil {
		return utils.Gagal(c, fiber.StatusBadRequest, "id tidak valid")
	}

	if err := h.pesananService.Hapus(id); err != nil {
		return gagalPesanan(c, err)
	}

	return utils.Sukses(c, nil, "berhasil")
}

func pesananAuth(c fiber.Ctx) (uint, string, bool) {
	userID, ok := c.Locals("user_id").(uint)
	if !ok {
		return 0, "", false
	}
	role, ok := c.Locals("role").(string)
	if !ok {
		return 0, "", false
	}

	return userID, role, true
}

func pesananRoleAllowed(role string) bool {
	return role == "admin" || role == "pelanggan"
}

func parsePesananID(c fiber.Ctx) (uint, error) {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return 0, err
	}

	return uint(id), nil
}

func gagalPesanan(c fiber.Ctx, err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return utils.Gagal(c, fiber.StatusNotFound, "tidak ditemukan")
	}

	switch err.Error() {
	case "akses ditolak":
		return utils.Gagal(c, fiber.StatusForbidden, "akses ditolak")
	case "items pesanan tidak boleh kosong":
		return utils.GagalValidasi(c, map[string]string{
			"items": "minimal 1 item",
		})
	case "member tidak aktif":
		return utils.GagalValidasi(c, map[string]string{
			"member_id": "member tidak aktif",
		})
	case "status tidak valid":
		return utils.GagalValidasi(c, map[string]string{
			"status": "status tidak valid",
		})
	default:
		return utils.Gagal(c, fiber.StatusInternalServerError, "terjadi kesalahan internal")
	}
}

func pesananResponse(pesanan model.Pesanan) dto.PesananResponse {
	response := dto.PesananResponse{
		ID:           pesanan.ID,
		Subtotal:     pesanan.Subtotal,
		DiskonPersen: pesanan.DiskonPersen,
		Total:        pesanan.Total,
		Status:       pesanan.Status,
		Detail:       make([]dto.DetailResponse, 0, len(pesanan.Detail)),
		CreatedAt:    pesanan.CreatedAt,
	}

	if pesanan.Member != nil {
		response.Member = &dto.MemberResponse{
			ID:      pesanan.Member.ID,
			Nama:    pesanan.Member.Nama,
			Telepon: pesanan.Member.Telepon,
			Diskon:  pesanan.Member.Diskon,
			Aktif:   pesanan.Member.Aktif,
		}
	}

	for _, detail := range pesanan.Detail {
		detailResponse := dto.DetailResponse{
			Jumlah:       detail.Jumlah,
			HargaSatuan:  detail.HargaSatuan,
			SubtotalItem: detail.SubtotalItem,
		}
		if detail.Menu != nil {
			detailResponse.Menu = dto.MenuResponse{
				ID:       detail.Menu.ID,
				Nama:     detail.Menu.Nama,
				Harga:    detail.Menu.Harga,
				Kategori: detail.Menu.Kategori,
			}
		}
		response.Detail = append(response.Detail, detailResponse)
	}

	return response
}
