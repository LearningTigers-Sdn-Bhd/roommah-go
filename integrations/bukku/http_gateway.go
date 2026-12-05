package bukku

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/httpclient"
	"go.laravel.com/numeric"
)

type HTTPGateway struct {
	live    string
	sandbox string
}

func NewHTTPGateway(live, sandbox string) *HTTPGateway {
	return &HTTPGateway{httpsBase(live), httpsBase(sandbox)}
}

func httpsBase(base string) string {
	u, err := url.Parse(strings.TrimSpace(base))
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return ""
	}
	return strings.TrimRight(u.String(), "/")
}

func (g *HTTPGateway) base(sandbox bool) string {
	if sandbox {
		return g.sandbox
	}
	return g.live
}

func (g *HTTPGateway) Available(sandbox bool) bool { return g.base(sandbox) != "" }

func (g *HTTPGateway) Accounts(ctx context.Context, c Credentials) (map[string]int64, error) {
	res, err := request(c).QueryParam("is_archived", "false").Get(ctx, g.base(c.Sandbox)+"/accounts")
	if err := check("accounts lookup", res, err); err != nil {
		return nil, err
	}
	type accountsResponse struct {
		Accounts []struct {
			ID   int64  `json:"id"`
			Code string `json:"code"`
		} `json:"accounts"`
	}
	data, err := res.JSON[accountsResponse]()
	if err != nil || data.Accounts == nil {
		return nil, &APIError{Operation: "accounts lookup"}
	}
	accounts := make(map[string]int64, len(data.Accounts))
	for _, account := range data.Accounts {
		if account.ID > 0 && account.Code != "" {
			accounts[account.Code] = account.ID
		}
	}
	return accounts, nil
}

type journalItem struct {
	Line        int          `json:"line"`
	AccountID   int64        `json:"account_id"`
	Description string       `json:"description"`
	Debit       *json.Number `json:"debit_amount"`
	Credit      *json.Number `json:"credit_amount"`
}

type journalRequest struct {
	Date         date.Date     `json:"date"`
	Currency     string        `json:"currency_code"`
	Reference    string        `json:"number2"`
	Description  string        `json:"description"`
	ExchangeRate int           `json:"exchange_rate"`
	Status       string        `json:"status"`
	Items        []journalItem `json:"journal_items"`
}

func (g *HTTPGateway) Push(ctx context.Context, c Credentials, journal Journal, accounts map[string]int64) (string, error) {
	input := journalRequest{Date: journal.Date, Currency: journal.Currency, Reference: journal.Reference,
		Description: "Roommah daily journal " + journal.Date.String(), ExchangeRate: 1, Status: "draft"}
	for i, line := range journal.Lines {
		id := accounts[line.AccountCode]
		if id <= 0 {
			return "", errors.New("A journal account is no longer available in Bukku.")
		}
		input.Items = append(input.Items, journalItem{i + 1, id, limitRunes(line.Description, 255), amount(line.Debit), amount(line.Credit)})
	}
	res, err := request(c).JSON(input).Post(ctx, g.base(c.Sandbox)+"/journal_entries")
	if err := check("journal push", res, err); err != nil {
		return "", err
	}
	type pushResponse struct {
		Transaction struct {
			ID int64 `json:"id"`
		} `json:"transaction"`
	}
	output, err := res.JSON[pushResponse]()
	if err != nil || output.Transaction.ID <= 0 {
		return "", &APIError{Operation: "journal push"}
	}
	return strconv.FormatInt(output.Transaction.ID, 10), nil
}

func (g *HTTPGateway) Find(ctx context.Context, c Credentials, d date.Date, reference string) (string, error) {
	const pageSize = 50
	for page := 1; ; page++ {
		query := url.Values{"search": {reference}, "date_from": {d.String()}, "date_to": {d.String()},
			"page": {strconv.Itoa(page)}, "page_size": {strconv.Itoa(pageSize)}}
		res, err := request(c).Query(query).Get(ctx, g.base(c.Sandbox)+"/journal_entries")
		if err := check("journal lookup", res, err); err != nil {
			return "", err
		}
		output, err := res.JSON[journalList]()
		if err != nil || output.Transactions == nil {
			return "", &APIError{Operation: "journal lookup"}
		}
		for _, journal := range output.Transactions {
			if journal.Reference == reference && journal.Date == d.String() && journal.ID > 0 {
				return strconv.FormatInt(journal.ID, 10), nil
			}
		}
		if len(output.Transactions) < pageSize || page*pageSize >= output.Paging.Total {
			return "", nil
		}
	}
}

type journalList struct {
	Paging struct {
		Total int `json:"total"`
	} `json:"paging"`
	Transactions []struct {
		ID        int64  `json:"id"`
		Reference string `json:"number2"`
		Date      string `json:"date"`
	} `json:"transactions"`
}

func request(c Credentials) *httpclient.Client {
	return httpclient.Timeout(25*time.Second).CheckRedirect(func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}).AcceptJSON().Token(c.Token).Header("Company-Subdomain", c.Subdomain)
}

func check(operation string, response *httpclient.Response, err error) error {
	if err != nil || response == nil {
		return &APIError{Operation: operation}
	}
	if !response.Successful() {
		return &APIError{Operation: operation, Status: response.Status}
	}
	return nil
}

func amount(v numeric.Decimal) *json.Number {
	if v.IsZero() {
		return nil
	}
	return new(json.Number(v.Round(2).String()))
}

func limitRunes(value string, max int) string {
	for i := range value {
		if max == 0 {
			return value[:i]
		}
		max--
	}
	return value
}
