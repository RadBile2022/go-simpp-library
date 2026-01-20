package auth_event

import (
	"slices"

	"github.com/dev-digitalproject/go-simpp-library/entity"
)

type AuthEvent string

const (
	UserUpdated AuthEvent = "user.updated"
)

type AuthEventPayload struct {
	Event         string        `json:"event"`
	Data          entity.User   `json:"data"`
	Metadata      EventMetadata `json:"metadata"`
	UpdatedFields []string      `json:"updated_fields,omitempty"`
	Timestamp     int64         `json:"timestamp"`
}

func (p AuthEventPayload) GetEventType() AuthEvent {
	return AuthEvent(p.Event)
}

func (p AuthEventPayload) ContainsField(field string) bool {
	if len(p.UpdatedFields) == 0 {
		return false
	}
	return slices.Contains(p.UpdatedFields, field)
}

type EventMetadata struct {
	Service string `json:"service"`
	Version string `json:"version"`
}
