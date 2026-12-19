package listen

import (
	"slices"
	"testing"
)

func TestKillTargets(t *testing.T) {
	cases := []struct {
		name          string
		in            []Entry
		wantIDs       []Ident
		wantConflicts []int
	}{
		{
			name: "deduplicates in first-seen order and ignores non-positive PIDs",
			in: []Entry{
				{PID: 10, Start: 100},
				{PID: 0, Start: 1},
				{PID: -5, Start: 2},
				{PID: 10, Start: 100},
				{PID: 11, Start: 200},
			},
			wantIDs: []Ident{{PID: 10, Start: 100}, {PID: 11, Start: 200}},
		},
		{
			name: "zero start followed by non-zero start uses non-zero",
			in: []Entry{
				{PID: 10, Start: 0},
				{PID: 10, Start: 100},
			},
			wantIDs: []Ident{{PID: 10, Start: 100}},
		},
		{
			name: "non-zero start followed by zero start keeps non-zero",
			in: []Entry{
				{PID: 10, Start: 100},
				{PID: 10, Start: 0},
			},
			wantIDs: []Ident{{PID: 10, Start: 100}},
		},
		{
			name: "all zero start stays in ids",
			in: []Entry{
				{PID: 10, Start: 0},
				{PID: 10, Start: 0},
			},
			wantIDs: []Ident{{PID: 10, Start: 0}},
		},
		{
			name: "conflicting non-zero starts exclude PID once",
			in: []Entry{
				{PID: 10, Start: 100},
				{PID: 20, Start: 200},
				{PID: 10, Start: 101},
				{PID: 10, Start: 102},
			},
			wantIDs:       []Ident{{PID: 20, Start: 200}},
			wantConflicts: []int{10},
		},
		{
			name: "zero then two different non-zero starts is a conflict",
			in: []Entry{
				{PID: 10, Start: 0},
				{PID: 10, Start: 100},
				{PID: 10, Start: 101},
			},
			wantConflicts: []int{10},
		},
		{
			name: "preserves first-seen order for both ids and conflicts",
			in: []Entry{
				{PID: 30, Start: 1},
				{PID: 10, Start: 1},
				{PID: 20, Start: 1},
				{PID: 20, Start: 2},
				{PID: 30, Start: 2},
			},
			wantIDs:       []Ident{{PID: 10, Start: 1}},
			wantConflicts: []int{30, 20},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			targets, conflicts := KillTargets(tc.in)
			var ids []Ident
			for _, e := range targets {
				ids = append(ids, e.Ident())
			}
			if !slices.Equal(ids, tc.wantIDs) {
				t.Errorf("ids = %v, want %v", ids, tc.wantIDs)
			}
			if !slices.Equal(conflicts, tc.wantConflicts) {
				t.Errorf("conflicts = %v, want %v", conflicts, tc.wantConflicts)
			}
		})
	}
}
