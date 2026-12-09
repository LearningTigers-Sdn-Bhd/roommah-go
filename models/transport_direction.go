package models

type TransportDirection string

const (
	DirectionIn  TransportDirection = "in"
	DirectionOut TransportDirection = "out"
)

func (d TransportDirection) Valid() bool { return d == DirectionIn || d == DirectionOut }

func (d TransportDirection) Label(m TransportMode) string {
	word := " in"
	if d == DirectionOut {
		word = " out"
	}
	if m == TransportBoat {
		return "Boat" + word
	}
	return "Transfer" + word
}
