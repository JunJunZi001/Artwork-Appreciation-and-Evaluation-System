package db_tools

import (
	"time"

	"gorm.io/gorm"
)

// Image defines the image model
type Image struct {
	ID        uint      `gorm:"primaryKey"`
	UserName  string    `gorm:"not null;index"` // Associated with user
	FilePath  string    `gorm:"not null"`       // Image storage path
	FileName  string    `gorm:"not null"`       // Original filename
	FileSize  int64     `gorm:"not null"`       // File size (bytes)
	UploadAt  time.Time `gorm:"not null"`       // Upload time
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}

// InitImageModel initializes the image model
func InitImageModel(db *gorm.DB) error {
	// Auto migrate image table
	err := db.AutoMigrate(&Image{})
	if err != nil {
		return err
	}
	return nil
}
