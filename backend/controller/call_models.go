package controller

import (
	"bytes"
	"encoding/json" // Import package for JSON encoding
	"fmt"
	"os"
	"os/exec"
)

// Define a struct for storing output results
type ModelOutput struct {
	OllamaOutput string `json:"ollama_output"` // Using JSON tag
	VitOutput    string `json:"vit_output"`    // Using JSON tag
}

// Call_model_comparison is used to compare user analysis and AI analysis results
func Call_model_comparison(userResultPath, aiResultPath string) (string, error) {
	os.Setenv("PYTHONIOENCODING", "utf-8")

	// Enter localModels directory
	err := os.Chdir("..\\localModels")
	if err != nil {
		return "", fmt.Errorf("Error changing directory: %w", err)
	}

	// Read user result file
	userResultBytes, err := os.ReadFile(userResultPath)
	if err != nil {
		return "", fmt.Errorf("Error reading user result file: %w", err)
	}
	userResult := string(userResultBytes)

	// Read AI result file
	aiResultBytes, err := os.ReadFile(aiResultPath)
	if err != nil {
		return "", fmt.Errorf("Error reading AI result file: %w", err)
	}
	aiResult := string(aiResultBytes)

	// Create a byte buffer for receiving output
	var out bytes.Buffer

	// Call Python script call_ollama_gemma3_comparison.py
	cmd := exec.Command("python", "call_ollama_gemma3_comparison.py", userResult, aiResult)
	cmd.Stdout = &out
	cmd.Stderr = &out // Also capture error messages

	err = cmd.Run()
	if err != nil {
		return "", fmt.Errorf("Error calling call_ollama_gemma3_comparison.py: %v, Output: %s", err, out.String())
	}

	// Return to backend directory
	err = os.Chdir("..\\backend")
	if err != nil {
		return "", fmt.Errorf("Error changing directory: %w", err)
	}

	return out.String(), nil
}

// Call_model is used to execute two Python scripts and package their outputs
func Call_model(imagePath string) (string, error) {

	os.Setenv("PYTHONIOENCODING", "utf-8")

	// Enter localModels directory
	err := os.Chdir("..\\localModels")
	if err != nil {
		return "", fmt.Errorf("Error changing directory: %w", err)
	}

	// Create a byte buffer for receiving output
	var out bytes.Buffer

	// Call the second Python script call_ollama_gemma3.py
	cmdOllama := exec.Command("python", "call_ollama_gemma3.py", imagePath)
	cmdOllama.Stdout = &out
	cmdOllama.Stderr = &out // Also capture error messages

	err = cmdOllama.Run()
	if err != nil {
		return "", fmt.Errorf("Error calling call_ollama_gemma3.py: %v, Output: %s", err, out.String())
	}
	ollamaOutput := out.String() // Get Ollama output

	// Clear buffer to get the second script's output
	out.Reset()

	// Call the first Python script call_vit.py
	cmdVit := exec.Command("python", "call_vit.py", imagePath)
	cmdVit.Stdout = &out
	cmdVit.Stderr = &out // Also capture error messages

	err = cmdVit.Run()
	if err != nil {
		return "", fmt.Errorf("Error calling call_vit.py: %v, Output: %s", err, out.String())
	}
	vitOutput := out.String() // Get Vit output

	// Create a struct instance to store results
	result := ModelOutput{
		OllamaOutput: ollamaOutput,
		VitOutput:    vitOutput,
	}

	// Encode results to JSON format, using custom encoder to avoid HTML escaping
	buffer := &bytes.Buffer{}
	encoder := json.NewEncoder(buffer)
	encoder.SetEscapeHTML(false) // Disable HTML escaping, preserve & symbol

	if err := encoder.Encode(result); err != nil {
		return "", fmt.Errorf("Error encoding result to JSON: %v", err)
	}

	// Get JSON string and remove trailing newline
	jsonResult := buffer.Bytes()
	if len(jsonResult) > 0 && jsonResult[len(jsonResult)-1] == '\n' {
		jsonResult = jsonResult[:len(jsonResult)-1]
	}

	// Return to backend directory
	err = os.Chdir("..\\backend")
	if err != nil {
		return "", fmt.Errorf("Error changing directory: %w", err)
	}

	return string(jsonResult), nil // Return JSON string
}
