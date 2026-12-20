package helper

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/datatypes"

	ms_models "Murot-pa/core-api/internal/storage/meilisearch/models"
)

func StringOrNil(p string) *string {
	if strings.TrimSpace(p) == "" {
		return nil
	}

	return &p
}

func candidateLayouts(s string) []string {
	switch {
	case strings.Contains(s, "T"):
		return []string{
			time.RFC3339Nano,
			time.RFC3339,
			"2006-01-02T15:04:05.999999999Z07:00",
			"2006-01-02T15:04:05.999999999",
			"2006-01-02T15:04:05Z07:00",
			"2006-01-02T15:04:05",
			"2006-01-02T15:04",
		}
	case len(s) == len("2006-01-02") && (strings.Contains(s, "-") || strings.Contains(s, "/")):
		return []string{
			"2006-01-02",
			"2006/01/02",
		}
	case len(s) == len("02-01-2006") && (strings.Contains(s, "-") || strings.Contains(s, "/")):
		return []string{
			"02-01-2006",
			"02/01/2006",
		}
	case strings.Contains(s, ":") && !strings.Contains(s, "-") && !strings.Contains(s, "/") && !strings.Contains(s, " "):
		return []string{
			"15:04:05.999999999",
			"15:04:05",
			"15:04",
		}
	case strings.Contains(s, " "):
		return []string{
			"2006-01-02 15:04:05.999999999 -0700 MST",
			"2006-01-02 15:04:05.999999999 -07:00",
			"2006-01-02 15:04:05.999999999",
			"2006-01-02 15:04:05 -0700 MST",
			"2006-01-02 15:04:05 -07:00",
			"2006-01-02 15:04:05",
			"2006-01-02 15:04",
			"2006/01/02 15:04:05",
			"02-01-2006 15:04:05",
			"02/01/2006 15:04:05",
			time.RFC1123Z,
			time.RFC1123,
			time.RFC822Z,
			time.RFC822,
			time.ANSIC,
			time.UnixDate,
			time.RubyDate,
			"02 Jan 2006 15:04:05",
			"02 Jan 2006",
			"Jan 02, 2006 15:04:05",
			"Jan 02, 2006",
			"January 02, 2006",
		}
	default:
		return nil
	}
}

func TimestampOrNil(p string) *time.Time {
	s := strings.TrimSpace(p)
	if s == "" {
		return nil
	}

	// Fast-path paling umum: RFC3339 / RFC3339Nano
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return &t
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return &t
	}

	for _, layout := range candidateLayouts(s) {
		if t, err := time.Parse(layout, s); err == nil {
			return &t
		}
	}

	return nil
}

func NumberOrNil[T ~int8 | ~int16 | ~int | ~int32 | ~int64 | ~float32 | ~float64](p T) *T {
	var zero T
	if p == zero {
		return nil
	}

	if p == 0 {
		return nil
	}

	v := p
	return &v
}

func BoolOrNil(p string) *bool {
	s := strings.TrimSpace(p)
	if s == "" {
		return nil
	}

	val, err := strconv.ParseBool(s)
	if err != nil {
		return nil
	}

	return &val
}

func ParseUUIDOrNil(raw string) uuid.UUID {
	s := strings.TrimSpace(raw)
	if s == "" {
		return uuid.Nil
	}
	parsed, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil
	}
	return parsed
}

func ParseIntPtrOrNil(raw string) *int {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return nil
	}
	return &v
}

func ParseFloat64PtrOrNil(raw string) *float64 {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	return &v
}

func ParseStringArrayOrNil(raw string) *pq.StringArray {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	arr := make(pq.StringArray, 0, len(parts))
	for _, p := range parts {
		item := strings.TrimSpace(p)
		if item != "" {
			arr = append(arr, item)
		}
	}
	if len(arr) == 0 {
		return nil
	}
	return &arr
}

func ParseJSONOrNil(raw string) datatypes.JSON {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	return datatypes.JSON([]byte(s))
}

func ParseByteaPtrOrNil(raw string) *[]byte {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	b := []byte(s)
	return &b
}

func ArrayMessageMediaOrNil(raw interface{}) *[]ms_models.MessageMedia {
	if raw == nil {
		return nil
	}

	var result []ms_models.MessageMedia

	switch v := raw.(type) {
	case []ms_models.MessageMedia:
		if len(v) == 0 {
			return nil
		}
		result = make([]ms_models.MessageMedia, len(v))
		copy(result, v)
		return &result

	case []*ms_models.MessageMedia:
		if len(v) == 0 {
			return nil
		}
		for _, item := range v {
			if item != nil {
				result = append(result, *item)
			}
		}
		if len(result) == 0 {
			return nil
		}
		return &result

	case []byte:
		if len(v) == 0 {
			return nil
		}
		if err := json.Unmarshal(v, &result); err != nil || len(result) == 0 {
			return nil
		}
		return &result

	case string:
		if v == "" {
			return nil
		}
		if err := json.Unmarshal([]byte(v), &result); err != nil || len(result) == 0 {
			return nil
		}
		return &result

	default:
		// Menangani []interface{}, []map[string]interface{}, atau tipe slice/map hasil decode JSON/BSON
		b, err := json.Marshal(v)
		if err != nil {
			return nil
		}
		if err := json.Unmarshal(b, &result); err != nil || len(result) == 0 {
			return nil
		}
		return &result
	}
}

func HashPasswordDeterministic(plain string, passwordHashSecret string) string {
	mac := hmac.New(sha256.New, []byte(passwordHashSecret)) // simpan secret di env/config
	mac.Write([]byte(plain))
	return hex.EncodeToString(mac.Sum(nil))
}

func EncryptAPIKey(key32 []byte, userID uuid.UUID, plainKey string) ([]byte, error) {
	if len(key32) != 32 {
		return nil, fmt.Errorf("key AES-256 harus 32 byte")
	}

	block, err := aes.NewCipher(key32)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	aad := []byte(userID.String())
	// Format bytea: [nonce][ciphertext+tag]
	return gcm.Seal(nonce, nonce, []byte(plainKey), aad), nil
}

func DecryptAPIKey(key32 []byte, userID uuid.UUID, enc []byte) (string, error) {
	if len(key32) != 32 {
		return "", fmt.Errorf("key AES-256 harus 32 byte")
	}

	block, err := aes.NewCipher(key32)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(enc) < nonceSize {
		return "", fmt.Errorf("data terenkripsi tidak valid")
	}

	nonce, ciphertext := enc[:nonceSize], enc[nonceSize:]
	aad := []byte(userID.String())

	plain, err := gcm.Open(nil, nonce, ciphertext, aad)
	if err != nil {
		return "", err
	}

	return string(plain), nil
}
