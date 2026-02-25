package controller

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"backend/db_tools"
)

// ImageUploadResponse defines the upload response structure
type ImageUploadResponse struct {
	Success  bool        `json:"success"`
	Message  string      `json:"message"`
	ImageID  uint        `json:"image_id,omitempty"`
	Analysis interface{} `json:"analysis,omitempty"`
}

// UploadImage handles image upload
func UploadImage(c *gin.Context) {
	// Get current logged-in user
	userName, exists := c.Get("userName")
	if !exists {
		c.JSON(401, ImageUploadResponse{Success: false, Message: "Not logged in"})
		return
	}

	// Get uploaded file
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(400, ImageUploadResponse{Success: false, Message: "File upload failed"})
		return
	}

	// Validate file type
	ext := filepath.Ext(file.Filename)
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		c.JSON(400, ImageUploadResponse{Success: false, Message: "Only jpg, jpeg and png image formats are supported"})
		return
	}

	// Create user folder
	userDir := filepath.Join("uploads_for_analysis", userName.(string))
	if err := os.MkdirAll(userDir, 0755); err != nil {
		c.JSON(500, ImageUploadResponse{Success: false, Message: "Failed to create user directory"})
		return
	}

	// Generate filename and save
	timestamp := time.Now().Unix()
	fileName := fmt.Sprintf("%d%s", timestamp, ext)
	relativePath := filepath.Join(userDir, fileName)

	// Get absolute path
	absPath, err := filepath.Abs(relativePath)
	if err != nil {
		c.JSON(500, ImageUploadResponse{Success: false, Message: "Failed to get absolute file path"})
		return
	}

	if err := c.SaveUploadedFile(file, relativePath); err != nil {
		c.JSON(500, ImageUploadResponse{Success: false, Message: "Failed to save file"})
		return
	}

	// Get database connection
	db, exists := c.Get("db")
	if !exists {
		c.JSON(500, ImageUploadResponse{Success: false, Message: "Database connection failed"})
		return
	}

	// Create image record
	image := db_tools.Image{
		UserName:  userName.(string),
		FilePath:  absPath,
		FileName:  file.Filename,
		FileSize:  file.Size,
		UploadAt:  time.Now(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := db.(*gorm.DB).Create(&image).Error; err != nil {
		c.JSON(500, ImageUploadResponse{Success: false, Message: "Failed to save image record"})
		return
	}

	// Call AI analysis function
	analysisResult, err := Call_model(absPath)
	fmt.Println(analysisResult) // Print the result to the console for debugging purposes
	if err != nil {
		c.JSON(500, ImageUploadResponse{Success: false, Message: "AI analysis failed: " + err.Error()})
		return
	}

	c.JSON(200, ImageUploadResponse{
		Success:  true,
		Message:  "Image uploaded successfully",
		ImageID:  image.ID,
		Analysis: analysisResult,
	})
}
