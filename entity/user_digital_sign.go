package entity

import (
	"errors"
	"log/slog"
	"time"

	"github.com/dev-digitalproject/go-simpp-library/enum"
)

var (
	ErrExpiredDigitalSignAccount  = errors.New("digital signature account is expired")
	ErrRejectedDigitalSignAccount = errors.New("digital signature account is rejected")
	ErrInActiveDigitalSignAccount = errors.New("digital signature account is inactive")
)

type UserDigitalSign struct {
	UserID uint  `json:"user_id" gorm:"not null;"`
	User   *User `json:"user,omitempty" gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`

	ProviderCode string `json:"provider_code" gorm:"not null;type:varchar(20);"`

	Email string `json:"email" gorm:"type:varchar(50);"`

	RegistrationStatus enum.DigitalSignRegistrationStatus `json:"registration_status" gorm:"not null;default:0;"`
	SpecimentStatus    bool                               `json:"speciment_status" gorm:"not null;default:false;"`

	VerificationAt *time.Time `json:"verification_at"`
	RejectedAt     *time.Time `json:"rejected_at"`
	ActiveAt       *time.Time `json:"active_at"`

	Metadata any `json:"metadata" gorm:"type:jsonb;serializer:json;"`

	RejectedReason *string `json:"rejected_reason"`
}

func (u *UserDigitalSign) LogValue() slog.Value {
	return slog.StringValue(u.Email)
}

func (u *UserDigitalSign) IsExpired() bool {
	// TODO: Add ExpiredAt in the database, instead of using ActiveAt + 1 year
	exp := u.ActiveAt.AddDate(1, 0, 0)
	return u.ActiveAt != nil && exp.Before(time.Now())
}

func (u *UserDigitalSign) IsRejected() bool {
	return u.RejectedAt != nil
}

func (u *UserDigitalSign) IsActive() bool {
	return u.ActiveAt != nil
}

func (u *UserDigitalSign) CheckAccountStatus() error {
	if u.IsExpired() {
		return ErrExpiredDigitalSignAccount
	}
	if u.IsRejected() {
		return ErrRejectedDigitalSignAccount
	}
	if !u.IsActive() {
		return ErrInActiveDigitalSignAccount
	}
	return nil
}
