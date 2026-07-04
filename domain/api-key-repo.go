package domain

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.nzminds.in/avrox-ai/backend/common-utils/errs"
)

type apiKeyRepo struct {
	db *pgxpool.Pool
}

func NewKeyRepo(db *pgxpool.Pool) Repository {
	return &apiKeyRepo{db: db}
}

// Create implements Repository.
func (m *apiKeyRepo) Create(s *Key) *errs.AppError {
	panic("unimplemented")
}

// Delete implements Repository.
func (m *apiKeyRepo) Delete(id string) *errs.AppError {
	panic("unimplemented")
}

// GetByID implements Repository.
func (m *apiKeyRepo) GetByID(id string) (*Key, *errs.AppError) {
	panic("unimplemented")
}

// GetByKey implements Repository.
func (m *apiKeyRepo) GetByKey(key string) (*Key, *errs.AppError) {
	panic("unimplemented")
}

// Update implements Repository.
func (m *apiKeyRepo) Update(s *Key) *errs.AppError {
	panic("unimplemented")
}

func (m *apiKeyRepo) GetAll(limit, offset *int) ([]*Key, *errs.AppError) {
	keys := make([]*Key, 0)
	var (
		args                []interface{}
		limitVal, offsetVal int
	)
	where := `WHERE "is_active" = $1`
	args = append(args, true)

	if limit != nil {
		limitVal = *limit
	} else {
		limitVal = 10
	}
	if offset != nil {
		offsetVal = *offset
	} else {
		offsetVal = 0
	}

	query := fmt.Sprintf(`
		SELECT "id", "key", "is_active", "created_at", "updated_at"
		FROM "keys" 
		ORDER BY "id" 
		LIMIT $2 OFFSET $3`, where)

	log.Println("Executing query with limit", limitVal)

	rows, err := m.db.Query(context.Background(), query, args[0], limitVal, offsetVal)
	if err != nil {
		return nil, errs.NewUnexpectedError(err.Error())
	}
	defer rows.Close()

	for rows.Next() {
		var key Key
		err = rows.Scan(&key.ID, &key.Key, &key.IsActive, &key.CreatedAt, &key.UpdatedAt)
		if err != nil {
			return nil, errs.NewUnexpectedError(err.Error())
		}
		keys = append(keys, &key)
	}

	return keys, nil
}
