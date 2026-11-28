package main

import (
    "kafe-backend/internal/config"
    "kafe-backend/internal/database"
    "kafe-backend/internal/handler"
    "kafe-backend/internal/middleware"
    "kafe-backend/internal/repository"
    "kafe-backend/internal/router"
    "kafe-backend/internal/service"
    "log"

    "github.com/gofiber/fiber/v3"
)

func main() {
    cfg := config.Load()

    db, err := database.Connect(cfg.DBDSN)
    if err != nil {
        log.Fatalf("Gagal terhubung ke database: %v", err)
    }

    // Inisialisasi Repository
    userRepo := repository.NewUserRepo(db)
    menuRepo := repository.NewMenuRepo(db)
    memberRepo := repository.NewMemberRepo(db)
    pesananRepo := repository.NewPesananRepo(db)

    // Inisialisasi Service
    authService := service.NewAuthService(userRepo)
    menuService := service.NewMenuService(menuRepo)
    memberService := service.NewMemberService(memberRepo)
    pesananService := service.NewPesananService(pesananRepo, menuRepo, memberRepo)

    // Inisialisasi Handler
    handlers := router.Handlers{
        Status:  handler.NewStatusHandler(),
        Auth:    handler.NewAuthHandler(authService),
        Menu:    handler.NewMenuHandler(menuService),
        Member:  handler.NewMemberHandler(memberService),
        Pesanan: handler.NewPesananHandler(pesananService),
    }

    app := fiber.New(fiber.Config{
        ErrorHandler: middleware.ErrorHandler,
    })

    router.Setup(app, cfg, handlers)

    log.Printf("Server berjalan di port :%s", cfg.Port)
    if err := app.Listen(":" + cfg.Port); err != nil {
        log.Fatalf("Gagal menjalankan server: %v", err)
    }
}
