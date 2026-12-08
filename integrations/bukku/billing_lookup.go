package bukku

import (
	"context"
	"net/url"
	"strconv"

	"app/models"
)

const billingPageSize = 50

type billingList[T any] struct {
	Paging struct {
		Total int `json:"total"`
	} `json:"paging"`
	Transactions []T `json:"transactions"`
	Contacts     []T `json:"contacts"`
}

func findBillingID[T any](ctx context.Context, c Credentials, endpoint, collection, operation string, query url.Values, match func(T) int64) (string, error) {
	query.Set("page_size", strconv.Itoa(billingPageSize))
	var id int64
	for page := 1; ; page++ {
		query.Set("page", strconv.Itoa(page))
		res, err := request(c).Query(query).Get(ctx, endpoint)
		if err := check(operation, res, err); err != nil {
			return "", err
		}
		data, err := res.JSON[billingList[T]]()
		rows := data.Transactions
		if collection == "contacts" {
			rows = data.Contacts
		}
		if err != nil || rows == nil {
			return "", &APIError{Operation: operation}
		}
		for _, row := range rows {
			if found := match(row); found > 0 {
				if id != 0 && id != found {
					return "", &APIError{Operation: operation}
				}
				id = found
			}
		}
		if len(rows) < billingPageSize || (data.Paging.Total > 0 && page*billingPageSize >= data.Paging.Total) {
			break
		}
	}
	if id == 0 {
		return "", nil
	}
	return strconv.FormatInt(id, 10), nil
}

func (g *HTTPGateway) FindCustomer(ctx context.Context, c Credentials, code string) (string, error) {
	type contact struct {
		ID   int64  `json:"id"`
		Code string `json:"contact_code"`
	}
	// The contacts list's search does not support contact codes.
	return findBillingID(ctx, c, g.base(c.Sandbox)+"/contacts", "contacts", "customer lookup", url.Values{}, func(row contact) int64 {
		if row.Code == code {
			return row.ID
		}
		return 0
	})
}

func (g *HTTPGateway) FindSale(ctx context.Context, c Credentials, kind models.AccountingDocumentKind, ref SaleReference) (string, error) {
	type sale struct {
		ID        int64  `json:"id"`
		ContactID int64  `json:"contact_id"`
		Number    string `json:"number2"`
		Date      string `json:"date"`
		Status    string `json:"status"`
	}
	query := url.Values{
		"search": {ref.Number}, "date_from": {ref.Date.String()}, "date_to": {ref.Date.String()},
		"contact_id": {strconv.FormatInt(ref.ContactID, 10)}, "status": {"ready"},
	}
	return findBillingID(ctx, c, g.base(c.Sandbox)+salesPath(kind), "transactions", "company document lookup", query, func(row sale) int64 {
		if row.ContactID == ref.ContactID && row.Number == ref.Number && row.Date == ref.Date.String() && row.Status == "ready" {
			return row.ID
		}
		return 0
	})
}
