package infrastructure

import (
	"fmt"
	"mgmp-server/utils"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func InitDB() *gorm.DB {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=Asia/Jakarta",
		utils.GetEnv("DB_HOST", "localhost"),
		utils.GetEnv("DB_PORT", "5432"),
		utils.GetEnv("DB_USER", "root"),
		utils.GetEnv("DB_PASSWORD", ""),
		utils.GetEnv("DB_NAME", ""),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
			NoLowerCase:   false,
		},
	})

	utils.Must(err, "Koneksi database gagal")

	utils.Must(db.AutoMigrate(), "Auto migrate gagal")

	sqlDB, err := db.DB()
	utils.Must(err, "Gagal mendapatkan sql object")

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	utils.Log.Info().
		Str("host", utils.GetEnv("DB_HOST", "localhost")).
		Str("database", utils.GetEnv("DB_NAME", "")).
		Str("port", utils.GetEnv("DB_PORT", "5432")).
		Msg("Database berhasil tersambung")

	return db
}
