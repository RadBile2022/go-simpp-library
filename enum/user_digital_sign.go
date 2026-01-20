package enum

type DigitalSignRegistrationStatus int

const (
	DigitalSignUnRegistered DigitalSignRegistrationStatus = iota
	DigitalSignPendingVerification
	DigitalSignNeedVerification
	DigitalSignRejected
	DigitalSignActive
)
