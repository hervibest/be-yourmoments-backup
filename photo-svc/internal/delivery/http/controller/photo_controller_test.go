package http

import "testing"

func TestValidFileKey(t *testing.T) {
	cases := map[string]bool{
		"":                       false,
		"../secret.jpg":          false,
		"photo/../../etc/passwd": false,
		"/absolute.jpg":          false,
		"photo/123_preview.jpg":  true,
		"1234567890_finish.jpeg": true,
	}
	for key, want := range cases {
		if got := validFileKey(key); got != want {
			t.Errorf("validFileKey(%q) = %v, want %v", key, got, want)
		}
	}
}
