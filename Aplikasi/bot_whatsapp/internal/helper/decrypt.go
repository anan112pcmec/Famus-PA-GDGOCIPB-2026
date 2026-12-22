package helper

import (
	"strings"
)

const Base64Chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

func isAllowedBase64Char(b byte) bool {
	return (b >= 'A' && b <= 'Z') ||
		(b >= 'a' && b <= 'z') ||
		(b >= '0' && b <= '9') ||
		b == '+' ||
		b == '/' ||
		b == '='
}

func cleanBase64FromBytes(raw []byte) string {
	var sb strings.Builder
	sb.Grow(len(raw))
	for _, b := range raw {
		if isAllowedBase64Char(b) {
			sb.WriteByte(b)
		}
	}
	return sb.String()
}

func jsIndexOf(haystack, needle string) int {
	if needle == "" {
		return 0
	}
	return strings.Index(haystack, needle)
}

func base64BytesToUint8(raw []byte) []byte {
	clean := cleanBase64FromBytes(raw)
	out := make([]byte, 0, (len(clean)/4)*3+3)

	for i := 0; i < len(clean); i += 4 {
		var s0, s1 string
		if i < len(clean) {
			s0 = clean[i : i+1]
		} else {
			s0 = "undefined"
		}

		if i+1 < len(clean) {
			s1 = clean[i+1 : i+2]
		} else {
			s1 = "undefined"
		}

		c0 := jsIndexOf(Base64Chars, s0)
		c1 := jsIndexOf(Base64Chars, s1)

		var ch2, ch3 string
		hasCh2 := i+2 < len(clean)
		hasCh3 := i+3 < len(clean)

		if hasCh2 {
			ch2 = clean[i+2 : i+3]
		}
		if hasCh3 {
			ch3 = clean[i+3 : i+4]
		}

		var c2 int
		if hasCh2 && ch2 == "=" {
			c2 = 0
		} else if hasCh2 {
			c2 = jsIndexOf(Base64Chars, ch2)
		} else {
			c2 = jsIndexOf(Base64Chars, "undefined")
		}

		var c3 int
		if hasCh3 && ch3 == "=" {
			c3 = 0
		} else if hasCh3 {
			c3 = jsIndexOf(Base64Chars, ch3)
		} else {
			c3 = jsIndexOf(Base64Chars, "undefined")
		}

		b0 := byte((c0 << 2) | (c1 >> 4))
		b1 := byte(((c1 & 0x0f) << 4) | (c2 >> 2))
		b2 := byte(((c2 & 0x03) << 6) | c3)

		out = append(out, b0)
		if !hasCh2 || ch2 != "=" {
			out = append(out, b1)
		}
		if !hasCh3 || ch3 != "=" {
			out = append(out, b2)
		}
	}

	return out
}

func uint8ToUtf8(bytes []byte) string {
	var out strings.Builder
	out.Grow(len(bytes))
	i := 0

	for i < len(bytes) {
		b0 := bytes[i]
		i++

		if b0 < 0x80 {
			out.WriteRune(rune(b0))
		} else if b0 < 0xe0 && i < len(bytes) {
			b1 := bytes[i]
			i++
			cp := ((int(b0 & 0x1f)) << 6) | int(b1&0x3f)
			out.WriteRune(rune(cp))
		} else if i+1 < len(bytes) {
			b1 := bytes[i]
			i++
			b2 := bytes[i]
			i++
			cp := ((int(b0 & 0x0f)) << 12) | ((int(b1 & 0x3f)) << 6) | int(b2&0x3f)
			out.WriteRune(rune(cp))
		}
	}

	return out.String()
}

func DecodePayloadBytesToString(raw []byte) string {
	decoded := base64BytesToUint8(raw)
	return uint8ToUtf8(decoded)
}
