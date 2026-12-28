package helper

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func LoadSkills(path string) *string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	strData := string(data)
	return &strData
}

func MatchHari(hari string, today time.Weekday) bool {
	switch strings.ToUpper(strings.TrimSpace(hari)) {
	case "SENIN":
		return today == time.Monday
	case "SELASA":
		return today == time.Tuesday
	case "RABU":
		return today == time.Wednesday
	case "KAMIS":
		return today == time.Thursday
	case "JUMAT", "JUM'AT":
		return today == time.Friday
	case "SABTU":
		return today == time.Saturday
	case "MINGGU", "AHAD":
		return today == time.Sunday
	default:
		return false
	}
}

func SanitizePhoneNumber(raw string) (string, error) {
	var clean strings.Builder
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			clean.WriteRune(r)
		}
	}
	phone := clean.String()
	if phone == "" {
		return "", fmt.Errorf("nomor telepon tidak valid: %s", raw)
	}

	switch {
	case strings.HasPrefix(phone, "620"):
		return "62" + phone[3:], nil
	case strings.HasPrefix(phone, "0"):
		return "62" + phone[1:], nil
	case strings.HasPrefix(phone, "8"):
		return "62" + phone, nil
	default:
		return phone, nil
	}
}
