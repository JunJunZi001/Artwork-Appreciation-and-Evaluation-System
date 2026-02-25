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

// EvaluationUploadResponse defines the upload response structure
type EvaluationUploadResponse struct {
	Success          bool   `json:"success"`
	Message          string `json:"message"`
	EvaluationID     uint   `json:"evaluation_id,omitempty"`
	ComparisonResult string `json:"comparison_result,omitempty"`
}

// UploadEvaluation handles evaluation upload
func UploadEvaluation(c *gin.Context) {
	// Get current logged-in user
	userName, exists := c.Get("userName")
	if !exists {
		c.JSON(401, EvaluationUploadResponse{Success: false, Message: "Not logged in"})
		return
	}

	// Get uploaded file
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(400, EvaluationUploadResponse{Success: false, Message: "File upload failed"})
		return
	}

	// Validate file type
	ext := filepath.Ext(file.Filename)
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		c.JSON(400, EvaluationUploadResponse{Success: false, Message: "Only jpg, jpeg and png image formats are supported"})
		return
	}

	// Get analysis text
	analysisText := c.PostForm("analysis")
	if analysisText == "" {
		c.JSON(400, EvaluationUploadResponse{Success: false, Message: "Analysis text is required"})
		return
	}

	// Create evaluation folder
	baseDir := filepath.Join("uploads_for_evaluation")
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		c.JSON(500, EvaluationUploadResponse{Success: false, Message: "Failed to create base evaluation directory"})
		return
	}

	evalDir := filepath.Join(baseDir, userName.(string))
	if err := os.MkdirAll(evalDir, 0755); err != nil {
		c.JSON(500, EvaluationUploadResponse{Success: false, Message: "Failed to create user evaluation directory"})
		return
	}

	// Generate filename and save
	timestamp := time.Now().Unix()
	fileName := fmt.Sprintf("%d%s", timestamp, ext)
	relativePath := filepath.Join(evalDir, fileName)

	// Get absolute path
	abspath, err := filepath.Abs(relativePath)
	if err != nil {
		c.JSON(500, EvaluationUploadResponse{Success: false, Message: "Failed to get absolute file path"})
		return
	}

	if err := c.SaveUploadedFile(file, relativePath); err != nil {
		c.JSON(500, EvaluationUploadResponse{Success: false, Message: "Failed to save file"})
		return
	}

	// Save analysis text to file
	analysisPath := filepath.Join(evalDir, fmt.Sprintf("%d.txt", timestamp))
	if err := os.WriteFile(analysisPath, []byte(analysisText), 0644); err != nil {
		c.JSON(500, EvaluationUploadResponse{Success: false, Message: "Failed to save analysis text"})
		return
	}
	// Get absolute path of analysis file
	abspathAnalysis, err := filepath.Abs(analysisPath)
	if err != nil {
		c.JSON(500, EvaluationUploadResponse{Success: false, Message: "Failed to get absolute analysis file path"})
		return
	}

	// Create empty AI analysis file immediately after saving user files
	aiAnalysisPath := filepath.Join(evalDir, fmt.Sprintf("%d_AI.txt", timestamp))
	if err := os.WriteFile(aiAnalysisPath, []byte(""), 0644); err != nil {
		c.JSON(500, EvaluationUploadResponse{Success: false, Message: "Failed to create empty AI analysis file"})
		return
	}
	// Get absolute path of AI analysis file
	abspathAI, err := filepath.Abs(aiAnalysisPath)
	if err != nil {
		c.JSON(500, EvaluationUploadResponse{Success: false, Message: "Failed to get absolute AI analysis file path"})
		return
	}

	// Get database connection
	db, exists := c.Get("db")
	if !exists {
		c.JSON(500, EvaluationUploadResponse{Success: false, Message: "Database connection failed"})
		return
	}

	// Create evaluation record
	evaluation := db_tools.Evaluation{
		UserName:         userName.(string),
		UserImgPath:      abspath,
		UserAnalysisPath: abspathAnalysis,
		AIAnalysisPath:   abspathAI,
		FileName:         file.Filename,
		FileSize:         file.Size,
		UploadAt:         time.Now(),
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	if err := db.(*gorm.DB).Create(&evaluation).Error; err != nil {
		c.JSON(500, EvaluationUploadResponse{Success: false, Message: "Failed to save evaluation record"})
		return
	}

	// Call model to process image and save AI analysis
	aiAnalysis, err := Call_model(abspath)
	if err != nil {
		c.JSON(500, EvaluationUploadResponse{Success: false, Message: "Failed to process image with AI model"})
		return
	}
	fmt.Print("OK!!!")

	// Write AI analysis result to file
	if err := os.WriteFile(aiAnalysisPath, []byte(aiAnalysis), 0644); err != nil {
		c.JSON(500, EvaluationUploadResponse{Success: false, Message: "Failed to save AI analysis result"})
		return
	}

	// Call model comparison between user and AI analysis
	comparisonResult, err := Call_model_comparison(abspathAnalysis, abspathAI)
	if err != nil {
		c.JSON(500, EvaluationUploadResponse{Success: false, Message: "Failed to compare analysis results"})
		return
	}
	fmt.Println("Comparison result:", comparisonResult)

	c.JSON(200, EvaluationUploadResponse{
		Success:          true,
		Message:          "Evaluation uploaded successfully",
		EvaluationID:     evaluation.ID,
		ComparisonResult: comparisonResult,
	})
}
