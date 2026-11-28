package handler

import (
	"kafe-backend/internal/dto"
	"kafe-backend/internal/service"
	"kafe-backend/internal/utils"
	"strconv"

	"github.com/gofiber/fiber/v3"
)

type MemberHandler struct {
	memberService service.MemberService
}

func NewMemberHandler(memberService service.MemberService) *MemberHandler {
	return &MemberHandler{memberService: memberService}
}

// GET /api/member
func (h *MemberHandler) DaftarMember(c fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	search := c.Query("search")
	aktifQuery := c.Query("aktif")

	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	var aktif *bool

	switch aktifQuery {
	case "true":
		value := true
		aktif = &value
	case "false":
		value := false
		aktif = &value
	case "":
		aktif = nil
	default:
		return utils.Gagal(c, fiber.StatusBadRequest, "filter aktif tidak valid")
	}

	members, total, err := h.memberService.Daftar(
		page, limit, search, aktif,
	)

	if err != nil {
		return utils.Gagal(c, fiber.StatusInternalServerError, "gagal mengambil daftar member")
	}

	return utils.SuksesPaginasi(
		c, members, page, limit, total,
		"daftar member berhasil diambil",
	)
}

// GET /api/member/:id
func (h *MemberHandler) DetailMember(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, strconv.IntSize)

	if err != nil || id == 0 {
		return utils.Gagal(c, fiber.StatusBadRequest, "id tidak valid")
	}

	member, err := h.memberService.Detail(uint(id))

	if err != nil {
		if err.Error() == "member tidak ditemukan" {
			return utils.Gagal(c, fiber.StatusNotFound, err.Error())
		}

		return utils.Gagal(c, fiber.StatusInternalServerError, "gagal mengambil detail member")
	}

	return utils.Sukses(c, member, "detail member berhasil diambil")
}

// POST /api/member
func (h *MemberHandler) BuatMember(c fiber.Ctx) error {
	var req dto.MemberRequest

	if err := c.Bind().JSON(&req); err != nil {
		return utils.Gagal(c, fiber.StatusBadRequest, "format request tidak valid")
	}

	if errs := utils.Validasi(req); len(errs) > 0 {
		return utils.GagalValidasi(c, errs)
	}

	member, err := h.memberService.Buat(req)

	if err != nil {
		if err.Error() == "telepon sudah terdaftar" {
			return utils.Gagal(c, fiber.StatusConflict, err.Error())
		}

		return utils.Gagal(c, fiber.StatusInternalServerError, "gagal membuat member")
	}

	return utils.SuksesCreate(c, member, "member dibuat")
}

// PUT /api/member/:id
func (h *MemberHandler) UpdateMember(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, strconv.IntSize)

	if err != nil || id == 0 {
		return utils.Gagal(c, fiber.StatusBadRequest, "id tidak valid")
	}

	var req dto.MemberRequest

	if err := c.Bind().JSON(&req); err != nil {
		return utils.Gagal(c, fiber.StatusBadRequest, "format request tidak valid")
	}

	if errs := utils.Validasi(req); len(errs) > 0 {
		return utils.GagalValidasi(c, errs)
	}

	member, err := h.memberService.Update(uint(id), req)

	if err != nil {
		switch err.Error() {
		case "member tidak ditemukan":
			return utils.Gagal(c, fiber.StatusNotFound, err.Error())
		case "telepon sudah terdaftar":
			return utils.Gagal(c, fiber.StatusConflict, err.Error())
		default:
			return utils.Gagal(c, fiber.StatusInternalServerError, "gagal memperbarui member")
		}
	}

	return utils.Sukses(c, member, "member diperbarui")
}

// DELETE /api/member/:id
func (h *MemberHandler) HapusMember(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, strconv.IntSize)

	if err != nil || id == 0 {
		return utils.Gagal(c, fiber.StatusBadRequest, "id tidak valid")
	}

	if err := h.memberService.Hapus(uint(id)); err != nil {
		if err.Error() == "member tidak ditemukan" {
			return utils.Gagal(c, fiber.StatusNotFound, err.Error())
		}

		return utils.Gagal(c, fiber.StatusInternalServerError, "gagal menghapus member")
	}

	return utils.Sukses(c, nil, "member dihapus")
}
