package domain

import (
	"time"

	"gitlab.nzminds.in/avrox-ai/backend/common-utils/dto"
	"gitlab.nzminds.in/avrox-ai/backend/common-utils/errs"
)

type Repository interface {
	GetAll(limit, offset *int) ([]*Key, *errs.AppError)
	GetByID(id string) (*Key, *errs.AppError)
	GetByKey(key string) (*Key, *errs.AppError)
	Create(s *Key) *errs.AppError
	Update(s *Key) *errs.AppError
	Delete(id string) *errs.AppError
}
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

func (r Key) ToDto() dto.Key {
	return dto.Key{
		ID:        r.ID,
		Name:      r.Name,
		Key:       r.Key,
		ValidFrom: r.ValidFrom,
		ValidTo:   r.ValidTo,
		IsActive:  r.IsActive,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
}

func NewApiKeyCreate(s *dto.Key) *Key {
	return &Key{
		ID:        s.ID,
		Name:      s.Name,
		Key:       s.Key,
		ValidFrom: s.ValidFrom,
		ValidTo:   s.ValidTo,
		IsActive:  s.IsActive,
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
	}
}

func NewApiKeyUpdate(s *dto.Key) *Key {
	return &Key{
		ID:        s.ID,
		Name:      s.Name,
		Key:       s.Key,
		ValidFrom: s.ValidFrom,
		ValidTo:   s.ValidTo,
		IsActive:  s.IsActive,
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
	}
}
