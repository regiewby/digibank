package user

import (
	"github.com/go-playground/validator/v10"
	"github.com/regiewby/digibank/identity-service/internal/repository"
)

const logTag = "service.user"

type UserServiceImpl struct {
	UserRepository repository.UserRepository
	Validator      *validator.Validate
}

func NewUserService(userRepo repository.UserRepository, v *validator.Validate) *UserServiceImpl {
	return &UserServiceImpl{
		UserRepository: userRepo,
		Validator:      v,
	}
}
