package model

import "github.com/regiewby/digibank/identity-service/internal/entity"

type SignupRequest struct {
	Type       entity.IdentifierType `json:"type" validate:"required"`
	Identifier string                `json:"identifier" validate:"required"`
}

type RequestOTPRequest struct {
	Type       entity.IdentifierType `json:"type" validate:"required"`
	Identifier string                `json:"identifier" validate:"required"`
	Purpose    entity.OTPPurpose     `json:"purpose" validate:"omitempty"`
}

type RequestOTPResponse struct {
	ChallengeID string `json:"challenge_id"`
	ExpiresIn   int64  `json:"expires_in"`
}

type VerifyOTPRequest struct {
	ChallengeID string `json:"challenge_id" validate:"required"`
	Code        string `json:"code" validate:"required,len=6,numeric"`
}

type AuthSessionResponse struct {
	SessionID    string `json:"session_id"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	HasPIN       bool   `json:"has_pin"`
}

type CreatePINRequest struct {
	SessionID string `json:"session_id,omitempty"`
	PIN       string `json:"pin" validate:"required,len=6,numeric"`
}

type LoginMFARequest struct {
	SessionID string `json:"session_id,omitempty"`
	PIN       string `json:"pin" validate:"required,len=6,numeric"`
}

type BindDeviceRequest struct {
	SessionID  string            `json:"session_id,omitempty"`
	DeviceID   string            `json:"device_id" validate:"required"`
	DeviceName string            `json:"device_name,omitempty"`
	DeviceType entity.DeviceType `json:"device_type" validate:"required"`
	OSVersion  string            `json:"os_version,omitempty"`
	AppVersion string            `json:"app_version,omitempty"`
	PushToken  string            `json:"push_token,omitempty"`
}

type BindDeviceResponse struct {
	DeviceID   string            `json:"device_id"`
	DeviceName string            `json:"device_name,omitempty"`
	DeviceType entity.DeviceType `json:"device_type"`
	IsTrusted  bool              `json:"is_trusted"`
}

type GenericResponse struct {
	Success bool `json:"success"`
}
