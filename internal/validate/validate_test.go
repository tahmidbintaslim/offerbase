package validate

import "testing"

func TestValidate(t *testing.T) {
	if !UUID("123e4567-e89b-12d3-a456-426614174000") || UUID("not-a-uuid") || UUID("") {
		t.Fatal("UUID")
	}
	for s, want := range map[string]bool{"https://a.com/x": true, "http://a.com": true,
		"javascript:alert(1)": false, "ftp://a.com": false, "https://": false, "": false} {
		if HTTPURL(s) != want {
			t.Errorf("HTTPURL(%q) != %v", s, want)
		}
	}
}
