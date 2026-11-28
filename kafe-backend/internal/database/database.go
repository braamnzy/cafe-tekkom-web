package database

import (
	"kafe-backend/internal/model"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Connect(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	err = db.AutoMigrate(
		&model.User{},
		&model.Menu{},
		&model.Member{},
		&model.Pesanan{},
		&model.DetailPesanan{},
	)
	if err != nil {
		return nil, err
	}

	log.Println("Koneksi database dan AutoMigrate berhasil")

	return db, nil
}