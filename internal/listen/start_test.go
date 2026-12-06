package listen

import (
	"bytes"
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"
)

func TestDarwinStartToTime(t *testing.T) {
	ts := time.Date(2026, 12, 6, 1, 2, 3, 456789000, time.UTC)
	cases := []struct {
		name   string
		token  uint64
		want   time.Time
		wantOK bool
	}{
		{"zero", 0, time.Time{}, false},
		{"overflow int64", math.MaxInt64 + 1, time.Time{}, false},
		{"one second after epoch", 1_000_000, time.Unix(1, 0).UTC(), true},
		{"timestamp with usec", uint64(ts.Unix())*1_000_000 + 456789, ts, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := darwinStartToTime(tc.token)
			if ok != tc.wantOK {
				t.Fatalf("ok=%v, want %v (got=%v)", ok, tc.wantOK, got)
			}
			if !ok {
				return
			}
			if !got.Equal(tc.want) || got.Location() != time.UTC {
				t.Fatalf("got %v (%v), want %v (UTC)", got, got.Location(), tc.want)
			}
		})
	}
}

func TestFiletimeToTime(t *testing.T) {
	cases := []struct {
		name   string
		token  uint64
		want   time.Time
		wantOK bool
	}{
		{"zero", 0, time.Time{}, false},
		{"before unix epoch", 116444735999999999, time.Time{}, false},
		{"unix epoch", 116444736000000000, time.Unix(0, 0).UTC(), true},
		{"epoch plus 1s 100ns", 116444736010000001, time.Unix(1, 100).UTC(), true},
		{"y2k", 125911584000000000, time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := filetimeToTime(tc.token)
			if ok != tc.wantOK {
				t.Fatalf("ok=%v, want %v (got=%v)", ok, tc.wantOK, got)
			}
			if !ok {
				return
			}
			if !got.Equal(tc.want) || got.Location() != time.UTC {
				t.Fatalf("got %v (%v), want %v (UTC)", got, got.Location(), tc.want)
			}
		})
	}
}

func TestParseBtime(t *testing.T) {
	longIntr := "intr " + strings.Repeat("0 ", 40000) + "\nbtime 1700000000\n"
	cases := []struct {
		name    string
		stat    string
		want    int64
		wantErr bool
	}{
		{
			name: "typical proc stat",
			stat: "cpu  1 2 3 4\nctxt 99\nbtime 1700000000\nprocesses 42\n",
			want: 1700000000,
		},
		{
			name: "no trailing newline",
			stat: "cpu 1\nbtime 1700000123",
			want: 1700000123,
		},
		{
			name: "long intr line over 64 KiB",
			stat: longIntr,
			want: 1700000000,
		},
		{
			name: "ignores similar key prefix",
			stat: "btime2 999\nbtime 1700000456\n",
			want: 1700000456,
		},
		{
			name:    "missing btime",
			stat:    "cpu 1 2 3\nctxt 4\n",
			wantErr: true,
		},
		{
			name:    "missing value",
			stat:    "btime\n",
			wantErr: true,
		},
		{
			name:    "non-numeric value",
			stat:    "btime abc\n",
			wantErr: true,
		},
		{
			name:    "zero btime",
			stat:    "btime 0\n",
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseBtime([]byte(tc.stat))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %d", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestLinuxStartToTime(t *testing.T) {
	cases := []struct {
		name   string
		btime  int64
		clktck uint64
		ticks  uint64
		want   time.Time
		wantOK bool
	}{
		{"clktck 100 half second", 1700000000, 100, 350, time.Unix(1700000003, 500_000_000).UTC(), true},
		{"clktck 100 sub-second", 1700000000, 100, 25, time.Unix(1700000000, 250_000_000).UTC(), true},
		{"clktck 1000", 1700000000, 1000, 12345, time.Unix(1700000012, 345_000_000).UTC(), true},
		{"clktck 1000 one tick", 1700000000, 1000, 1, time.Unix(1700000000, 1_000_000).UTC(), true},
		{"clktck zero", 1700000000, 0, 100, time.Time{}, false},
		{"btime zero", 0, 100, 100, time.Time{}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := linuxStartToTime(tc.btime, tc.clktck, tc.ticks)
			if ok != tc.wantOK {
				t.Fatalf("ok=%v, want %v (got=%v)", ok, tc.wantOK, got)
			}
			if !ok {
				return
			}
			if !got.Equal(tc.want) || got.Location() != time.UTC {
				t.Fatalf("got %v (%v), want %v (UTC)", got, got.Location(), tc.want)
			}
		})
	}
}

func TestFormatJSONStartTime(t *testing.T) {
	ts := time.Date(2026, 12, 6, 1, 2, 3, 0, time.UTC)
	in := []Entry{
		{Proto: TCP, Port: 8080, Addr: "127.0.0.1", PID: 10, Name: "node", StartTime: ts},
		{Proto: TCP, Port: 8081, Addr: "127.0.0.1", PID: 0, Name: ""},
		{Proto: TCP, Port: 8082, Addr: "0.0.0.0", Name: "docker:web", Source: SourceDocker},
	}
	var buf bytes.Buffer
	if err := FormatJSON(&buf, in); err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("%v: %s", err, buf.String())
	}
	if len(got) != 3 {
		t.Fatalf("got %d rows, want 3: %s", len(got), buf.String())
	}
	if v, ok := got[0]["start_time"]; !ok || v != "2026-12-06T01:02:03Z" {
		t.Fatalf("row 0 start_time = %v (ok=%v), want 2026-12-06T01:02:03Z", v, ok)
	}
	for _, i := range []int{1, 2} {
		if v, ok := got[i]["start_time"]; ok {
			t.Fatalf("row %d should omit zero start_time, got %v", i, v)
		}
	}
}
