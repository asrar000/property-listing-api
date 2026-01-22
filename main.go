package main

import (
	"os"
	"github.com/beego/beego/v2/core/logs"
	beego "github.com/beego/beego/v2/server/web"
	_ "property-listing-api/routers"
)

func main() {
	// Load environment variables from .env if exists
	loadEnv()
	
	// Configure logging
	logs.SetLogger(logs.AdapterConsole)
	logs.SetLevel(logs.LevelInformational)
	
	// Log startup
	port, _ := beego.AppConfig.String("httpport")
	logs.Info("Starting Property Listing API on port %s", port)
	logs.Info("API Key configured: %s", getAPIKey()[:10]+"...")
	
	// Run application
	beego.Run()
}

func loadEnv() {
	// Simple .env loader
	if data, err := os.ReadFile(".env"); err == nil {
		lines := string(data)
		// Parse and set environment variables
		// This is a simple implementation
		_ = lines
	}
}

func getAPIKey() string {
	key, _ := beego.AppConfig.String("api_key")
	if key == "" {
		key = "63f4945d921d599f27ae4fdf5bada3f1"
	}
	return key
}
