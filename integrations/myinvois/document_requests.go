package myinvois

import (
	"context"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

func (g *HTTPGateway) Status(ctx context.Context, c Credentials, token, uid, uuid string) (DocumentStatus, error) {
	if uid == "" {
		return g.details(ctx, c, token, uuid)
	}
	endpoint := g.base(c.Sandbox) + "/api/v1.0/documentsubmissions/" + url.PathEscape(uid)
	res, err := request(token).Get(ctx, endpoint)
	if err := check("status", res, err); err != nil {
		return DocumentStatus{}, err
	}
	var output struct {
		Documents []DocumentStatus `json:"documentSummary"`
	}
	output, err = res.JSON[struct {
		Documents []DocumentStatus `json:"documentSummary"`
	}]()
	if err == nil {
		for _, doc := range output.Documents {
			if doc.UUID == uuid {
				return doc, nil
			}
		}
	}
	return DocumentStatus{}, &APIError{Operation: "status"}
}

func (g *HTTPGateway) Find(ctx context.Context, c Credentials, token, number string, issuedAt time.Time) (DocumentStatus, error) {
	res, err := request(token).Query(url.Values{
		"searchQuery": {number}, "invoiceDirection": {"Sent"}, "pageSize": {"100"},
		"issueDateFrom": {issuedAt.UTC().Add(-time.Minute).Format(time.RFC3339)},
		"issueDateTo":   {issuedAt.UTC().Add(time.Minute).Format(time.RFC3339)},
	}).Get(ctx, g.base(c.Sandbox)+"/api/v1.0/documents/search")
	if err := check("lookup", res, err); err != nil {
		return DocumentStatus{}, err
	}
	type output struct {
		Documents []DocumentStatus `json:"result"`
	}
	body, err := res.JSON[output]()
	if err != nil {
		return DocumentStatus{}, &APIError{Operation: "lookup"}
	}
	for _, doc := range body.Documents {
		if doc.Number == number {
			return doc, nil
		}
	}
	return DocumentStatus{}, nil
}

func (g *HTTPGateway) Cancel(ctx context.Context, c Credentials, token, uuid, reason string) error {
	res, err := request(token).JSON(map[string]string{"status": "cancelled", "reason": reason}).
		Put(ctx, g.base(c.Sandbox)+"/api/v1.0/documents/state/"+url.PathEscape(uuid)+"/state")
	if err := check("cancellation", res, err); err != nil {
		return err
	}
	output, err := res.JSON[DocumentStatus]()
	if err != nil || output.UUID != uuid || !strings.EqualFold(output.Status, "cancelled") {
		return &APIError{Operation: "cancellation"}
	}
	return nil
}

func (g *HTTPGateway) details(ctx context.Context, c Credentials, token, uuid string) (DocumentStatus, error) {
	return g.getDetails(ctx, request(token), g.base(c.Sandbox)+"/api/v1.0/documents/"+url.PathEscape(uuid)+"/details")
}

func (g *HTTPGateway) getDetails(ctx context.Context, req *httpclient.Client, endpoint string) (DocumentStatus, error) {
	res, err := req.Get(ctx, endpoint)
	if err := check("status", res, err); err != nil {
		return DocumentStatus{}, err
	}
	status, err := res.JSON[DocumentStatus]()
	if err != nil {
		return DocumentStatus{}, &APIError{Operation: "status"}
	}
	return status, nil
}
