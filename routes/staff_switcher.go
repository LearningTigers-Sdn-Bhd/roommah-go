package routes

import (
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

type propertyLink struct {
	Code      string
	Name      string
	Status    models.PropertyStatus
	GroupID   *int64
	GroupName *string
}

func staffSwitcher(r *web.Request, userID int64) []navItemProp {
	properties, err := db.Select[propertyLink](r, `
		select p.code,p.name,p.status,g.id as group_id,g.name as group_name
		from property_memberships pm join properties p on p.id=pm.property_id
		left join property_groups g on g.id=p.property_group_id
		where pm.user_id=? and pm.deactivated_at is null and p.status<>'suspended'
		order by p.name,p.id
	`, userID)
	if err != nil {
		return nil
	}
	liveGroups := map[int64]int{}
	for _, p := range properties {
		if p.GroupID != nil && p.Status == models.PropertyLive {
			liveGroups[*p.GroupID]++
		}
	}
	links := make([]navItemProp, 0, len(properties))
	seen := map[int64]bool{}
	for _, p := range properties {
		if p.GroupID == nil || liveGroups[*p.GroupID] < 2 || seen[*p.GroupID] {
			continue
		}
		seen[*p.GroupID] = true
		links = append(links, navItemProp{Label: "All properties", Href: fmt.Sprintf("/g/%d", *p.GroupID), Detail: *p.GroupName})
	}
	for _, p := range properties {
		links = append(links, navItemProp{Label: p.Name, Href: "/p/" + p.Code, Detail: p.Code})
	}
	return links
}
