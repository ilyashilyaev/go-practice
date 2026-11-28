package bookings

import (
	"slices"
	"time"
)

type Booking struct {
	ID      int
	UnitID  int
	MoveIn  time.Time
	MoveOut time.Time
}

func SortedByMoveIn(b []Booking) []Booking {
	sorted := slices.Clone(b) // копия, оригинал не трогаем
	slices.SortFunc(sorted, func(x, y Booking) int {
		return x.MoveIn.Compare(y.MoveIn)
	})
	return sorted
}

func FindByID(b []Booking, id int) (Booking, bool) {
	for _, booking := range b {
		if booking.ID == id {
			return booking, true
		}
	}
	return Booking{}, false
}

func OverLaps(a, b Booking) bool {
	return a.MoveIn.Before(b.MoveOut) && b.MoveIn.Before(a.MoveOut)
}

func HasConflict(existing []Booking, candidate Booking) bool {
	for _, b := range existing {
		if b.UnitID == candidate.UnitID && OverLaps(candidate, b) {
			return true
		}
	}
	return false
}
