package main

import "testing"

func TestNormalizeEmailOutput(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "leaked sentinel lines",
			in:   "<greeting>\nHi,\n</greeting>\n\nBody.\n\n<sign_off>\nRegards,\n</sign_off>",
			want: "Hi,\n\nBody.\n\nRegards,",
		},
		{
			name: "inline sentinels with mixed case",
			in:   "<Greeting>Hi,</Greeting>\n\nBody.\n\n<Sign_Off>Regards,</Sign_Off>",
			want: "Hi,\n\nBody.\n\nRegards,",
		},
		{
			name: "extra blank lines without tags",
			in:   "Hi,\n\n\nBody.\n\n\n\nRegards,",
			want: "Hi,\n\nBody.\n\nRegards,",
		},
		{
			name: "clean output unchanged",
			in:   "Hi,\n\nBody.\n\nRegards,",
			want: "Hi,\n\nBody.\n\nRegards,",
		},
		{
			name: "crlf and surrounding whitespace",
			in:   "\r\n<greeting>\r\nHi,\r\n</greeting>\r\n\r\nBody.\r\n\r\n<sign_off>\r\nRegards,\r\n</sign_off>\r\n",
			want: "Hi,\n\nBody.\n\nRegards,",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := normalizeEmailOutput(tc.in); got != tc.want {
				t.Errorf("normalizeEmailOutput() = %q, want %q", got, tc.want)
			}
		})
	}
}
