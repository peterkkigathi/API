package utils

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

func GetEnvVariable(key string) (string, error) {
	// Try to load .env file (for local development), but don't fail if it doesn't exist
	_ = godotenv.Load(".env")

	value := os.Getenv(key)
	if value == "" {
		err := fmt.Errorf("Environment variable %s not correct", key)
		return "", err
	}

	return value, nil
}

// BuggyTestFunction added to test Bugbot
func BuggyTestFunction(input []string) string {
	// Intentional bug: not checking if slice is empty before accessing
	firstItem := input[0] // Potential index out of range panic

	// Inefficient string concatenation
	result := ""
	for _, item := range input {
		result = result + item + "," // Should use strings.Builder
	}

	return firstItem + result
}
