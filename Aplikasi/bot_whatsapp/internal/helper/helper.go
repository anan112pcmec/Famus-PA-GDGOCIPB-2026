package helper

import (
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
