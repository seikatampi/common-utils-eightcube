package dto

import (
	"time"

	"github.com/jinzhu/gorm"
	uuid "github.com/satori/go.uuid"
)

type Key struct {
	ID        string     `json:"id" db:"id" gorm:"column:id;primary_key;type:uuid"`
	Name      string     `json:"name" db:"name" gorm:"varchar(255);column:name;not null;"`
	Key       string     `json:"key" db:"key" gorm:"varchar(255);column:key;not null;unique;"`
	ValidFrom *time.Time `json:"valid_from" db:"valid_from" gorm:"column:valid_from;"`
	ValidTo   *time.Time `json:"valid_to" db:"valid_to" gorm:"column:valid_to;"`
	IsActive  bool       `json:"is_active" db:"is_active" gorm:"column:is_active;not null;default:true"`
	CreatedAt time.Time  `json:"created_at" db:"created_at" gorm:"column:created_at"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at" gorm:"column:updated_at"`
}

func (Key) TableName() string {
	return "apikey"
}

func (s *Key) BeforeCreate(scope *gorm.Scope) {
	uuid := uuid.NewV4()
	scope.SetColumn("ID", uuid.String())
}
