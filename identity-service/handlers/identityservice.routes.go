package handlers

import "github.com/gin-gonic/gin"

type RouteConfig struct {
	AppEngine *gin.Engine
	*IdentityService
}

func (r *RouteConfig) RegisterRoutes() {
	v1 := r.AppEngine.Group("/api/identity/v1")
	v1.POST("/signup", r.Signup)
	v1.POST("/otp", r.RequestOTP)
	v1.POST("/otp/verify", r.VerifyOTP)
	v1.POST("/pin", r.CreatePIN)
	v1.POST("/login-mfa", r.LoginMFA)
	v1.POST("/device", r.BindDevice)
}
