package controllers

import (
	"property-listing-api/models"
	"property-listing-api/services"
	"property-listing-api/utils"
	beego "github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/core/logs"
)

// PropertyController handles property listing requests
type PropertyController struct {
	beego.Controller
}

// GetProperties handles GET /v1/properties
func (c *PropertyController) GetProperties() {
	// Get API key from config
	expectedAPIKey, _ := beego.AppConfig.String("api_key")
	if expectedAPIKey == "" {
		expectedAPIKey = "63f4945d921d599f27ae4fdf5bada3f1"
	}
	
	// Extract parameters
	apiKey := c.Ctx.Input.Header("x-api-key")
	location := c.GetString("location")
	items := c.GetString("items")
	
	logs.Info("Received request - Location: %s, Items: %s", location, items)
	
	// Validate request
	if err := utils.ValidatePropertyRequest(location, items, apiKey, expectedAPIKey); err != nil {
		logs.Warning("Validation failed: %v", err)
		c.sendError(400, err.Error())
		return
	}
	
	// Sanitize location
	location = utils.SanitizeLocation(location)
	
	// Fetch properties
	propertyService := &services.PropertyService{}
	response, err := propertyService.GetPropertiesByLocation(location)
	if err != nil {
		logs.Error("Failed to fetch properties: %v", err)
		c.sendError(502, err.Error())
		return
	}
	
	// Send success response
	c.Data["json"] = response
	c.ServeJSON()
	logs.Info("Successfully returned %d properties", len(response.Items))
}

// HealthCheck handles GET /health
func (c *PropertyController) HealthCheck() {
	c.Data["json"] = map[string]string{
		"status": "healthy",
		"service": "property-listing-api",
	}
	c.ServeJSON()
}

// sendError sends a JSON error response
func (c *PropertyController) sendError(statusCode int, message string) {
	c.Ctx.ResponseWriter.WriteHeader(statusCode)
	c.Data["json"] = models.ErrorResponse{Error: message}
	c.ServeJSON()
}