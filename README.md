
# Project Setup Guide

## Project Information
- **Author**: Tang Jun
- **Date**: 2025/3/30
- **Version**: 1.0

## Database
- **Database**: MySQL
- **Version**: 8.041
- **Architecture**: x86_64

## Prerequisites
- Go 1.23
- Node.js (compatible with Vue3)
- PyTorch (CUDA-GPU or CPU version)
- Ollama platform
- MySQL 8.041

## Database Setup
1. Install MySQL 8.041
2. Create database for the project
3. Configure database connection in backend configuration
   ```bash
   # Example database creation
   CREATE DATABASE project_database;
   CREATE USER 'project_user'@'localhost' IDENTIFIED BY 'your_password';
   GRANT ALL PRIVILEGES ON project_database.* TO 'project_user'@'localhost';
   FLUSH PRIVILEGES;
   ```

## Environment Setup

### Backend (Go)
1. Install Go 1.23
2. Navigate to the 'backend' directory
3. Install dependencies:
   ```bash
   go mod tidy
   ```

### Local Model Environment
#### PyTorch Setup
- For GPU (CUDA) environments: Use pytorch-cuda-gpu version
- For CPU environments (Windows/MacOS): Use pytorch-cpu version

#### Ollama Setup
1. Install Ollama platform
2. Start Ollama service
3. Download Gemma3 model:
   ```bash
   ollama run gemma3:4b
   ```

**Important:** 
- Disable VPN or proxy tools to ensure Ollama API calls work correctly
- Proxy can prevent backend from responding to frontend requests

### Frontend (Vue3)
1. Navigate to 'frontend' directory
2. Install dependencies:
   ```bash
   npm install
   ```

## Running the Project

### Start Backend
1. Navigate to 'backend' directory
2. Run the Go server:
   ```bash
   go run main.go
   ```
   - Creates localhost:8080 for backend services

### Start Frontend
1. Navigate to 'frontend' directory
2. Run development server:
   ```bash
   npm run dev
   ```
   - Creates localhost:5173 (or 5174)

### Access Application
Open browser and visit:
- `http://localhost:5173` (or `http://localhost:5174`)

## Troubleshooting
- Ensure all dependencies are installed
- Check that Ollama service is running
- Verify MySQL database connection
- Verify no proxy/VPN interference
- Confirm Go, Node.js, and PyTorch versions are compatible

## Note
This guide assumes a standard development setup. Adjust commands as needed for your specific environment.
