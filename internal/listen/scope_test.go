package listen

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestScopeOf(t *testing.T) {
	cases := []struct {
		addr string
		want BindScope
	}{
		{"0.0.0.0", ScopeAny},
		{"::", ScopeAny},
		{"::ffff:0.0.0.0", ScopeAny},
		{"127.0.0.1", ScopeLoopback},
		{"127.1.2.3", ScopeLoopback},
		{"::1", ScopeLoopback},
		{"::ffff:127.0.0.1", ScopeLoopback},
		{"192.168.1.10", ScopeSpecific},
		{"fe80::1", ScopeSpecific},
		{"2001:db8::1", ScopeSpecific},
		{"", ScopeUnknown},
		{"garbage", ScopeUnknown},
		{"fe80::1%en0", ScopeUnknown},
	}
	for _, tc := range cases {
		if got := ScopeOf(tc.addr); got != tc.want {
			t.Errorf("ScopeOf(%q) = %v, want %v", tc.addr, got, tc.want)
		}
	}
}

func TestBindScopeStringJSONAndNonLoopback(t *testing.T) {
	cases := []struct {
		scope       BindScope
		wantStr     string
		wantJSON    string
		wantNonLoop bool
	}{
		{ScopeUnknown, "unknown", `"unknown"`, false},
		{ScopeAny, "any", `"any"`, true},
		{ScopeLoopback, "loopback", `"loopback"`, false},
		{ScopeSpecific, "specific", `"specific"`, true},
		{BindScope(99), "unknown", `"unknown"`, false},
	}
	for _, tc := range cases {
		if got := tc.scope.String(); got != tc.wantStr {
			t.Errorf("BindScope(%d).String() = %q, want %q", uint8(tc.scope), got, tc.wantStr)
		}
		b, err := json.Marshal(tc.scope)
		if err != nil {
			t.Fatalf("json.Marshal(%v): %v", tc.scope, err)
		}
		if string(b) != tc.wantJSON {
			t.Errorf("json.Marshal(%v) = %s, want %s", tc.scope, b, tc.wantJSON)
		}
		if got := tc.scope.NonLoopback(); got != tc.wantNonLoop {
			t.Errorf("%v.NonLoopback() = %v, want %v", tc.scope, got, tc.wantNonLoop)
		}
	}
}

func TestFilterNonLoopback(t *testing.T) {
	in := []Entry{
		{Port: 80, Addr: "0.0.0.0"},
		{Port: 443, Addr: "::"},
		{Port: 5432, Addr: "192.168.1.10"},
		{Port: 8080, Addr: "127.0.0.1"},
		{Port: 8081, Addr: "::1"},
		{Port: 8082, Addr: "::ffff:127.0.0.1"},
		{Port: 9000, Addr: ""},
		{Port: 9001, Addr: "garbage"},
	}
	got := FilterNonLoopback(in)
	if len(got) != 3 || got[0].Port != 80 || got[1].Port != 443 || got[2].Port != 5432 {
		t.Fatalf("FilterNonLoopback: %+v", got)
	}
}

func TestFormatJSONBindScope(t *testing.T) {
	in := []Entry{
		{Proto: TCP, Port: 80, Addr: "0.0.0.0", PID: 1, Name: "nginx"},
		{Proto: TCP, Port: 8080, Addr: "127.0.0.1", PID: 2, Name: "node"},
		{Proto: TCP, Port: 5432, Addr: "192.168.1.10", PID: 3, Name: "postgres"},
		{Proto: TCP, Port: 9000, Addr: "", PID: 4, Name: "mystery"},
	}
	var buf bytes.Buffer
	if err := FormatJSON(&buf, in); err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("%v: %s", err, buf.String())
	}
	want := []string{"any", "loopback", "specific", "unknown"}
	if len(got) != len(want) {
		t.Fatalf("got %d rows, want %d: %s", len(got), len(want), buf.String())
	}
	for i, w := range want {
		scope, ok := got[i]["bind_scope"]
		if !ok {
			t.Fatalf("row %d missing bind_scope: %v", i, got[i])
		}
		if scope != w {
			t.Errorf("row %d bind_scope = %v, want %q", i, scope, w)
		}
	}
}
