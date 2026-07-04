package utility

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rc4"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"unicode"

	"github.com/jinzhu/gorm"
	"gitlab.nzminds.in/avrox-ai/backend/common-utils/errs"
	"gitlab.nzminds.in/avrox-ai/backend/common-utils/logger"
	"go.uber.org/zap"
)

func Encryption(data, key []byte) (string, error) {
	// Check the key length
	if len(key) != 32 {
		return "", fmt.Errorf("invalid key length: must be 32 bytes for AES-256")
	}

	// Create a new AES cipher block
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to decode : %v", err)
	}

	// Prepare the ciphertext array
	ciphertext := make([]byte, aes.BlockSize+len(data))
	iv := ciphertext[:aes.BlockSize]

	// Read the initialization vector (IV)
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", fmt.Errorf("error in read crypto secure number")
	}
	// Encrypt the data using CFB mode
	stream := cipher.NewCFBEncrypter(block, iv)
	stream.XORKeyStream(ciphertext[aes.BlockSize:], data)

	// Encode the ciphertext to base64
	encodedCiphertext := base64.URLEncoding.EncodeToString(ciphertext)
	return encodedCiphertext, nil
}

func Decrypt(ciphertext string, key []byte) ([]byte, error) {

	if len(key) != 32 {
		return nil, fmt.Errorf("invalid key length: must be 32 bytes for AES-256")
	}
	ciphertextBytes, err := base64.URLEncoding.DecodeString(ciphertext)
	if err != nil {
		return nil, fmt.Errorf("failed to decode : %v", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to decode IV: %v", err)
	}

	if len(ciphertextBytes) < aes.BlockSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	iv := ciphertextBytes[:aes.BlockSize]
	ciphertextBytes = ciphertextBytes[aes.BlockSize:]
	stream := cipher.NewCFBDecrypter(block, iv)
	stream.XORKeyStream(ciphertextBytes, ciphertextBytes)
	return ciphertextBytes, nil
}

func PasswordValidator(password string) *errs.AppError {
	var (
		hasMinLen  = false
		hasUpper   = false
		hasLower   = false
		hasNumber  = false
		hasSpecial = false
	)
	if len(password) >= 8 {
		hasMinLen = true
	}
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}
	if hasMinLen && hasUpper && hasLower && hasNumber && hasSpecial {
		return nil
	} else {
		return errs.NewValidationError("password do not match the criteria of at least one upper case, one lower case, one number, one special character and minimum of 8 characters.")
	}
}

func GenerateOTP() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	otp := fmt.Sprintf("%06d", n.Int64())
	return otp, nil
}

func EncryptPIIInfo(key []byte, plaintext string) []byte {
	cipher, err := rc4.NewCipher(key)
	if err != nil {
		logger.Error(err.Error())
	}
	encrypted := make([]byte, len(plaintext))
	cipher.XORKeyStream(encrypted, []byte(plaintext))
	return encrypted
}

func DecryptPIIInfo(key []byte, ciphertext []byte) string {
	cipher, err := rc4.NewCipher(key)
	if err != nil {
		logger.Error(err.Error())
	}
	decrypted := make([]byte, len(ciphertext))
	cipher.XORKeyStream(decrypted, ciphertext)
	return string(decrypted)
}

func DecodeRequestBody[T any](r *http.Request) (T, *errs.AppError) {
	var request T
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		logger.Error("Error while decoding request body")
		return request, &errs.AppError{
			Message: "Invalid request payload",
			Code:    http.StatusBadRequest,
		}
	}
	return request, nil
}

// ParseStringQueryParam retrieves and trims a string query parameter.
func ParseStringQueryParam(params url.Values, key string) string {
	value := strings.TrimSpace(params.Get(key))
	if IsBlank(value) {
		return ""
	}
	return value
}

// ParseBoolQueryParam retrieves a boolean query parameter and returns it along with an error if the conversion fails.
func ParseBoolQueryParam(params url.Values, key string) (bool, error) {
	value := strings.TrimSpace(params.Get(key))
	if IsBlank(value) {
		return false, nil
	}
	return strconv.ParseBool(value)
}

