package model

import "github.com/regiewby/digibank/identity-service/internal/entity"

type SignupRequest struct {
	Type       entity.IdentifierType `json:"type" validate:"required"`
	Identifier string                `json:"identifier" validate:"required"`
}

type GenericResponse struct {
	Success bool `json:"success"`
}
