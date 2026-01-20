package entity

import "github.com/google/uuid"

type Institute struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	ParentID string    `json:"-"`
}

type InstituteIDs struct {
	IDs []string `json:"ids"`
}
