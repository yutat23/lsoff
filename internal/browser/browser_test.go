package browser

import "testing"

func TestCheckURL(t *testing.T) {
	cases := []struct {
		url    string
		wantOK bool
	}{
		{"http://127.0.0.1:3000/", true},
		{"https://[::1]:8443/", true},
		{"", false},
		{"ftp://127.0.0.1:21/", false},
		{"file:///etc/passwd", false},
		{"javascript:alert(1)", false},
		{"-a", false},
		{"127.0.0.1:3000", false},
		{"HTTP://127.0.0.1:3000/", false},
	}
	for _, tc := range cases {
		err := checkURL(tc.url)
		if tc.wantOK && err != nil {
			t.Errorf("checkURL(%q) unexpected error: %v", tc.url, err)
		}
		if !tc.wantOK {
			if err == nil {
				t.Errorf("checkURL(%q) = nil, want error", tc.url)
			}
			// Rejected schemes must also fail in Open before invoking any OS opener.
			if err := Open(tc.url); err == nil {
				t.Errorf("Open(%q) = nil, want error", tc.url)
			}
		}
	}
}
