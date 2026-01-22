package services

import (
	"encoding/json"
	"fmt"
	beego "github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/core/logs"
)

// LocationService handles location-related operations
type LocationService struct{}

// GetPropertyIDsByLocation fetches property IDs from the location service
func (s *LocationService) GetPropertyIDsByLocation(location string) ([]string, error) {
	baseURL, _ := beego.AppConfig.String("location_service_url")
	if baseURL == "" {
		baseURL = "http://192.168.0.35:8099/api"
	}
	
	url := fmt.Sprintf("%s/%s", baseURL, location)
	logs.Info("Fetching property IDs from: %s", url)
	
	body, err := MakeHTTPRequest(url)
	if err != nil {
		logs.Error("Failed to fetch property IDs: %v", err)
		return nil, fmt.Errorf("failed to fetch property IDs from location service")
	}
	
	var propertyIDs []string
	if err := json.Unmarshal(body, &propertyIDs); err != nil {
		logs.Error("Failed to parse property IDs response: %v", err)
		return nil, fmt.Errorf("failed to parse location service response")
	}
	
	logs.Info("Fetched %d property IDs", len(propertyIDs))
	return propertyIDs, nil
}
