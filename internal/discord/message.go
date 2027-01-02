package discord

import "unicode/utf8"

type webhookRequest struct {
	Content string `json:"content"`
}

// splitMessage splits a message into chunks that fit within Discord's
// 2000 character limit, preferring to split at newline boundaries.
func splitMessage(msg string) []string {
	if len(msg) <= maxMessageLength {
		return []string{msg}
	}

	var chunks []string
	for len(msg) > 0 {
		if len(msg) <= maxMessageLength {
			chunks = append(chunks, msg)
			break
		}

		splitAt := lastRuneBoundary(msg, maxMessageLength)
		if idx := lastIndexNewline(msg[:splitAt]); idx > 0 {
			splitAt = idx + 1
		}

		chunks = append(chunks, msg[:splitAt])
		msg = msg[splitAt:]
	}

	return chunks
}

// lastRuneBoundary returns the largest index up to limit where s can be cut
// without breaking a UTF-8 character, or limit itself if s is not valid UTF-8
// there. limit must be less than len(s).
func lastRuneBoundary(s string, limit int) int {
	for i := limit; i > 0 && i > limit-utf8.UTFMax; i-- {
		if utf8.RuneStart(s[i]) {
			return i
		}
	}
	return limit
}

func lastIndexNewline(s string) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '\n' {
			return i
		}
	}
	return -1
}
