package curlec

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

var ErrNotConfigured = errors.New("Online payments are off: Curlec keys are not set.")

type CreateOrderInput struct {
	AmountSen int64             `json:"amount"`
	Currency  string            `json:"currency"`
	Receipt   string            `json:"receipt"`
	Notes     map[string]string `json:"notes,omitempty"`
}

type Order struct {
	ID       string `json:"id"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
	Status   string `json:"status"`
}

type Payment struct {
	ID       string `json:"id"`
	OrderID  string `json:"order_id"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
	Status   string `json:"status"`
	Captured bool   `json:"captured"`
}

type CreateRefundInput struct {
	PaymentID string
	AmountSen int64
	Receipt   string
	Notes     map[string]string
}

type Refund struct {
	ID        string `json:"id"`
	PaymentID string `json:"payment_id"`
	Amount    int64  `json:"amount"`
	Status    string `json:"status"`
	RawBody   string `json:"-"`
}

type Gateway interface {
	CreateOrder(ctx context.Context, input CreateOrderInput) (Order, error)
	FetchPayment(ctx context.Context, paymentID string) (Payment, error)
	Refund(ctx context.Context, input CreateRefundInput) (Refund, error)
}

type HTTPGateway struct {
	client *httpclient.Client
	ready  bool
}

func NewHTTPGateway(baseURL, keyID, keySecret string) *HTTPGateway {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" {
		base = "https://api.razorpay.com"
	}
	id := strings.TrimSpace(keyID)
	secret := strings.TrimSpace(keySecret)
	if id == "" || secret == "" {
		return &HTTPGateway{ready: false}
	}

	c := httpclient.BaseURL(base).
		BasicAuth(id, secret).
		AcceptJSON().
		Timeout(15 * time.Second).
		EnsureSuccessful()
	return &HTTPGateway{client: c, ready: true}
}

func (g *HTTPGateway) CreateOrder(ctx context.Context, input CreateOrderInput) (Order, error) {
	if !g.ready {
		return Order{}, ErrNotConfigured
	}
	res, err := g.client.JSON(input).Post(ctx, "/v1/orders")
	if err != nil {
		return Order{}, fmt.Errorf("curlec create order: %w", err)
	}
	order, err := res.JSON[Order]()
	if err != nil {
		return Order{}, fmt.Errorf("curlec decode order: %w", err)
	}
	if strings.TrimSpace(order.ID) == "" {
		return Order{}, errors.New("curlec returned an empty order id")
	}
	return order, nil
}

func (g *HTTPGateway) FetchPayment(ctx context.Context, paymentID string) (Payment, error) {
	if !g.ready {
		return Payment{}, ErrNotConfigured
	}
	res, err := g.client.URLParameters("id", strings.TrimSpace(paymentID)).Get(ctx, "/v1/payments/{id}")
	if err != nil {
		return Payment{}, fmt.Errorf("curlec fetch payment: %w", err)
	}
	pay, err := res.JSON[Payment]()
	if err != nil {
		return Payment{}, fmt.Errorf("curlec decode payment: %w", err)
	}
	return pay, nil
}

func (g *HTTPGateway) Refund(ctx context.Context, input CreateRefundInput) (Refund, error) {
	if !g.ready {
		return Refund{}, ErrNotConfigured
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
		return Refund{}, fmt.Errorf("curlec create refund: %w", err)
	}
	refund, err := res.JSON[Refund]()
	if err != nil {
		return Refund{}, fmt.Errorf("curlec decode refund: %w", err)
	}
	refund.RawBody = res.Text()
	return refund, nil
}
