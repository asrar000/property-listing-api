package services

import (
	"encoding/json"
	"fmt"
	"property-listing-api/models"
	beego "github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/core/logs"
)

// PropertyService handles property-related operations
type PropertyService struct{}

// GetPropertyDetails fetches details for a single property
func (s *PropertyService) GetPropertyDetails(propertyID string) (*models.PropertyItem, error) {
	baseURL, _ := beego.AppConfig.String("property_service_url")
	if baseURL == "" {
		baseURL = "http://192.168.0.35:8099/api"
	}
	
	url := fmt.Sprintf("%s/%s", baseURL, propertyID)
	logs.Debug("Fetching property details from: %s", url)
	
	body, err := MakeHTTPRequest(url)
	if err != nil {
		logs.Error("Failed to fetch property details for %s: %v", propertyID, err)
		return nil, fmt.Errorf("failed to fetch property details")
	}
	
	var propertyItem models.PropertyItem
	if err := json.Unmarshal(body, &propertyItem); err != nil {
		logs.Error("Failed to parse property details for %s: %v", propertyID, err)
		return nil, fmt.Errorf("failed to parse property details")
	}
	
	return &propertyItem, nil
}

// GetPropertiesByLocation orchestrates fetching all properties for a location
func (s *PropertyService) GetPropertiesByLocation(location string) (*models.PropertyResponse, error) {
	// Step 1: Get property IDs from location service
	locationService := &LocationService{}
	propertyIDs, err := locationService.GetPropertyIDsByLocation(location)
	if err != nil {
		return nil, err
	}
	
	if len(propertyIDs) == 0 {
		logs.Info("No properties found for location: %s", location)
		return &models.PropertyResponse{Items: []models.PropertyItem{}}, nil
	}
	
	// Step 2: Fetch details for each property (in order)
	items := make([]models.PropertyItem, 0, len(propertyIDs))
	
	for _, propertyID := range propertyIDs {
		propertyDetails, err := s.GetPropertyDetails(propertyID)
		if err != nil {
			// Log error but continue with other properties
			logs.Warning("Skipping property %s due to error: %v", propertyID, err)
			continue
		}
		
		items = append(items, *propertyDetails)
	}
	
	logs.Info("Successfully fetched %d out of %d properties", len(items), len(propertyIDs))
	
	return &models.PropertyResponse{Items: items}, nil
}
