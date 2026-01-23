package services

import (
	"encoding/json"
	"fmt"
	"property-listing-api/models"
	"strconv"
	beego "github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/core/logs"
)

// PropertyService handles property-related operations
type PropertyService struct{}

// ExternalPropertyResponse represents the actual API response structure
type ExternalPropertyResponse struct {
	ID                   string                 `json:"id"`
	Feed                 int                    `json:"feed"`
	Published            bool                   `json:"published"`
	Categories           string                 `json:"categories"`
	City                 string                 `json:"city"`
	Country              string                 `json:"country"`
	CountryCode          string                 `json:"country_code"`
	Display              string                 `json:"display"`
	LocationID           string                 `json:"location_id"`
	Lonlat               map[string]interface{} `json:"lonlat"`
	AmenityCategories    []string               `json:"amenity_categories"`
	BedroomCount         int                    `json:"bedroom_count"`
	BathroomCount        int                    `json:"bathroom_count"`
	Occupancy            int                    `json:"occupancy"`
	FeatureImage         string                 `json:"feature_image"`
	PropertyFlags        map[string]interface{} `json:"property_flags"`
	MinStay              int                    `json:"min_stay"`
	PropertyName         string                 `json:"property_name"`
	PropertySlug         string                 `json:"property_slug"`
	PropertyType         string                 `json:"property_type"`
	PropertyTypeCategory string                 `json:"property_type_category"`
	RoomSizeSqft         float64                `json:"room_size_sqft"`
	FeedProviderID       string                 `json:"feed_provider_id"`
	OwnerID              string                 `json:"owner_id"`
	Archived             []string               `json:"archived"`
	FeedProviderURL      string                 `json:"feed_provider_url"`
}

// transformToPropertyItem converts external API response to our PropertyItem model
func transformToPropertyItem(external *ExternalPropertyResponse) *models.PropertyItem {
	// Parse categories
	var categories []models.Category
	if external.Categories != "" {
		var rawCategories []map[string]interface{}
		if err := json.Unmarshal([]byte(external.Categories), &rawCategories); err == nil {
			for _, cat := range rawCategories {
				category := models.Category{
					Name: getStringValue(cat, "Name"),
					Slug: getStringValue(cat, "Slug"),
					Type: getStringValue(cat, "Type"),
				}
				
				// Parse Display array
				if display, ok := cat["Display"].([]interface{}); ok {
					for _, d := range display {
						if str, ok := d.(string); ok {
							category.Display = append(category.Display, str)
						}
					}
				}
				
				categories = append(categories, category)
			}
		}
	}
	
	// Extract lat/lng from lonlat
	lat := ""
	lng := ""
	if coordinates, ok := external.Lonlat["coordinates"].([]interface{}); ok && len(coordinates) == 2 {
		if lngVal, ok := coordinates[0].(float64); ok {
			lng = strconv.FormatFloat(lngVal, 'f', 6, 64)
		}
		if latVal, ok := coordinates[1].(float64); ok {
			lat = strconv.FormatFloat(latVal, 'f', 6, 64)
		}
	}
	
	// Build amenities map (unsorted - in original order)
	amenities := make(map[string]string)
	for i, amenity := range external.AmenityCategories {
		amenities[strconv.Itoa(i+1)] = amenity
	}
	
	// Check if pet friendly
	isPetFriendly := false
	if external.PropertyFlags != nil {
		if val, ok := external.PropertyFlags["is_pet_friendly"].(bool); ok {
			isPetFriendly = val
		}
	}
	
	// Find slug from categories (use last category's slug)
	slug := ""
	propertySlug := ""
	if len(categories) > 0 {
		slug = categories[len(categories)-1].Slug
		propertySlug = slug // Set PropertySlug to the last category slug
	}
	
	return &models.PropertyItem{
		ID:        external.ID,
		Feed:      external.Feed,
		Published: external.Published,
		GeoInfo: models.GeoInfo{
			Categories:  categories,
			City:        external.City,
			Country:     external.Country,
			CountryCode: external.CountryCode,
			Display:     external.Display,
			LocationID:  external.LocationID,
			Lat:         lat,
			Lng:         lng,
			Slug:        slug,
		},
		Property: models.Property{
			Amenities: amenities,
			Counts: models.Counts{
				Bedroom:   external.BedroomCount,
				Bathroom:  external.BathroomCount,
				Occupancy: external.Occupancy,
			},
			FeatureImage:           external.FeatureImage,
			IsPetFriendly:          isPetFriendly,
			MinStay:                external.MinStay,
			PropertyName:           external.PropertyName,
			PropertySlug:           propertySlug, // Use the last category slug
			PropertyType:           external.PropertyType,
			PropertyTypeCategoryId: external.PropertyTypeCategory,
			RoomSize:               external.RoomSizeSqft,
		},
		Partner: models.Partner{
			ID:           external.FeedProviderID,
			OwnerID:      external.OwnerID,
			Archived:     external.Archived,
			PropertyType: external.PropertyTypeCategory,
			URL:          external.FeedProviderURL,
		},
	}
}

// Helper function to safely get string values from map
func getStringValue(m map[string]interface{}, key string) string {
	if val, ok := m[key].(string); ok {
		return val
	}
	return ""
}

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
	
	var externalResponse ExternalPropertyResponse
	if err := json.Unmarshal(body, &externalResponse); err != nil {
		logs.Error("Failed to parse property details for %s: %v", propertyID, err)
		return nil, fmt.Errorf("failed to parse property details")
	}
	
	// Transform external response to our model
	propertyItem := transformToPropertyItem(&externalResponse)
	
	return propertyItem, nil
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