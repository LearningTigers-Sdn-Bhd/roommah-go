package ledger

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

const companyAtUpload = `exists(select 1 from company_users u where u.property_id = p.property_id
	and u.company_id = ? and u.user_id = p.uploaded_by and u.accepted_at <= p.created_at
	and (u.revoked_at is null or u.revoked_at > p.created_at))`

func PortalBookingProofs(ctx context.Context, propertyID, companyID, groupID int64) ([]models.PaymentProof, error) {
	rows, err := db.Select[models.PaymentProof](ctx, "select p.* from payment_proofs p where p.property_id = ? "+
		"and p.stay_group_id = ? and "+companyAtUpload+" order by p.id desc", propertyID, groupID, companyID)
	for i := range rows {
		rows[i].StatusLabel = rows[i].Status.Label()
	}
	return rows, err
}

func PortalBookingProof(ctx context.Context, propertyID, companyID, groupID, proofID int64) (models.PaymentProof, error) {
	return db.SelectOne[models.PaymentProof](ctx, "select p.* from payment_proofs p where p.property_id = ? "+
		"and p.stay_group_id = ? and p.id = ? and "+companyAtUpload, propertyID, groupID, proofID, companyID)
}

func PortalBookingSlips(ctx context.Context, propertyID, companyID, groupID int64) ([]models.PaymentProof, error) {
	rows, err := db.Select[models.PaymentProof](ctx, `
		select p.* from payment_proofs p
		join ar_invoices a on a.property_id = p.property_id and a.company_id = p.company_id and a.id = p.ar_invoice_id
		join folios f on f.property_id = a.property_id and f.id = a.folio_id
		left join stays s on s.property_id = f.property_id and s.id = f.stay_id
		where p.property_id = ? and p.company_id = ?
		and (f.master_stay_group_id = ? or f.third_party_stay_group_id = ? or s.stay_group_id = ?)
		order by p.id desc`, propertyID, companyID, groupID, groupID, groupID)
	for i := range rows {
		rows[i].StatusLabel = rows[i].Status.Label()
	}
	return rows, err
}
