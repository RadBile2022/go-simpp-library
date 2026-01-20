package enum

type OTPRecipientType string

const (
	RecipientTypeEmail OTPRecipientType = "email"
	RecipientTypePhone OTPRecipientType = "phone"
)
