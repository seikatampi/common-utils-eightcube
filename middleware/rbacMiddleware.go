package middleware

import (
	"net/http"

	databaseClient "gitlab.nzminds.in/avrox-ai/backend/common-utils/databaseclient/dbConn"
	"gitlab.nzminds.in/avrox-ai/backend/common-utils/logger"
	"go.uber.org/zap"
)

func RBACMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		claims, err := GetClaims(r)
		if err != nil {
			logger.Error("User role not authorized!", zap.Error(err.AsError()))
			return
		}
		userRole := claims.RoleName // Extract role from token/session
		endpoint := r.URL.Path
		method := r.Method
		// Check permission in the database
		canAccess, errAccess := databaseClient.CanAccess(endpoint, userRole, method)
		if errAccess != nil || !canAccess {
			w.Header().Add("Content-Type", "application/json")
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Set("Access-Control-Allow-Method", "Content-Type")
			w.WriteHeader(200)
			w.Write([]byte(`{"error":true,"message":"User Not Authorized!","location":"RBAC authentication system"}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}