// ParseIntQueryParam retrieves an integer query parameter and returns it along with an error if the conversion fails.
func ParseIntQueryParam(params url.Values, key string) (int, error) {
	value := strings.TrimSpace(params.Get(key))
	if IsBlank(value) {
		return 0, nil
	}
	return strconv.Atoi(value)
}

// IsBlank checks if a string is empty or consists solely of whitespace.
func IsBlank(value string) bool {
	return len(strings.TrimSpace(value)) == 0
}

// ApplyPagination applies pagination to a Gorm DB query by setting the limit and offset.
func ApplyPagination(query *gorm.DB, limit, offset int) *gorm.DB {
	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}
	return query
}

func ApplySorting(query *gorm.DB, order string) *gorm.DB {
	if order != "" {
		return query.Order(order)
	}
	return query.Order("usc.created_date DESC")
}

func getEncryptionKeyFromEnv() (string, error) {
	value := os.Getenv("ENCRYPTION_KEY")
	if value == "" {
		logger.Error("encryption key is empty")
		return "", errors.New("encryption key is empty")
	}
	return value, nil
}

// deriveKey derives a 32-byte key from the input key using SHA-256.
func deriveKey(key string) []byte {
	hash := sha256.Sum256([]byte(key))
	return hash[:]
}

// EncryptDeterministic encrypts the plaintext using AES in ECB mode with a derived key.
func EncryptDeterministic(plainText string) (string, error) {
	key, err := getEncryptionKeyFromEnv()
	if err != nil {
		logger.Error("encryption key is empty, failed to read from env")
		return "", err
	}
	aesKey := deriveKey(key)

	block, err := aes.NewCipher(aesKey)
	if err != nil {
		logger.Error("error generating new cipher: ", zap.Error(err))
		return "", err
	}

	// Pad plainText to a multiple of AES block size (16 bytes).
	padding := aes.BlockSize - len(plainText)%aes.BlockSize
	padText := strings.Repeat(string(byte(padding)), padding)
	paddedPlaintext := []byte(plainText + padText)

	ciphertext := make([]byte, len(paddedPlaintext))
	for bs, be := 0, block.BlockSize(); bs < len(paddedPlaintext); bs, be = bs+block.BlockSize(), be+block.BlockSize() {
		block.Encrypt(ciphertext[bs:be], paddedPlaintext[bs:be])
	}

	return hex.EncodeToString(ciphertext), nil
}

// DecryptDeterministic decrypts the ciphertext using AES in ECB mode with a derived key.
func DecryptDeterministic(ciphertextHex string) (string, error) {
	key, err := getEncryptionKeyFromEnv()
	if err != nil {
		logger.Error("encryption key is empty, failed to read from env")
		return "", err
	}
	aesKey := deriveKey(key)
	ciphertext, err := hex.DecodeString(ciphertextHex)
	if err != nil {
		logger.Error("error decoding cipher text hex", zap.Error(err))
		return "", err
	}

	block, err := aes.NewCipher(aesKey)
	if err != nil {
		logger.Error("error generating new cipher: ", zap.Error(err))
		return "", err
	}

	plainText := make([]byte, len(ciphertext))
	for bs, be := 0, block.BlockSize(); bs < len(ciphertext); bs, be = bs+block.BlockSize(), be+block.BlockSize() {
		block.Decrypt(plainText[bs:be], ciphertext[bs:be])
	}

	// Remove padding
	padding := int(plainText[len(plainText)-1])
	plainText = plainText[:len(plainText)-padding]

	return string(plainText), nil
}

// ToSentenceCase converts a string to sentence case.
// First character is converted to uppercase and the rest to lowercase.
func ToSentenceCase(str string) string {
	if len(str) == 0 {
		return ""
	}
	// Convert the first character to uppercase and the rest to lowercase
	runes := []rune(strings.ToLower(str))
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// GenerateOTPByLength generates a numeric OTP of the specified length
func GenerateOTPByLength(length int) (string, error) {
	max := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(length)), nil) // 10^length
	digits, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", fmt.Errorf("error generating OTP: %v", err)
	}
	otp := fmt.Sprintf("%0*d", length, digits.Int64()) // Formats the number with leading zeros
	return otp, nil
}

func StrToInterface(str string) interface{} {
	var a interface{}
	json.Unmarshal([]byte(str), &a)
	return a
}
