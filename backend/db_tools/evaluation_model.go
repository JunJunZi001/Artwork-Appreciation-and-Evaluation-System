package db_tools

import (
	"time"

	"gorm.io/gorm"
)

// Evaluation defines the evaluation model
type Evaluation struct {
	ID               uint      `gorm:"primaryKey"`
	UserName         string    `gorm:"not null;index"` // Associated with user
	UserImgPath      string    `gorm:"not null"`       // User uploaded image storage path
	UserAnalysisPath string    `gorm:"not null"`       // User analysis text storage path
	AIAnalysisPath   string    `gorm:"not null"`       // AI analysis text storage path
	FileName         string    `gorm:"not null"`       // Original filename
	FileSize         int64     `gorm:"not null"`       // File size (bytes)
	UploadAt         time.Time `gorm:"not null"`       // Upload time
	CreatedAt        time.Time `gorm:"not null"`
	UpdatedAt        time.Time `gorm:"not null"`
}

// InitEvaluationModel initializes the evaluation model
func InitEvaluationModel(db *gorm.DB) error {
	// Auto migrate evaluation table
	err := db.AutoMigrate(&Evaluation{})
	if err != nil {
		return err
	}
	return nil
}
