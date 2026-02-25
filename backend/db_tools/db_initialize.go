package db_tools

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// User defines the user model
type User struct {
	UserName string `gorm:"primaryKey"` // Username, primary key
	Password string `gorm:"not null"`   // Password field
}

// InitializeDB function for connecting to the database and creating it (if it doesn't exist)
func InitializeDB(user, password, dbName string) (*gorm.DB, error) {
	// Database connection string (without database name)
	dsn := fmt.Sprintf("%s:%s@tcp(127.0.0.1:3306)/", user, password)

	// Connect to MySQL
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("Unable to connect to MySQL database: %w", err)
	}

	// Create database (if it doesn't exist)
	err = db.Exec("CREATE DATABASE IF NOT EXISTS " + dbName).Error
	if err != nil {
		return nil, fmt.Errorf("Unable to create database: %w", err)
	}

	// Connect to the specified database
	dsnWithDB := fmt.Sprintf("%s:%s@tcp(127.0.0.1:3306)/%s?charset=utf8mb4&parseTime=True&loc=Local", user, password, dbName)
	db, err = gorm.Open(mysql.Open(dsnWithDB), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("Unable to connect to database %s: %w", dbName, err)
	}

	return db, nil
}

// Migrate function for automatically migrating database tables
func Migrate(db *gorm.DB) error {
	// Migrate user table
	err := db.AutoMigrate(&User{})
	if err != nil {
		return fmt.Errorf("User table migration failed: %w", err)
	}

	// Migrate image table
	err = db.AutoMigrate(&Image{})
	if err != nil {
		return fmt.Errorf("Image table migration failed: %w", err)
	}

	// Migrate evaluation table
	err = db.AutoMigrate(&Evaluation{})
	if err != nil {
		return fmt.Errorf("Evaluation table migration failed: %w", err)
	}

	return nil
}
