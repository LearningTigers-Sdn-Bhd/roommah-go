package inventory

import (
	"errors"

	"go.laravel.com/date"
)

var (
	ErrOnlineStayDates = errors.New("Choose arrival within the next six months and a stay of 1 to 30 nights.")
	ErrOnlineStayParty = errors.New("This unit type cannot accommodate your party. Choose another unit type or change the number of guests.")
)

func ValidateOnlineStay(today, arrival, departure date.Date, adults, children int) error {
	if arrival.Before(today) || arrival.After(today.AddMonths(6)) ||
		!departure.After(arrival) || arrival.DaysUntil(departure) > 30 {
		return ErrOnlineStayDates
	}
	if adults < 1 || adults > 50 || children < 0 || children > 50 {
		return ErrOnlineStayParty
	}
	return nil
}
