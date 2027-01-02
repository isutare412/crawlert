package telegram

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_escapeForMarkdown(t *testing.T) {
	type args struct {
		s string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "sample_messages",
			args: args{
				s: `Hello, world!`,
			},
			want: `Hello, world\!`,
		},
		{
			name: "special_characters",
			args: args{
				s: `*[]()~>#+-=|{}.!`,
			},
			want: `\*\[\]\(\)\~\>\#\+\-\=\|\{\}\.\!`,
		},
		{
			name: "message_with_link",
			args: args{
				s: `This is Google: https://google.com`,
			},
			want: `This is Google: https://google\.com`,
		},
		{
			name: "some_characters_are_allowed",
			args: args{
				s: "__Hello__, _world_, `block`",
			},
			want: "__Hello__, _world_, `block`",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := escapeForMarkdown(tt.args.s)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_truncateLargeMessage(t *testing.T) {
	tests := []struct {
		name string
		msg  string
		want string
	}{
		{
			name: "short_message",
			msg:  "안녕하세요",
			want: "안녕하세요",
		},
		{
			name: "ascii_at_limit",
			msg:  strings.Repeat("a", 4096),
			want: strings.Repeat("a", 4096),
		},
		{
			name: "ascii_over_limit",
			msg:  strings.Repeat("a", 4097),
			want: strings.Repeat("a", 4096),
		},
		{
			name: "hangul_at_limit",
			msg:  strings.Repeat("가", 4096),
			want: strings.Repeat("가", 4096),
		},
		{
			name: "hangul_over_limit",
			msg:  strings.Repeat("가", 4097),
			want: strings.Repeat("가", 4096),
		},
		{
			name: "emoji_at_limit",
			msg:  strings.Repeat("가", 4095) + "🛎",
			want: strings.Repeat("가", 4095) + "🛎",
		},
		{
			name: "mixed_over_limit",
			msg:  "a" + strings.Repeat("가", 4094) + "🛎" + "나",
			want: "a" + strings.Repeat("가", 4094) + "🛎",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := truncateLargeMessage(tt.msg)
			assert.Equal(t, tt.want, got)
		})
	}
}
