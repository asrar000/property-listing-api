package routers

import (
	"property-listing-api/controllers"
	beego "github.com/beego/beego/v2/server/web"
)

func init() {
	// API v1 routes
	ns := beego.NewNamespace("/v1",
		beego.NSRouter("/properties", &controllers.PropertyController{}, "get:GetProperties"),
	)
	
	beego.AddNamespace(ns)
	
	// Health check endpoint
	beego.Router("/health", &controllers.PropertyController{}, "get:HealthCheck")
}
