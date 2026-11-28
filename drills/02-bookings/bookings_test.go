package bookings

import (
	"slices"
	"testing"
	"time"
)

func TestOverLaps(t *testing.T) {
	tests := []struct {
		name string
		a, b Booking
		want bool
	}{
		{name: "full overlap",
			a: Booking{
				MoveIn:  time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
				MoveOut: time.Date(2026, 3, 1, 15, 0, 0, 0, time.UTC),
			},
			b: Booking{
				MoveIn:  time.Date(2026, 2, 1, 12, 0, 0, 0, time.UTC),
				MoveOut: time.Date(2026, 4, 1, 15, 0, 0, 0, time.UTC)},
			want: true},
		{name: "touching edges",
			a: Booking{
				MoveIn:  time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
				MoveOut: time.Date(2026, 2, 1, 12, 0, 0, 0, time.UTC),
			},
			b: Booking{
				MoveIn:  time.Date(2026, 2, 1, 12, 0, 0, 0, time.UTC),
				MoveOut: time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC),
			},
			want: false}, // a.MoveOut == b.MoveIn
		{name: "disjoint",
			a: Booking{
				MoveIn:  time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
				MoveOut: time.Date(2026, 2, 1, 15, 0, 0, 0, time.UTC),
			},
			b: Booking{
				MoveIn:  time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC),
				MoveOut: time.Date(2026, 4, 1, 15, 0, 0, 0, time.UTC),
			},
			want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp := OverLaps(tc.a, tc.b)
			if resp != tc.want {
				t.Errorf("OverLaps(%v) = %v, want %v", tc, resp, tc.want)
			}
		})
	}
}

func TestHasConflict(t *testing.T) {
	tests := []struct {
		name      string
		existing  []Booking
		candidate Booking
		want      bool
	}{
		{name: "no conflict",
			existing: []Booking{
				{
					UnitID:  1,
					MoveIn:  time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
					MoveOut: time.Date(2026, 2, 1, 15, 0, 0, 0, time.UTC),
				},
				{
					UnitID:  2,
					MoveIn:  time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC),
					MoveOut: time.Date(2026, 4, 1, 15, 0, 0, 0, time.UTC),
				}},
			candidate: Booking{
				UnitID:  3,
				MoveIn:  time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC),
				MoveOut: time.Date(2026, 4, 1, 15, 0, 0, 0, time.UTC),
			},
			want: false,
		}, {
			name: "conflict",
			existing: []Booking{
				{
					UnitID:  1,
					MoveIn:  time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
					MoveOut: time.Date(2026, 2, 1, 15, 0, 0, 0, time.UTC),
				},
			},
			candidate: Booking{
				UnitID:  1,
				MoveIn:  time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
				MoveOut: time.Date(2026, 2, 1, 15, 0, 0, 0, time.UTC),
			},
			want: true,
		}, {
			name: "different unit",
			existing: []Booking{
				{
					UnitID:  1,
					MoveIn:  time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
					MoveOut: time.Date(2026, 2, 1, 15, 0, 0, 0, time.UTC),
				}},
			candidate: Booking{
				UnitID:  3,
				MoveIn:  time.Date(2026, 2, 1, 12, 0, 0, 0, time.UTC),
				MoveOut: time.Date(2026, 3, 1, 15, 0, 0, 0, time.UTC),
			},
			want: false,
		}, {
			name: "same unit, no overlap",
			existing: []Booking{
				{
					UnitID:  1,
					MoveIn:  time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
					MoveOut: time.Date(2026, 2, 1, 15, 0, 0, 0, time.UTC),
				}},
			candidate: Booking{
				UnitID:  1,
				MoveIn:  time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC),
				MoveOut: time.Date(2026, 4, 1, 15, 0, 0, 0, time.UTC),
			},
			want: false,
		}}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := HasConflict(tc.existing, tc.candidate); got != tc.want {
				t.Errorf("HasConflict() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSortedByMoveIn(t *testing.T) {
	tests := []struct {
		name    string
		b       []Booking
		wantIDs []int
	}{
		{name: "shuffled → ascending",
			b: []Booking{
				{
					ID:     1,
					UnitID: 1,
					MoveIn: time.Date(2026, 1, 23, 12, 0, 0, 0, time.UTC),
				},
				{
					ID:     4,
					UnitID: 2,
					MoveIn: time.Date(2026, 3, 15, 12, 0, 0, 0, time.UTC),
				},
				{
					ID:     8,
					UnitID: 3,
					MoveIn: time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC),
				}},
			wantIDs: []int{1, 8, 4},
		}, {
			name: "already sorted",
			b: []Booking{
				{
					ID:     1,
					UnitID: 1,
					MoveIn: time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC),
				},
				{
					ID:     34,
					UnitID: 2,
					MoveIn: time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC),
				},
				{
					ID:     32,
					UnitID: 3,
					MoveIn: time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC),
				}},
			wantIDs: []int{1, 32, 34},
		}, {
			name: "original not mutated",
			b: []Booking{
				{
					ID:     13,
					UnitID: 1,
					MoveIn: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
				},
				{
					ID:     11,
					UnitID: 2,
					MoveIn: time.Date(2026, 2, 1, 12, 0, 0, 0, time.UTC),
				},
				{
					ID:     15,
					UnitID: 3,
					MoveIn: time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC),
				}},
			wantIDs: []int{13, 11, 15},
		}, {
			name:    "empty Bookings",
			b:       []Booking{},
			wantIDs: []int{},
		}}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := SortedByMoveIn(tc.b)
			gotIDs := make([]int, len(got))
			inputIDs := make([]int, len(tc.b))

			for i, bk := range got {
				gotIDs[i] = bk.ID
			}
			if !slices.Equal(gotIDs, tc.wantIDs) { // wantIDs []int{...}
				t.Errorf("order = %v, want %v", gotIDs, tc.wantIDs)
			}

			for i, bk := range tc.b {
				inputIDs[i] = bk.ID
			}
			if tc.name == "original not mutated" && !slices.Equal(inputIDs, []int{13, 11, 15}) { // исходный порядок
				t.Errorf("input mutated: %v", inputIDs)
			}
		})
	}
}

func TestFindByID(t *testing.T) {
	tests := []struct {
		name   string
		b      []Booking
		id     int
		wantOk bool
		wantID int
	}{
		{name: "found",
			b: []Booking{
				{ID: 1, UnitID: 1},
				{ID: 2, UnitID: 1},
				{ID: 3, UnitID: 5},
			},
			id:     3,
			wantID: 3,
			wantOk: true},
		{name: "not found",
			b: []Booking{
				{ID: 1, UnitID: 1},
				{ID: 2, UnitID: 1},
				{ID: 3, UnitID: 5},
			},
			id:     -1,
			wantID: 0,
			wantOk: false,
		},
		{name: "empty slice",
			b:      []Booking{},
			id:     1,
			wantID: 0,
			wantOk: false},
		{name: "duplicate IDs",
			b: []Booking{
				{ID: 1, UnitID: 1},
				{ID: 1, UnitID: 1},
				{ID: 3, UnitID: 5},
			},
			id:     1,
			wantID: 1,
			wantOk: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := FindByID(tc.b, tc.id)
			if ok != tc.wantOk {
				t.Fatalf("ok = %v, want %v", ok, tc.wantOk)
			}
			if !ok {
				return // не найдено — got сравнивать незачем
			}
			if got.ID != tc.wantID {
				t.Errorf("got ID %d, want %d", got.ID, tc.wantID)
			}
		})
	}
}
