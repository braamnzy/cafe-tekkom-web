// FILE FINAL FASE 0. TIDAK BOLEH DIUBAH ANGGOTA B/C.
package router

import (
    "kafe-backend/internal/config"
    "kafe-backend/internal/handler"
    "kafe-backend/internal/middleware"
    "strings"

    "github.com/gofiber/fiber/v3"
    "github.com/gofiber/fiber/v3/middleware/cors"
    "github.com/gofiber/fiber/v3/middleware/logger"
    "github.com/gofiber/fiber/v3/middleware/recover"
)

type Handlers struct {
    Status  *handler.StatusHandler
    Auth    *handler.AuthHandler
    Menu    *handler.MenuHandler
    Member  *handler.MemberHandler
    Pesanan *handler.PesananHandler
}

func Setup(app *fiber.App, cfg *config.Config, h Handlers) {
    // Middleware global
    app.Use(recover.New())
    app.Use(logger.New())

    origins := strings.Split(cfg.CORSOrigin, ",")
    for i := range origins {
        origins[i] = strings.TrimSpace(origins[i])
    }

    app.Use(cors.New(cors.Config{
        AllowOrigins: origins,
        AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
        AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
    }))

    api := app.Group("/api")

    // Status & Publik (tanpa auth)
    api.Get("/status", h.Status.Status)
    api.Post("/auth/register", h.Auth.Register)
    api.Post("/auth/login", h.Auth.Login)
    api.Get("/menu", h.Menu.DaftarMenu)
    api.Get("/menu/:id", h.Menu.DetailMenu)

    // Auth (semua role: admin & pelanggan)
    authGroup := api.Group("", middleware.AuthRequired)
    authGroup.Get("/auth/profil", h.Auth.Profil)
    authGroup.Post("/auth/logout", h.Auth.Logout)
    authGroup.Get("/pesanan", h.Pesanan.DaftarPesanan)
    authGroup.Get("/pesanan/:id", h.Pesanan.DetailPesanan)
    authGroup.Post("/pesanan", h.Pesanan.BuatPesanan)

    // Admin only (urutan: auth -> role -> handler)
    adminGroup := authGroup.Group("", middleware.HanyaPeran("admin"))
    adminGroup.Post("/menu", h.Menu.BuatMenu)
    adminGroup.Put("/menu/:id", h.Menu.UpdateMenu)
    adminGroup.Delete("/menu/:id", h.Menu.HapusMenu)

    adminGroup.Get("/member", h.Member.DaftarMember)
    adminGroup.Get("/member/:id", h.Member.DetailMember)
    adminGroup.Post("/member", h.Member.BuatMember)
    adminGroup.Put("/member/:id", h.Member.UpdateMember)
    adminGroup.Delete("/member/:id", h.Member.HapusMember)

    adminGroup.Put("/pesanan/:id", h.Pesanan.UpdateStatusPesanan)
    adminGroup.Delete("/pesanan/:id", h.Pesanan.HapusPesanan)
}
