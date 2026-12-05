package bukku

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type Gateway interface {
	Available(sandbox bool) bool
	Accounts(context.Context, Credentials) (map[string]int64, error)
	Push(context.Context, Credentials, Journal, map[string]int64) (string, error)
	Find(context.Context, Credentials, date.Date, string) (string, error)
}

type Credentials struct {
	Token     string
	Subdomain string
	Sandbox   bool
}

type Line struct {
	AccountCode string
	Description string
	Debit       numeric.Decimal
	Credit      numeric.Decimal
}

type Journal struct {
	Date      date.Date
	Currency  string
	Reference string
	Lines     []Line
}

type APIError struct {
	Operation string
	Status    int
}

func (e *APIError) Error() string {
	if e.Status == 0 {
		return fmt.Sprintf("Bukku %s could not be confirmed.", e.Operation)
	}
	return fmt.Sprintf("Bukku %s returned HTTP %d.", e.Operation, e.Status)
}

func Definitive(err error) bool {
	var providerError *APIError
	return errors.As(err, &providerError) && providerError.Status >= 400 && providerError.Status < 500 &&
		providerError.Status != 408 && providerError.Status != 409 && providerError.Status != 425 && providerError.Status != 429
}
