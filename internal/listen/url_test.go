package listen

import "testing"

func TestBrowserURL(t *testing.T) {
	dockerEntry := Entry{
		Proto:             TCP,
		Addr:              "0.0.0.0",
		Port:              8080,
		Name:              "docker:web",
		Source:            SourceDocker,
		ContainerID:       "abcdef012345",
		ContainerPort:     80,
		ContainerProtocol: "tcp",
	}
	cases := []struct {
		name    string
		entry   Entry
		want    string
		wantErr string
	}{
		{
			name:  "ipv4 wildcard",
			entry: Entry{Proto: TCP, Addr: "0.0.0.0", Port: 3000},
			want:  "http://127.0.0.1:3000/",
		},
		{
			name:  "ipv6 wildcard",
			entry: Entry{Proto: TCP, Addr: "::", Port: 3000},
			want:  "http://[::1]:3000/",
		},
		{
			name:  "ipv4-mapped wildcard",
			entry: Entry{Proto: TCP, Addr: "::ffff:0.0.0.0", Port: 3000},
			want:  "http://127.0.0.1:3000/",
		},
		{
			name:  "ipv4 loopback",
			entry: Entry{Proto: TCP, Addr: "127.0.0.1", Port: 8080},
			want:  "http://127.0.0.1:8080/",
		},
		{
			name:  "ipv4-mapped loopback",
			entry: Entry{Proto: TCP, Addr: "::ffff:127.0.0.1", Port: 8080},
			want:  "http://127.0.0.1:8080/",
		},
		{
			name:  "ipv6 loopback",
			entry: Entry{Proto: TCP, Addr: "::1", Port: 8080},
			want:  "http://[::1]:8080/",
		},
		{
			name:  "specific ipv4 port 443 uses https",
			entry: Entry{Proto: TCP, Addr: "192.168.1.10", Port: 443},
			want:  "https://192.168.1.10:443/",
		},
		{
			name:  "port 8443 uses https",
			entry: Entry{Proto: TCP, Addr: "127.0.0.1", Port: 8443},
			want:  "https://127.0.0.1:8443/",
		},
		{
			name:  "specific ipv6",
			entry: Entry{Proto: TCP, Addr: "2001:db8::1", Port: 8080},
			want:  "http://[2001:db8::1]:8080/",
		},
		{
			name:  "ipv4 link-local is allowed",
			entry: Entry{Proto: TCP, Addr: "169.254.1.1", Port: 8080},
			want:  "http://169.254.1.1:8080/",
		},
		{
			name:  "docker row uses host-side addr and port",
			entry: dockerEntry,
			want:  "http://127.0.0.1:8080/",
		},
		{
			name:    "ipv6 link-local rejected",
			entry:   Entry{Proto: TCP, Addr: "fe80::1", Port: 8080},
			wantErr: "cannot open a link-local IPv6 address (no zone)",
		},
		{
			name:    "udp rejected",
			entry:   Entry{Proto: UDP, Addr: "0.0.0.0", Port: 53},
			wantErr: "udp listeners cannot be opened in a browser",
		},
		{
			name:    "empty address rejected",
			entry:   Entry{Proto: TCP, Addr: "", Port: 8080},
			wantErr: `cannot open address ""`,
		},
		{
			name:    "unparseable address sanitized in error",
			entry:   Entry{Proto: TCP, Addr: "bad\x1b[31maddr", Port: 8080},
			wantErr: `cannot open address "badaddr"`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := BrowserURL(tc.entry)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("BrowserURL(%+v) = %q, want error %q", tc.entry, got, tc.wantErr)
				}
				if err.Error() != tc.wantErr {
					t.Fatalf("BrowserURL(%+v) error = %q, want %q", tc.entry, err.Error(), tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("BrowserURL(%+v) unexpected error: %v", tc.entry, err)
			}
			if got != tc.want {
				t.Fatalf("BrowserURL(%+v) = %q, want %q", tc.entry, got, tc.want)
			}
		})
	}
}
