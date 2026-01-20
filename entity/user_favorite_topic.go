package entity

import "github.com/dev-digitalproject/go-simpp-library/enum"

type UserFavoriteTopic struct {
	UserID uint `json:"user_id" gorm:"not null;"`

	TopicID   string                     `json:"topic_id" gorm:"index;not null;unique;"`
	TopicType enum.UserFavoriteTopicType `json:"topic_type" gorm:"index;not null;"`

	Order int `json:"order" gorm:"index;not null;default:1;"`
}
