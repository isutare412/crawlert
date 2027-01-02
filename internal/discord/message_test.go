package discord

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
)

func Test_splitMessage(t *testing.T) {
	tests := []struct {
		name string
		msg  string
		want []string
	}{
		{
			name: "empty_message",
			msg:  "",
			want: []string{""},
		},
		{
			name: "short_message",
			msg:  "hello world",
			want: []string{"hello world"},
		},
		{
			name: "exactly_max_length",
			msg:  strings.Repeat("a", maxMessageLength),
			want: []string{strings.Repeat("a", maxMessageLength)},
		},
		{
			name: "exceeds_max_splits_at_newline",
			msg:  strings.Repeat("a", maxMessageLength-10) + "\n" + strings.Repeat("b", 20),
			want: []string{
				strings.Repeat("a", maxMessageLength-10) + "\n",
				strings.Repeat("b", 20),
			},
		},
		{
			name: "exceeds_max_no_newline",
			msg:  strings.Repeat("a", maxMessageLength+500),
			want: []string{
				strings.Repeat("a", maxMessageLength),
				strings.Repeat("a", 500),
			},
		},
		{
			name: "exceeds_max_no_newline_multibyte",
			msg:  strings.Repeat("가", 1000),
			want: []string{
				strings.Repeat("가", 666),
				strings.Repeat("가", 334),
			},
		},
		{
			name: "exceeds_max_no_newline_rune_ends_at_max_length",
			msg:  "ab" + strings.Repeat("가", 1000),
			want: []string{
				"ab" + strings.Repeat("가", 666),
				strings.Repeat("가", 334),
			},
		},
		{
			name: "splits_into_three_chunks",
			msg:  strings.Repeat("a", maxMessageLength-1) + "\n" + strings.Repeat("b", maxMessageLength-1) + "\n" + strings.Repeat("c", 100),
			want: []string{
				strings.Repeat("a", maxMessageLength-1) + "\n",
				strings.Repeat("b", maxMessageLength-1) + "\n",
				strings.Repeat("c", 100),
			},
		},
		{
			name: "prefers_last_newline_in_chunk",
			msg:  strings.Repeat("a", maxMessageLength-10) + "\n" + strings.Repeat("b", 5) + "\n" + strings.Repeat("c", 100),
			want: []string{
				strings.Repeat("a", maxMessageLength-10) + "\n" + strings.Repeat("b", 5) + "\n",
				strings.Repeat("c", 100),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := splitMessage(tt.msg)
			assert.Equal(t, tt.want, got)

			for i, chunk := range got {
				assert.LessOrEqual(t, len(chunk), maxMessageLength, "chunk %d exceeds max length", i)
				assert.True(t, utf8.ValidString(chunk), "chunk %d is not valid UTF-8", i)
			}

			assert.Equal(t, tt.msg, strings.Join(got, ""), "joined chunks should equal original message")
		})
	}
}

func Test_splitMessage_invalid_utf8(t *testing.T) {
	msg := strings.Repeat("\x80", maxMessageLength+500)

	got := splitMessage(msg)

	assert.Equal(t, []string{msg[:maxMessageLength], msg[maxMessageLength:]}, got)
}
