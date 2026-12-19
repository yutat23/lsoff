package listen

import (
	"slices"
	"strings"
	"testing"
)

func TestParsePortsValid(t *testing.T) {
	cases := []struct {
		in   string
		want []PortRange
	}{
		{"0", []PortRange{{0, 0}}},
		{"65535", []PortRange{{65535, 65535}}},
		{"8080", []PortRange{{8080, 8080}}},
		{"0-65535", []PortRange{{0, 65535}}},
		{"3000-3000", []PortRange{{3000, 3000}}},
		{"3000-3010", []PortRange{{3000, 3010}}},
		{"3000,5173", []PortRange{{3000, 3000}, {5173, 5173}}},
		{"8080,3000-3010", []PortRange{{3000, 3010}, {8080, 8080}}},
		{"3000,3000,2999-3001", []PortRange{{2999, 3001}}},
		{"1-5,6-9", []PortRange{{1, 9}}},
		{"65534,65535", []PortRange{{65534, 65535}}},
		{"0-65535,65535", []PortRange{{0, 65535}}},
		{"10-20,15-25,26-30,1-3", []PortRange{{1, 3}, {10, 30}}},
	}
	for _, tc := range cases {
		got, err := ParsePorts(tc.in)
		if err != nil {
			t.Errorf("ParsePorts(%q): unexpected error: %v", tc.in, err)
			continue
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("ParsePorts(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestParsePortsInvalid(t *testing.T) {
	cases := []struct {
		in      string
		wantSub string
	}{
		{"", "empty input"},
		{"3000,", "empty item"},
		{",3000", "empty item"},
		{"3000,,3001", "empty item"},
		{"3000-", "malformed item"},
		{"-3000", "malformed item"},
		{"-", "malformed item"},
		{"1-2-3", "malformed item"},
		{"3010-3000", "reversed range"},
		{"3000-70000", `invalid port "70000" in "3000-70000" (must be 0-65535)`},
		{"65536", `invalid port "65536" in "65536" (must be 0-65535)`},
		{"999999999999999999999,80", `invalid port "999999999999999999999"`},
		{"abc", "malformed item"},
		{"3000,abc", "malformed item"},
	}
	for _, tc := range cases {
		got, err := ParsePorts(tc.in)
		if err == nil {
			t.Errorf("ParsePorts(%q) = %v, want error containing %q", tc.in, got, tc.wantSub)
			continue
		}
		msg := err.Error()
		if !strings.Contains(msg, tc.wantSub) {
			t.Errorf("ParsePorts(%q) error = %q, want substring %q", tc.in, msg, tc.wantSub)
		}
		if !strings.Contains(msg, tc.in) {
			t.Errorf("ParsePorts(%q) error = %q, want input wrapped in message", tc.in, msg)
		}
	}
}

func TestFormatPorts(t *testing.T) {
	cases := []struct {
		in   []PortRange
		want string
	}{
		{nil, ""},
		{[]PortRange{}, ""},
		{[]PortRange{{8080, 8080}}, "8080"},
		{[]PortRange{{0, 65535}}, "0-65535"},
		{[]PortRange{{3000, 3010}, {8080, 8080}}, "3000-3010,8080"},
		{[]PortRange{{80, 80}, {443, 443}, {3000, 3005}}, "80,443,3000-3005"},
	}
	for _, tc := range cases {
		if got := FormatPorts(tc.in); got != tc.want {
			t.Errorf("FormatPorts(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFilterPorts(t *testing.T) {
	in := []Entry{
		{Proto: TCP, Port: 0, Addr: "127.0.0.1", PID: 1, Name: "zero"},
		{Proto: TCP, Port: 80, Addr: "0.0.0.0", PID: 2, Name: "nginx"},
		{Proto: TCP, Port: 443, Addr: "0.0.0.0", PID: 2, Name: "nginx"},
		{Proto: UDP, Port: 80, Addr: "127.0.0.1", PID: 3, Name: "app"},
		{Proto: TCP, Port: 3005, Addr: "127.0.0.1", PID: 4, Name: "dev"},
		{Proto: TCP, Port: 65535, Addr: "127.0.0.1", PID: 5, Name: "max"},
	}

	// Overlapping ranges passed directly must still emit each row at most once
	// and preserve input order.
	got := FilterPorts(in, []PortRange{{80, 80}, {70, 90}, {3000, 3010}, {65535, 65535}})
	if len(got) != 4 {
		t.Fatalf("got %d entries, want 4: %+v", len(got), got)
	}
	wantPorts := []uint16{80, 80, 3005, 65535}
	for i, p := range wantPorts {
		if got[i].Port != p {
			t.Fatalf("entry %d: port=%d, want %d (got=%+v)", i, got[i].Port, p, got)
		}
	}
	if got[0].Proto != TCP || got[1].Proto != UDP {
		t.Fatalf("order not preserved: %+v", got)
	}

	if got := FilterPorts(in, []PortRange{{0, 0}}); len(got) != 1 || got[0].Name != "zero" {
		t.Fatalf("port 0: %+v", got)
	}
	if got := FilterPorts(in, nil); len(got) != 0 {
		t.Fatalf("nil ranges: %+v", got)
	}
}
