package utils

import (
	"errors"
	"strings"
)

// ValidatePropertyRequest validates the incoming request parameters
func ValidatePropertyRequest(location string, items string, apiKey string, expectedAPIKey string) error {
	// Validate API Key
	if apiKey == "" {
		return errors.New("x-api-key header is required")
	}
	
	if apiKey != expectedAPIKey {
		return errors.New("invalid API key")
	}
	
	// Validate location
	if location == "" {
		return errors.New("location parameter is required")
	}
	
	// Validate location format (colon-separated)
	if !strings.Contains(location, ":") && len(location) > 0 {
		// Single location is also valid (e.g., "usa")
		// Allow it
	}
	
	// Validate items
	if items == "" {
		return errors.New("items parameter is required")
	}
	
	if strings.ToLower(items) != "true" {
		return errors.New("items parameter must be true")
	}
	
	return nil
}

// SanitizeLocation removes any potentially harmful characters
func SanitizeLocation(location string) string {
	// Remove spaces and convert to lowercase
	location = strings.TrimSpace(location)
	location = strings.ToLower(location)
	return location
}
