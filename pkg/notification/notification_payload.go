package notification

import (
	"time"

	"github.com/google/uuid"
)

type NotificationType string

const (
	NotifTypeDocument NotificationType = "claim" // force to claim for backward compatibility
	NotifTypeClaim    NotificationType = "claim"
)

type NotifDocumentEvent string

const (
	NotifDocumentEventSubmitted NotifDocumentEvent = "submitted"
	NotifDocumentEventApproved  NotifDocumentEvent = "approved"
	NotifDocumentEventRejected  NotifDocumentEvent = "rejected"
	NotifDocumentEventDone      NotifDocumentEvent = "done"
	NotifDocumentEventDeleted   NotifDocumentEvent = "deleted"
)

type DocumentType string

const (
	DocumentTypeClaimRequest       DocumentType = "claim_request"
	DocumentTypeBAKesepakatanClaim DocumentType = "ba_kesepakatan_claim"
	DocumentTypeBAKesepakatanPA    DocumentType = "ba_kesepakatan_pa"
	DocumentTypePriceAdjustment    DocumentType = "price_adjustment"
)

type NotificationDocumentPayload struct {
	Event        NotifDocumentEvent `json:"event"`
	DocumentID   string             `json:"document_id"`
	DocumentName string             `json:"document_name"`
	DocumentType DocumentType       `json:"document_type"`
	Comment      string             `json:"comment"`
	IsAmendment  bool               `json:"is_amendment"`
	MakerID      uint               `json:"maker_id"`
	MakerName    string             `json:"maker_name"`
	ActorID      uint               `json:"actor_id"`
	ActorName    string             `json:"actor_name"`
	Date         time.Time          `json:"date"`
}

type NotifClaimEvent string

const (
	NotifClaimEventUserSubmitted     NotifClaimEvent = "user_submitted"
	NotifClaimEventProviderSubmitted NotifClaimEvent = "provider_submitted"
	NotifClaimEventUserFinalized     NotifClaimEvent = "user_finalized"
	NotifClaimEventProviderFinalized NotifClaimEvent = "provider_finalized"
	NotifClaimEventReviewerSubmitted NotifClaimEvent = "reviewer_submitted"
	NotifClaimEventReviewerFinalized NotifClaimEvent = "reviewer_finalized"
	NotifClaimEventRejected          NotifClaimEvent = "rejected"
	NotifClaimEventApproved          NotifClaimEvent = "approved"
	NotifClaimEventDone              NotifClaimEvent = "done"
)

type NotificationClaimPayload struct {
	Event              NotifClaimEvent `json:"event"`
	DocumentType       DocumentType    `json:"document_type"`
	ClaimRequestID     uuid.UUID       `json:"claim_request_id"`
	ProjectID          uuid.UUID       `json:"project_id"`
	ProjectName        string          `json:"project_name"`
	Comment            string          `json:"comment"`
	MakerID            *uint           `json:"maker_id"`
	MakerName          string          `json:"maker_name"`
	ActorID            uint            `json:"actor_id"`
	ActorName          string          `json:"actor_name"`
	ActorInstituteName string          `json:"actor_institute_name"`
	Date               time.Time       `json:"date"`
}

type NotifPAEvent string

const (
	NotifPAEventUserAcknowledged NotifPAEvent = "user.acknowledged"
	NotifPAEventUserSubmitted    NotifPAEvent = "user.submitted"
	NotifPAEventUserReviewed     NotifPAEvent = "user.reviewed"
	NotifPAEventUserFinalized    NotifPAEvent = "user.finalized"
	NotifPAEventUserApproved     NotifPAEvent = "user.approved"
	NotifPAEventUserRejected     NotifPAEvent = "user.rejected"

	NotifPAEventProviderDrafted   NotifPAEvent = "provider.drafted"
	NotifPAEventProviderSubmitted NotifPAEvent = "provider.submitted"
	NotifPAEventProviderSatisfied NotifPAEvent = "provider.satisfied"
)

type NotificationPriceAdjustmentPayload struct {
	Event NotifPAEvent `json:"event"`

	DocumentType DocumentType `json:"document_type"`
	DocumentID   uuid.UUID    `json:"document_id"`
	DocumentName string       `json:"document_name"`

	ActorID            uint   `json:"actor_id"`
	ActorName          string `json:"actor_name"`
	ActorInstituteName string `json:"actor_institute_name"`

	Date time.Time `json:"date"`
}
