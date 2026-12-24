package helper

import "os"

func LoadSkills(path string) *string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	strData := string(data)
	return &strData
}
