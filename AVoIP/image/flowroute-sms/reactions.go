package main

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"unicode"
)

// parseSMSReaction recognizes the carrier fallback used by some phones:
// "emoji to \"quoted message\"". It deliberately keeps only the quoted
// text's digest; message lookup never searches the message body.
func parseSMSReaction(body string) (emoji, quote string, ok bool) {
	body = strings.TrimSpace(body)
	separator := strings.Index(strings.ToLower(body), " to ")
	if separator <= 0 {
		return "", "", false
	}
	emoji = strings.TrimSpace(body[:separator])
	emoji = strings.TrimSpace(strings.TrimPrefix(strings.TrimSuffix(emoji, ")"), "("))
	quoted := strings.TrimSpace(body[separator+4:])
	if len(quoted) < 2 || !reactionEmoji(emoji) {
		return "", "", false
	}
	switch {
	case strings.HasPrefix(quoted, "\"") && strings.HasSuffix(quoted, "\""):
		quote = quoted[1 : len(quoted)-1]
	case strings.HasPrefix(quoted, "“") && strings.HasSuffix(quoted, "”"):
		quote = quoted[len("“") : len(quoted)-len("”")]
	case strings.HasPrefix(quoted, "‘") && strings.HasSuffix(quoted, "’"):
		quote = quoted[len("‘") : len(quoted)-len("’")]
	default:
		return "", "", false
	}
	quote = normalizeSMSBody(quote)
	if quote == "" {
		return "", "", false
	}
	return emoji, quote, true
}

func reactionEmoji(value string) bool {
	hasEmoji := false
	for _, r := range value {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return false
		}
		if r >= 0x1f000 && r <= 0x1faff || r >= 0x2600 && r <= 0x27ff {
			hasEmoji = true
		}
	}
	return hasEmoji
}

func normalizeSMSBody(value string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(value, "\r\n", "\n")), " ")
}

func smsBodyHash(value string) string {
	digest := sha256.Sum256([]byte(normalizeSMSBody(value)))
	return hex.EncodeToString(digest[:])
}
