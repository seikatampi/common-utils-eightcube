package databaseClient

import (
	"context"
	"database/sql"

	"gitlab.nzminds.in/avrox-ai/backend/common-utils/errs"
)

type UserDetails struct {
	ID           string         `json:"id"`
	Name         sql.NullString `json:"name"`
	AddressLine  sql.NullString `json:"address_line"`
	City         sql.NullString `json:"city"`
	State        sql.NullString `json:"state"`
	PostalCode   sql.NullString `json:"postal_code"`
	Country      sql.NullString `json:"country"`
	Gender       sql.NullString `json:"gender"`
	DateOfBirth  sql.NullTime   `json:"date_of_birth"`
	RoleName     sql.NullString `json:"role_name"`
	EmailAddress sql.NullString `json:"email_address"`
	CountryCode  sql.NullString `json:"country_code"`
	PhoneNumber  sql.NullString `json:"phone_number"`
	ValidUpto    sql.NullTime   `json:"valid_upto"`
	IsVerified   sql.NullBool   `json:"is_verified"`
	IsSubscribed sql.NullBool   `json:"is_subscribed"`
}

func GetUserDetails(ctx context.Context, identifier string) (*UserDetails, *errs.AppError) {
	var userDetails UserDetails
	a, _ := GetDatabaseClient()
	r := a.GetPool()
	query := `
		SELECT 
			u.id::text,
			concat(first_name, ' ', middle_name, ' ', last_name) AS name_,
			addressline,
			city,
			state,
			postalcode,
			country,
			gender,
			date_of_birth,
			ur."name",
			email_address,
			country_code,
			phone_number,
			valid_upto,
			is_verified,
			is_subscribed
		FROM users u
		INNER JOIN user_roles ur ON ur.id = u.user_role_id
		WHERE u.is_active = true 
		AND ur.is_active = true 
		AND u.is_deleted = false 
		AND ur.is_deleted = false
		AND (u.id::text = $1 OR u.email_address = $1)`

	err := r.QueryRow(ctx, query, identifier).Scan(
		&userDetails.ID,
		&userDetails.Name,
		&userDetails.AddressLine,
		&userDetails.City,
		&userDetails.State,
		&userDetails.PostalCode,
		&userDetails.Country,
		&userDetails.Gender,
		&userDetails.DateOfBirth,
		&userDetails.RoleName,
		&userDetails.EmailAddress,
		&userDetails.CountryCode,
		&userDetails.PhoneNumber,
		&userDetails.ValidUpto,
		&userDetails.IsVerified,
		&userDetails.IsSubscribed,
	)
	if err != nil {
		return nil, &errs.AppError{Message: "Failed to retrieve user details"}
	}

	return &userDetails, nil
}
