package transport

import (
	"context"

	"go.laravel.com/date"

	"app/models"
)

type TransferBoard struct {
	Date date.Date `json:"date"`
	Legs []LegRow  `json:"legs"`
	Jobs []JobRow  `json:"jobs"`
}

func TransfersFor(ctx context.Context, prop *models.Property, day date.Date) (TransferBoard, error) {
	board := TransferBoard{Date: day}
	if err := requireMode(ctx, prop, models.TransportRoad); err != nil {
		return board, err
	}
	var err error
	if board.Legs, err = legRows(ctx, prop.ID, models.TransportRoad, day); err != nil {
		return board, err
	}
	board.Jobs, err = jobsOfDate(ctx, prop.ID, models.TransportRoad, day)
	return board, err
}
