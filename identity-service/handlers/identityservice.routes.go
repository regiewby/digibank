package handlers

import "github.com/gin-gonic/gin"

type RouteConfig struct {
	AppEngine *gin.Engine
	*IdentityService
}

func (r *RouteConfig) RegisterRoutes() {
	r.AppEngine.POST("/api/identity/v1/signup", r.Signup)
}
