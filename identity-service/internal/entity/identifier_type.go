package entity

type IdentifierType string

const (
	IdentifierType_PhoneNumber = IdentifierType("PHONENUMBER")
	IdentifierType_Email       = IdentifierType("EMAIL")
)

func (i IdentifierType) IsValid() bool {
	switch i {
	case IdentifierType_Email, IdentifierType_PhoneNumber:
		return true
	default:
		return false
	}
}
