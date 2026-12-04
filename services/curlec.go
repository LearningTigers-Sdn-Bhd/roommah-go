package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

var ErrCurlecGatewayNotConfigured = errors.New("Online payments are off: Curlec keys are not set.")

type CurlecCreateOrderInput struct {
	AmountSen int64             `json:"amount"`
	Currency  string            `json:"currency"`
	Receipt   string            `json:"receipt"`
	Notes     map[string]string `json:"notes,omitempty"`
}

type CurlecGatewayOrder struct {
	ID       string `json:"id"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
	Status   string `json:"status"`
}

type CurlecGatewayPayment struct {
	ID       string `json:"id"`
	OrderID  string `json:"order_id"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
	Status   string `json:"status"`
	Captured bool   `json:"captured"`
}

type CurlecCreateRefundInput struct {
	PaymentID string
	AmountSen int64
	Receipt   string
	Notes     map[string]string
}

type CurlecGatewayRefund struct {
	ID        string `json:"id"`
	PaymentID string `json:"payment_id"`
	Amount    int64  `json:"amount"`
	Status    string `json:"status"`
	RawBody   string `json:"-"`
}

type CurlecGateway interface {
	CreateOrder(ctx context.Context, input CurlecCreateOrderInput) (CurlecGatewayOrder, error)
	FetchPayment(ctx context.Context, paymentID string) (CurlecGatewayPayment, error)
	Refund(ctx context.Context, input CurlecCreateRefundInput) (CurlecGatewayRefund, error)
}

type HTTPCurlecGateway struct {
	client *httpclient.Client
	ready  bool
}

func NewHTTPCurlecGateway(baseURL, keyID, keySecret string) *HTTPCurlecGateway {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" {
		base = "https://api.razorpay.com"
	}
	id := strings.TrimSpace(keyID)
	secret := strings.TrimSpace(keySecret)
	if id == "" || secret == "" {
		return &HTTPCurlecGateway{ready: false}
	}

	c := httpclient.BaseURL(base).
		BasicAuth(id, secret).
		AcceptJSON().
		Timeout(15 * time.Second).
		EnsureSuccessful()
	return &HTTPCurlecGateway{client: c, ready: true}
}

func (g *HTTPCurlecGateway) CreateOrder(ctx context.Context, input CurlecCreateOrderInput) (CurlecGatewayOrder, error) {
	if !g.ready {
		return CurlecGatewayOrder{}, ErrCurlecGatewayNotConfigured
	}
	res, err := g.client.JSON(input).Post(ctx, "/v1/orders")
	if err != nil {
		return CurlecGatewayOrder{}, fmt.Errorf("curlec create order: %w", err)
	}
	order, err := res.JSON[CurlecGatewayOrder]()
	if err != nil {
		return CurlecGatewayOrder{}, fmt.Errorf("curlec decode order: %w", err)
	}
	if strings.TrimSpace(order.ID) == "" {
		return CurlecGatewayOrder{}, errors.New("curlec returned an empty order id")
	}
	return order, nil
}

func (g *HTTPCurlecGateway) FetchPayment(ctx context.Context, paymentID string) (CurlecGatewayPayment, error) {
	if !g.ready {
		return CurlecGatewayPayment{}, ErrCurlecGatewayNotConfigured
	}
	res, err := g.client.URLParameters("id", strings.TrimSpace(paymentID)).Get(ctx, "/v1/payments/{id}")
	if err != nil {
		return CurlecGatewayPayment{}, fmt.Errorf("curlec fetch payment: %w", err)
	}
	pay, err := res.JSON[CurlecGatewayPayment]()
	if err != nil {
		return CurlecGatewayPayment{}, fmt.Errorf("curlec decode payment: %w", err)
	}
	return pay, nil
}

func (g *HTTPCurlecGateway) Refund(ctx context.Context, input CurlecCreateRefundInput) (CurlecGatewayRefund, error) {
	if !g.ready {
		return CurlecGatewayRefund{}, ErrCurlecGatewayNotConfigured
	}
	body := map[string]any{
		"amount":  input.AmountSen,
		"receipt": input.Receipt,
		"notes":   input.Notes,
	}
	res, err := g.client.
		URLParameters("id", strings.TrimSpace(input.PaymentID)).
		JSON(body).
		Post(ctx, "/v1/payments/{id}/refund")
	if err != nil {
		return CurlecGatewayRefund{}, fmt.Errorf("curlec create refund: %w", err)
	}
	refund, err := res.JSON[CurlecGatewayRefund]()
	if err != nil {
		return CurlecGatewayRefund{}, fmt.Errorf("curlec decode refund: %w", err)
	}
	refund.RawBody = res.Text()
	return refund, nil
}
