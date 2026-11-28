package main

import (
	"errors"
	"kafe-backend/internal/model"
	"log"
	"os"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedAdmin(db *gorm.DB) {
	email := strings.TrimSpace(strings.ToLower(os.Getenv("ADMIN_EMAIL")))
	if email == "" {
		email = "admin@kafe.com"
	}

	password := os.Getenv("ADMIN_PASSWORD")
	if password == "" {
		password = "admin123"
	}

	var existing model.User
	err := db.Where("email = ?", email).First(&existing).Error
	if err == nil {
		log.Printf("Seed admin: akun %s sudah tersedia", email)
		return
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Printf("Seed admin gagal mengecek database: %v", err)
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Seed admin gagal hash password: %v", err)
		return
	}

	admin := model.User{
		Nama:     "Admin Kafe",
		Email:    email,
		Password: string(hashed),
		Role:     "admin",
	}

	if err := db.Create(&admin).Error; err != nil {
		log.Printf("Seed admin gagal membuat akun: %v", err)
		return
	}

	log.Printf("Seed admin berhasil dibuat (%s)", email)
}