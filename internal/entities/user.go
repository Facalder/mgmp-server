package entities

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	PublicID  string         `json:"public_id" gorm:"type:uuid;default:gen_random_uuid();not null;uniqueIndex"`
	Name      string         `json:"name" gorm:"type:varchar(255);not null"`
	Email     string         `json:"email" gorm:"type:varchar(100);not null;uniqueIndex"`
	Password  string         `json:"password" gorm:"type:text;not null"`
	PhotoURL  *string        `json:"photo_url" gorm:"type:text"`
	Role      string         `json:"role" gorm:"type:varchar(20);not null;default:'public';check:role IN ('public','admin','teacher','anggota')"`
	CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}
