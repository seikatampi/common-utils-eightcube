package middleware

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/gorilla/mux"
	"gitlab.nzminds.in/avrox-ai/backend/common-utils/errs"
	"gitlab.nzminds.in/avrox-ai/backend/common-utils/logger"
	"go.uber.org/zap"
)

var Secret string
var SecretKey []byte

const (
	claimsContextKey contextKey = "claims"
)

type User struct {
	Role      string `json:"role"`
	UserName  string `json:"username"`
	AuthToken string `json:"authToken"`
	Jwt       string `json:"jwt"`
}

type Claims struct {
	ID       string `json:"id" db:"id" gorm:"column:id;primary_key;type:uuid"`
	Name     string `json:"name" db:"name" gorm:"varchar(255);column:name;not null;"`
	Email    string `json:"email" db:"email" gorm:"varchar(255);column:email;not null;unique;"`
	RoleName string `json:"role_name" db:"role_name" gorm:"varchar(255);column:role_id;not null;"`
	jwt.StandardClaims
}

//func GetJWT(ID string, fullname string, UserRole string, Email string, secret string) (*string, error) {

func GetJWT(ID string, fullname string, Email string, userRole string, secret string) (*string, *errs.AppError) {
	claims := &Claims{
		ID:       ID,
		RoleName: userRole,
		Name:     fullname,
		Email:    Email,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().AddDate(0, 0, 1).Unix(),
			IssuedAt:  time.Now().Unix(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, JwtErr := token.SignedString([]byte(secret))
	if JwtErr != nil {
		return nil, &errs.AppError{Message: "Error generating JWT "}
	}
	return &tokenString, nil
}

func AuthMiddleware(excludedEndpoints []map[string][]string, secretJwtKey string) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log.Println("AuthMiddleware triggered")
			jwtRequired, ok := r.Context().Value("jwtRequired").(bool)
			if !ok || jwtRequired {
				requestPath := r.URL.Path
				requestMethod := r.Method
				for _, path := range excludedEndpoints {
					for ep, methods := range path {
						normalizedPath := ep
						if normalizedPath == requestPath {
							logger.Info(fmt.Sprintf(`%v = %v`, normalizedPath, requestPath), zap.String(">> Checking Path", ""))
							for _, method := range methods {
								if requestMethod == method {
									logger.Info(fmt.Sprintf(`%v = %v`, requestMethod, method), zap.String(" >> checking method", ""))
									// Proceed without JWT check for excluded endpoints
									next.ServeHTTP(w, r)
									return
								}
							}
						}
					}
				}
				tokenString := r.Header.Get("Authorization")
				tokenString = strings.Replace(tokenString, "Bearer ", "", 1)
				if tokenString == "" {
					http.Error(w, "Authorization header is required", http.StatusUnauthorized)
					return
				}
				SecretKey := []byte(secretJwtKey)
				token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
					if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
						return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
					}
					return SecretKey, nil
				})
				if err != nil {
					http.Error(w, "Invalid token", http.StatusUnauthorized)
					return
				}
				if !token.Valid {
					http.Error(w, "Invalid token", http.StatusUnauthorized)
					return
				}
				claims, ok := token.Claims.(jwt.MapClaims)
				if !ok || !token.Valid {
					http.Error(w, "Invalid token claims", http.StatusUnauthorized)
					return
				}
				ctx := context.WithValue(r.Context(), claimsContextKey, claims)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func GetClaims(r *http.Request) (*Claims, *errs.AppError) {
	claims, ok := r.Context().Value(claimsContextKey).(jwt.MapClaims)

	if !ok {
		return nil, errs.NewUnexpectedError("no claims found in context or claims are not of expected type")
	}

	return &Claims{
		ID:       claims["id"].(string),
		Name:     claims["name"].(string),
		Email:    claims["email"].(string),
		RoleName: claims["role_name"].(string),
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: int64(claims["exp"].(float64)),
			IssuedAt:  int64(claims["iat"].(float64)),
		},
	}, nil
}

// GetRefreshToken generates a new JWT refresh token if the provided token is valid and matches the given user ID.
func GetRefreshToken(tokenString string, id string, secretJwtKey string) (*string, error) {
	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid JWT format")
	}
	claims := &Claims{}

	claimsData, err := base64.RawURLEncoding.DecodeString(parts[1])

	if err != nil {
		return nil, fmt.Errorf("failed to decode JWT claims: %v", err)
	}

	if err := json.Unmarshal(claimsData, &claims); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JWT claims: %v", err)
	}
	if id != claims.ID {
		return nil, fmt.Errorf("user id does not match with token id")
	}
	newToken, AppErr := GetJWT(claims.ID, claims.Name, claims.RoleName, claims.Email, secretJwtKey)

	if AppErr != nil {
		return nil, fmt.Errorf(AppErr.Message)
	}
	return newToken, nil
}
