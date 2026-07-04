package databaseClient

import (
	"context"
	"database/sql"
	"log"

	"gitlab.nzminds.in/avrox-ai/backend/common-utils/logger"
)

type RBAC_APIs struct {
	Method    string `json:"method"`
	Endpoint  string `json:"endpoints"`
	CanAccess bool   `json:"can_access"`
}

var MapRBAC map[string][]RBAC_APIs

func CreateRBACMap() {
	MapRBAC = make(map[string][]RBAC_APIs)

	// Fill data into mapRBAC
	query := `SELECT 
				    r."name" AS key,
				    e.http_method AS method,  
				    e.endpoint_url AS endpoints,  
				    COALESCE(p.can_access, FALSE) AS can_access  
				FROM 
				    user_roles r
				LEFT JOIN 
				    permissions p ON r.id = p.role_id
				LEFT JOIN 
				    api_endpoints e ON p.api_id = e.id
				ORDER BY 
				    r."name", e.endpoint_url, e.http_method;
`

	// Use query to fetch data and populate mapRBAC
	client, _ := GetDatabaseClient()
	pool := client.GetPool()
	ctx := context.Background()
	rows, err := pool.Query(ctx, query)

	if err != nil {
		logger.Error("database query failed")
	}

	for rows.Next() {
		var key string
		var Methods, EndPoints, UserRole sql.NullString
		var CanAccess sql.NullBool
		var value RBAC_APIs
		if err := rows.Scan(&UserRole, &Methods, &EndPoints, &CanAccess); err != nil {
			log.Println("Failed to scan row:", err)
			continue
		}
		value.Method = Methods.String
		value.Endpoint = EndPoints.String
		value.CanAccess = CanAccess.Bool
		key = UserRole.String

		if key != "" {
			MapRBAC[key] = append(MapRBAC[key], value)
		}
	}

	if err := rows.Err(); err != nil {
		log.Println("Row iteration failed:", err)
	}
}

func CanAccess(apiEndpoint, userRole, method string) (bool, error) {
	CreateRBACMap()
	apis, found := MapRBAC[userRole]
	if !found {
		return false, nil // User role not found in the map
	}

	for _, api := range apis {
		if api.Endpoint == apiEndpoint && api.Method == method {
			return api.CanAccess, nil
		}
	}

	return false, nil // API endpoint and method not found for the user role
}
