package handlers

import (
	"github.com/go-playground/validator/v10"
	"github.com/regiewby/digibank/identity-service/internal/service"
)

const logTag = "handlers"

type IdentityService struct {
	Validator   *validator.Validate
	UserService service.IAuthService
}

func NewIdentityService(v *validator.Validate, userService service.IAuthService) *IdentityService {
	if v == nil {
		v = validator.New()
	}
	return &IdentityService{
		Validator:   v,
		UserService: userService,
	}
}
