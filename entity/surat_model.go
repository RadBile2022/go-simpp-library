package entity

import (
	"time"

	"github.com/dev-digitalproject/go-simpp-library/enum"
	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/utils/convert"
)

type SuratDigitalSign struct {
	ProviderCode         string         `json:"provider_code" gorm:"not null;type:varchar(20);index;"`
	ProviderIdentifierID string         `json:"provider_identifier_id" gorm:"not null;type:varchar(50);index;"`
	ProviderMemo         map[string]any `json:"-" gorm:"type:jsonb;serializer:json;"`

	ActorID      uint   `json:"actor_id" gorm:"not null;index;"`
	ActorAccount string `json:"actor_account" gorm:"not null;type:varchar(50);index;"`

	DocPassword    *string    `json:"-" gorm:"type:varchar(255);"`
	DocExpiredAt   *time.Time `json:"doc_expired_at"`
	DocHasEmeterai bool       `json:"doc_has_emeterai" gorm:"not null;default:false;"`

	FileDocSigned     *string `json:"file_doc_signed" gorm:"type:varchar(100);"`
	FileDocSignedSize int64   `json:"file_doc_signed_size"`

	Status        enum.SuratDigitalSignStatus `json:"status" gorm:"type:varchar(10);index;"`
	ExpiredReason *string                     `json:"expired_reason" gorm:"type:varchar(100);"`

	SentAt    *time.Time `json:"sent_at,omitempty"`
	ExpiredAt *time.Time `json:"expired_at,omitempty"`
	SignedAt  *time.Time `json:"signed_at,omitempty"`

	DocumentCode      enum.DocumentTypeCode    `json:"-" gorm:"-"`
	SignerCoordinates []*SuratSignerCoordinate `json:"-" gorm:"-"`
	FileDoc           []byte                   `json:"-" gorm:"-"`
}

func (d *SuratDigitalSign) IsSent() bool {
	if d.Status == enum.SuratDigitalSignStatusSent {
		return true
	}
	if d.SentAt != nil {
		d.Status = enum.SuratDigitalSignStatusSent
		return true
	}
	return false
}

func (d *SuratDigitalSign) IsProcessing() bool {
	if d.Status == enum.SuratDigitalSignStatusProcessing {
		return true
	}
	if d.SentAt != nil && d.SignedAt == nil {
		d.Status = enum.SuratDigitalSignStatusProcessing
		return true
	}
	return false
}

func (d *SuratDigitalSign) IsSigned() bool {
	if d.Status == enum.SuratDigitalSignStatusSigned {
		return true
	}
	if d.SignedAt != nil {
		d.Status = enum.SuratDigitalSignStatusSigned
		return true
	}
	return false
}

func (d *SuratDigitalSign) IsExpired() bool {
	if d.Status == enum.SuratDigitalSignStatusExpired {
		return true
	}
	if d.ExpiredAt != nil {
		d.Status = enum.SuratDigitalSignStatusExpired
		return true
	}
	if d.DocExpiredAt != nil && d.DocExpiredAt.Before(time.Now()) {
		d.ExpiredNow("Expired due to document expiration time reached")
		return true
	}
	return false
}

func (d *SuratDigitalSign) ExpiredNow(reason string) {
	d.Status = enum.SuratDigitalSignStatusExpired
	d.ProviderMemo = nil
	d.ExpiredAt = convert.ToPointer(time.Now())
	if reason == "" {
		reason = "Expired by system"
	}
	d.ExpiredReason = convert.PointerStr(reason)
}

type SuratAgreement struct {
	DocumentID uint `json:"-" gorm:"-"`

	UserID       uint          `json:"user_id" gorm:"not null;index;"` // user (parties, agreement)
	UserName     string        `json:"user_name"`
	UserType     enum.UserType `json:"user_type" gorm:"not null;type:varchar(10);"`
	UserRole     enum.UserRole `json:"user_role" gorm:"not null;type:varchar(10);"`
	UserPosition string        `json:"user_position"`

	Action   *enum.AgreementAction `json:"action"` // action
	ActionAt *time.Time            `json:"action_at"`

	Comment *string `json:"comment" gorm:"type:text"` // comment
}

func (s *SuratAgreement) HasAction() bool {
	return s.Action != nil && s.ActionAt != nil
}

func (s *SuratAgreement) IsSubmit() bool {
	return s.HasAction() && *s.Action == enum.AgreementActionSubmit
}

func (s *SuratAgreement) IsApproved() bool {
	return s.HasAction() && *s.Action == enum.AgreementActionApprove
}

func (s *SuratAgreement) IsRejected() bool {
	return s.HasAction() && *s.Action == enum.AgreementActionReject
}

func (s *SuratAgreement) IsApprover() bool {
	return s.UserRole == enum.UserRoleApprover
}

type SuratSignerCoordinate struct {
	UserID uint `json:"user_id"`

	SignPosition

	Order int `json:"order"`

	// (optional)
	//
	// UserEmail is not stored in the database, but it is used to store the email of the user who signed the document
	// It is used to get the email of the user who signed the document from the database
	UserEmail string `json:"-" gorm:"-"`
	UserName  string `json:"-" gorm:"-"`
}

type SuratSignerParticipant struct {
	UserID    uint         `json:"user_id" validate:"required"`
	Name      string       `json:"name" validate:"required;max=200"`
	SignAs    string       `json:"sign_as" validate:"required"`
	Position  string       `json:"position" validate:"required"`
	SignAtPos SignPosition `json:"sign_at_pos" validate:"required"`
}

type SignPosition struct {
	Page string `json:"page" validate:"required"`
	Llx  string `json:"llx" validate:"required"`
	Lly  string `json:"lly" validate:"required"`
	Urx  string `json:"urx" validate:"required"`
	Ury  string `json:"ury" validate:"required"`
}

type UpdateAgreementPayload[T comparable] struct {
	OTP OTP

	Document T

	Action  enum.AgreementAction
	Comment string

	Response *UpdateAgreementResponse[T]
}

type UpdateAgreementResponse[T comparable] struct {
	Document T

	ProviderCode string
	ProviderMemo map[string]any

	SignStatus enum.SuratDigitalSignStatus
}
