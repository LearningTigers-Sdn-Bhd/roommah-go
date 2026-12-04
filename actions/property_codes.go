package actions

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
)

func IssuePropertyCode(ctx context.Context, prefix string) (string, error) {
	clean := strings.ToUpper(strings.TrimSpace(prefix))
	if len(clean) != 2 {
		clean = "RM"
	}

	next, err := db.SelectOne[int64](ctx, `
		insert into property_code_counters (prefix, last_number)
		values (?, 1101)
		on conflict (prefix)
		do update set last_number = property_code_counters.last_number + 1
		returning last_number
	`, clean)
	if err != nil {
		return "", fmt.Errorf("issue property code: %w", err)
	}

	return fmt.Sprintf("%s%d", clean, next), nil
}
