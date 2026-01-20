package entity

import (
	"github.com/dev-digitalproject/go-simpp-library/enum"
	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/handling"
)

type OTP struct {
	RecipientType enum.OTPRecipientType `json:"recipient_type"`
	Recipient     string                `json:"recipient"`
	Code          string                `json:"otp_code"`
}

func (o *OTP) ValidateUser(user *User) error {
	valid := false

	switch o.RecipientType {
	case enum.RecipientTypeEmail:
		valid = user.Email == o.Recipient
	case enum.RecipientTypePhone:
		valid = user.Phone == o.Recipient
	}

	if !valid {
		return handling.NewHttpError400(nil, "Alamat penerima OTP tidak sesuai dengan akun pengguna", handling.ERR_VALIDATION_ERROR)
	}

	return nil
}
