package controller

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// HistoryItem represents a single history record
type HistoryItem struct {
	FileName         string `json:"fileName"`
	UploadTime       string `json:"uploadTime"`
	ImagePath        string `json:"imagePath"`
	UserAnalysis     string `json:"userAnalysis"`
	AIAnalysis       string `json:"aiAnalysis"`
	ComparisonResult string `json:"comparisonResult"`
}

// GetEvaluationHistory handles retrieving user's evaluation history
func GetEvaluationHistory(c *gin.Context) {
	// Get current logged-in user
	userName, exists := c.Get("userName")
	if !exists {
		c.JSON(401, gin.H{"success": false, "message": "Not logged in"})
		return
	}

	// Define the user's evaluation directory
	baseDir := filepath.Join("uploads_for_evaluation")
	evalDir := filepath.Join(baseDir, userName.(string))

	// Check if directory exists
	if _, err := os.Stat(evalDir); os.IsNotExist(err) {
		c.JSON(200, gin.H{"success": true, "data": []HistoryItem{}})
		return
	}

	// Read all files in the directory
	files, err := os.ReadDir(evalDir)
	if err != nil {
		c.JSON(500, gin.H{"success": false, "message": "Failed to read evaluation directory"})
		return
	}

	// Group files by timestamp
	fileGroups := make(map[string]map[string]string)
	fmt.Printf("Start processing files in directory: %s\n", evalDir)
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		fmt.Printf("Processing file: %s\n", file.Name())

		fileName := file.Name()
		extension := filepath.Ext(fileName)
		baseName := strings.TrimSuffix(fileName, extension)

		// Handle AI analysis files (with _AI suffix)
		if strings.HasSuffix(baseName, "_AI") {
			timestamp := strings.TrimSuffix(baseName, "_AI")
			if _, exists := fileGroups[timestamp]; !exists {
				fileGroups[timestamp] = make(map[string]string)
			}
			fileGroups[timestamp]["aiFile"] = fileName
		} else {
			// Handle regular image and text files
			timestamp := baseName
			if _, exists := fileGroups[timestamp]; !exists {
				fileGroups[timestamp] = make(map[string]string)
			}

			if extension == ".jpg" || extension == ".jpeg" || extension == ".png" {
				fileGroups[timestamp]["imageFile"] = fileName
				fmt.Printf("Found image file: %s, timestamp: %s\n", fileName, timestamp)
			} else if extension == ".txt" {
				fileGroups[timestamp]["textFile"] = fileName
			}
		}
	}

	// Convert to response format
	historyItems := make([]HistoryItem, 0)
	for timestamp, files := range fileGroups {
		// Skip incomplete entries
		if _, hasImage := files["imageFile"]; !hasImage {
			continue
		}
		if _, hasText := files["textFile"]; !hasText {
			continue
		}

		// Create history item
		timeObj := time.Unix(int64(0), 0) // Default time
		if timestampInt, err := strconv.ParseInt(timestamp, 10, 64); err == nil {
			timeObj = time.Unix(int64(timestampInt), 0)
		}

		// Read file contents
		userAnalysis := ""
		aiAnalysis := ""

		// Read user analysis
		if textFile, exists := files["textFile"]; exists {
			textPath := filepath.Join(evalDir, textFile)
			if content, err := os.ReadFile(textPath); err == nil {
				userAnalysis = string(content)
			}
		}

		// Read AI analysis
		if aiFile, exists := files["aiFile"]; exists {
			aiPath := filepath.Join(evalDir, aiFile)
			if content, err := os.ReadFile(aiPath); err == nil {
				aiAnalysis = string(content)
			}
		}

		// Create image URL path
		imageURL := ""
		if imageFile, exists := files["imageFile"]; exists {
			// Create a relative path for the frontend to access
			imageURL = fmt.Sprintf("/uploads_for_evaluation/%s/%s", userName.(string), imageFile)
			fullImagePath := filepath.Join(evalDir, imageFile)
			fmt.Printf("Building image URL: %s, full path: %s\n", imageURL, fullImagePath)

			// Check if the image file actually exists
			if _, err := os.Stat(fullImagePath); os.IsNotExist(err) {
				fmt.Printf("Warning: Image file does not exist: %s\n", fullImagePath)
			} else {
				fmt.Printf("Confirmed image file exists: %s\n", fullImagePath)
			}
		}

		item := HistoryItem{
			FileName:     files["imageFile"],
			UploadTime:   timeObj.Format("2006-01-02 15:04:05"),
			ImagePath:    imageURL,
			UserAnalysis: userAnalysis,
			AIAnalysis:   aiAnalysis,
			// ComparisonResult would be added if available
		}

		historyItems = append(historyItems, item)
	}

	// Sort by timestamp (newest first)
	sort.Slice(historyItems, func(i, j int) bool {
		return historyItems[i].UploadTime > historyItems[j].UploadTime
	})

	c.JSON(200, gin.H{"success": true, "data": historyItems})
}
