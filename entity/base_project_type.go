package entity

import (
	"time"

	"gorm.io/gorm"
)

type ProjectType struct {
	BaseModelLegacy
	//ID        uint           `gorm:"primarykey" json:"id"`
	//CreatedAt time.Time      `json:"created_at"`
	//UpdatedAt time.Time      `json:"updated_at"`
	//DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`
	Name string `json:"name" gorm:"type:varchar(50)"`
	Type string `json:"type" gorm:"type:varchar(50)"`
}

type BaseModelLegacy struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}
