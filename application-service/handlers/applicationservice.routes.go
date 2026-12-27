package handlers

import "github.com/gin-gonic/gin"

type RouteConfig struct {
	AppEngine *gin.Engine
	*ApplicationService
}

func (r *RouteConfig) RegisterRoutes() {
	v1 := r.AppEngine.Group("/api/v1/applications")
	{
		v1.POST("", r.CreateApplication)
		v1.GET("/current", r.GetCurrentApplication)
		v1.GET("/:id", r.GetApplication)
		v1.PUT("/:id/applicant", r.UpsertApplicant)
		v1.PUT("/:id/addresses", r.UpsertAddresses)
		v1.PUT("/:id/financial-profile", r.UpsertFinancialProfile)
		v1.PUT("/:id/beneficial-owners", r.UpsertBeneficialOwners)
		v1.POST("/:id/kyc-checks", r.CreateKYCCheck)
		v1.POST("/:id/submit", r.SubmitApplication)
	}
}
