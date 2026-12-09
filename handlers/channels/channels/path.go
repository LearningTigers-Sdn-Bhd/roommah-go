package channels

import (
	"context"

	"app/guards"
)

func Path(ctx context.Context) string {
	code := guards.CurrentProperty(ctx).Code
	if guards.IsAdminPropertyScope(ctx) {
		return "/admin/properties/" + code + "/channels"
	}
	return "/p/" + code + "/settings/channels"
}
