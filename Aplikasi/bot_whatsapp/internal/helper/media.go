package helper

import (
	"path/filepath"
	"strings"
)

var cacheMediaType = map[string]map[string]bool{
	"IMAGES": {
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".webp": true, // sticker & gambar WA
		".gif":  true,
		".heic": true, // kirim via document dari iPhone
		".heif": true,
	},
	"AUDIO": {
		".mp3":  true,
		".m4a":  true,
		".aac":  true,
		".ogg":  true, // voice note WA
		".opus": true, // voice note WA
		".amr":  true,
		".wav":  true,
	},
	"VIDEO": {
		".mp4":  true,
		".3gp":  true,
		".mov":  true, // dari iPhone
		".mkv":  true,
		".webm": true,
	},
	"DOCUMENTS": {
		".pdf":  true,
		".doc":  true,
		".docx": true,
		".xls":  true,
		".xlsx": true,
		".ppt":  true,
		".pptx": true,
		".txt":  true,
		".csv":  true,
		".rtf":  true,
		".zip":  true,
		".rar":  true,
	},
}

func GetMediaCategory(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	for category, exts := range cacheMediaType {
		if exts[ext] {
			return category
		}
	}
	return "UNKNOWN"
}
