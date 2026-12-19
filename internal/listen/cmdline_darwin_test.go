//go:build darwin

package listen

import "testing"

func TestParseProcArgs2(t *testing.T) {
	buf := make([]byte, 0, 64)
	buf = append(buf, 3, 0, 0, 0) // argc = 3
	buf = append(buf, "/usr/bin/node"...)
	buf = append(buf, 0, 0, 0)
	buf = append(buf, "/usr/bin/node"...)
	buf = append(buf, 0)
	buf = append(buf, "server.js"...)
	buf = append(buf, 0)
	buf = append(buf, "--port"...)
	buf = append(buf, 0)

	got := parseProcArgs2(buf)
	if got != "/usr/bin/node server.js --port" {
		t.Fatalf("got %q", got)
	}
}

func TestProcArgsBoundaries(t *testing.T) {
	for _, tt := range []struct{ raw, want string }{
		{"\x02\x00\x00\x00/bin/go\x00\x00demo\x00MARKER=dummy\x00", "demo"},
		{"\x02\x00\x00\x00/test\x00\x00\x00\x00\x00MARKER=dummy\x00", ""},
		{"\x03\x00\x00\x00/test\x00\x00\x00cmd\x00\x00arg\x00MARKER=dummy\x00", "cmd arg"},
		{"\x01\x00\x00\x00/test\x00x\x00cmd\x00", ""},
		{"\x01\x00\x00\x00/test\x00\x00\x00cmd", ""},
		{"\xff\xff\xff\x7f/test\x00\x00\x00cmd\x00", ""},
	} {
		if got := parseProcArgs2([]byte(tt.raw)); got != tt.want {
			t.Errorf("%q: got %q, want %q", tt.raw, got, tt.want)
		}
	}
}
