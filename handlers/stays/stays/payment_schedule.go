package stays

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

func paymentScheduleProps(r *web.Request, prop *models.Property, stay models.Stay, props inertia.Props) error {
	if stay.StayGroupID != nil {
		group, err := ledger.FindStayGroup(r, prop.ID, *stay.StayGroupID)
		if err != nil {
			return err
		}
		schedule, err := ledger.ViewReservationPaymentSchedule(r, prop, group)
		if err != nil {
			return err
		}
		props["agentBill"] = schedule.Bill
		props["paymentSchedule"] = schedule
		props["companyId"] = group.CompanyID
	}
	if guards.HasPermission(r, models.PermReservationsManage) {
		companies, err := ledger.BookingCompanyOptions(r, prop.ID)
		if err != nil {
			return err
		}
		props["companies"] = companies
		props["companyUrl"] = fmt.Sprintf("/p/%s/stays/%d/company", prop.Code, stay.ID)
	}
	return nil
}
