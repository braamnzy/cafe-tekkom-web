// SLOT B — isi di prompt anggota
package handler

import (
    "kafe-backend/internal/service"
    "kafe-backend/internal/utils"

    "github.com/gofiber/fiber/v3"
)

type MemberHandler struct {
    memberService service.MemberService
}

func NewMemberHandler(memberService service.MemberService) *MemberHandler {
    return &MemberHandler{memberService: memberService}
}

func (h *MemberHandler) DaftarMember(c fiber.Ctx) error {
    return utils.Gagal(c, 501, "belum diimplementasi")
}

func (h *MemberHandler) DetailMember(c fiber.Ctx) error {
    return utils.Gagal(c, 501, "belum diimplementasi")
}

func (h *MemberHandler) BuatMember(c fiber.Ctx) error {
    return utils.Gagal(c, 501, "belum diimplementasi")
}

func (h *MemberHandler) UpdateMember(c fiber.Ctx) error {
    return utils.Gagal(c, 501, "belum diimplementasi")
}

func (h *MemberHandler) HapusMember(c fiber.Ctx) error {
    return utils.Gagal(c, 501, "belum diimplementasi")
}
