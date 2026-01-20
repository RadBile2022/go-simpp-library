package enum

type SuratDigitalSignStatus string

const SuratDigitalSignStatusSent, SuratDigitalSignStatusProcessing, SuratDigitalSignStatusExpired, SuratDigitalSignStatusSigned SuratDigitalSignStatus = "sent", "processing", "expired", "signed"

type DocumentTypeCode string

const (
	DocumentTypeCodeBAKesepakatanClaim DocumentTypeCode = "BKC"
	DocumentTypeCodeBAKesepakatanPA    DocumentTypeCode = "BKPA"
)
