package radio

import "testing"

func TestParsePlaybackInputCaseInsensitive(t *testing.T) {
	tests := []struct {
		input rune
		want  playbackAction
	}{
		{'q', playbackActionQuit},
		{'Q', playbackActionQuit},
		{'r', playbackActionRefresh},
		{'R', playbackActionRefresh},
		{'x', playbackActionNone},
		{' ', playbackActionNone},
	}

	for _, tt := range tests {
		if got := parsePlaybackInput(tt.input); got != tt.want {
			t.Errorf("parsePlaybackInput(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}
