package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/httpclient"
)

var ErrTTLockNotConfigured = errors.New("Door locks are off: TTLock keys are not set.")

type TTLockError struct {
	Code        int
	Message     string
	Description string
}

func (e *TTLockError) Error() string {
	if e.Description != "" {
		return fmt.Sprintf("ttlock error %d: %s", e.Code, e.Description)
	}
	if e.Message != "" {
		return fmt.Sprintf("ttlock error %d: %s", e.Code, e.Message)
	}
	return fmt.Sprintf("ttlock error %d", e.Code)
}

func (e *TTLockError) IsPermanent() bool {
	return e.Code == -3009 || e.Code == 10004 || e.Code == -2032
}

type TTLockTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

type TTLockDevice struct {
	LockID           int64  `json:"lockId"`
	LockAlias        string `json:"lockAlias"`
	LockName         string `json:"lockName"`
	ElectricQuantity int    `json:"electricQuantity"`
	HasGateway       int    `json:"hasGateway"`
}

type TTLockPasscodeResponse struct {
	KeyboardPwd   string `json:"keyboardPwd"`
	KeyboardPwdID int64  `json:"keyboardPwdId"`
}

type TTLockGateway interface {
	Authenticate(ctx context.Context, username, passwordMD5 string) (TTLockTokenResponse, error)
	RefreshToken(ctx context.Context, refreshToken string) (TTLockTokenResponse, error)
	ListLocks(ctx context.Context, accessToken string, pageNo, pageSize int) ([]TTLockDevice, error)
	GetGeneratedPasscode(ctx context.Context, accessToken string, lockID int64, name string, startMs, endMs int64) (TTLockPasscodeResponse, error)
	GetDeletePasscode(ctx context.Context, accessToken string, lockID int64) (string, error)
	AddCustomPasscode(ctx context.Context, accessToken string, lockID int64, code, name string, startMs, endMs int64) (int64, error)
	ChangePasscodeWindow(ctx context.Context, accessToken string, lockID, passcodeID int64, code string, startMs, endMs int64) error
	DeletePasscode(ctx context.Context, accessToken string, lockID, passcodeID int64) error
	Unlock(ctx context.Context, accessToken string, lockID int64) error
}

type HTTPTTLockGateway struct {
	client       *httpclient.Client
	remoteClient *httpclient.Client
	clientID     string
	clientSecret string
	ready        bool
}

func NewHTTPTTLockGateway(baseURL, clientID, clientSecret string) *HTTPTTLockGateway {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" {
		base = "https://euapi.ttlock.com"
	}
	id := strings.TrimSpace(clientID)
	sec := strings.TrimSpace(clientSecret)
	if id == "" || sec == "" {
		return &HTTPTTLockGateway{ready: false}
	}
	return &HTTPTTLockGateway{
		client:       httpclient.BaseURL(base).AcceptJSON().Timeout(15 * time.Second),
		remoteClient: httpclient.BaseURL(base).AcceptJSON().Timeout(35 * time.Second),
		clientID:     id,
		clientSecret: sec,
		ready:        true,
	}
}

func (g *HTTPTTLockGateway) Authenticate(ctx context.Context, username, passwordMD5 string) (TTLockTokenResponse, error) {
	if !g.ready {
		return TTLockTokenResponse{}, ErrTTLockNotConfigured
	}
	form := url.Values{
		"clientId":     {g.clientID},
		"clientSecret": {g.clientSecret},
		"username":     {strings.TrimSpace(username)},
		"password":     {strings.ToLower(strings.TrimSpace(passwordMD5))},
	}
	body, err := g.postForm(ctx, g.client, "/oauth2/token", form)
	if err != nil {
		return TTLockTokenResponse{}, err
	}
	var out TTLockTokenResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return TTLockTokenResponse{}, fmt.Errorf("decode ttlock token: %w", err)
	}
	if strings.TrimSpace(out.AccessToken) == "" {
		return TTLockTokenResponse{}, errors.New("ttlock returned an empty access token")
	}
	return out, nil
}

func (g *HTTPTTLockGateway) RefreshToken(ctx context.Context, refreshToken string) (TTLockTokenResponse, error) {
	if !g.ready {
		return TTLockTokenResponse{}, ErrTTLockNotConfigured
	}
	form := url.Values{
		"clientId":      {g.clientID},
		"clientSecret":  {g.clientSecret},
		"grant_type":    {"refresh_token"},
		"refresh_token": {strings.TrimSpace(refreshToken)},
	}
	body, err := g.postForm(ctx, g.client, "/oauth2/token", form)
	if err != nil {
		return TTLockTokenResponse{}, err
	}
	var out TTLockTokenResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return TTLockTokenResponse{}, fmt.Errorf("decode ttlock refresh token: %w", err)
	}
	return out, nil
}

func (g *HTTPTTLockGateway) ListLocks(ctx context.Context, accessToken string, pageNo, pageSize int) ([]TTLockDevice, error) {
	form := g.authedForm(ctx, accessToken)
	form.Set("pageNo", strconv.Itoa(max(1, pageNo)))
	form.Set("pageSize", strconv.Itoa(max(1, pageSize)))
	body, err := g.postForm(ctx, g.client, "/v3/lock/list", form)
	if err != nil {
		return nil, err
	}
	var env struct {
		List []TTLockDevice `json:"list"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, fmt.Errorf("decode ttlock lock list: %w", err)
	}
	return env.List, nil
}

func (g *HTTPTTLockGateway) GetGeneratedPasscode(ctx context.Context, accessToken string, lockID int64, name string, startMs, endMs int64) (TTLockPasscodeResponse, error) {
	form := g.authedForm(ctx, accessToken)
	form.Set("lockId", strconv.FormatInt(lockID, 10))
	form.Set("keyboardPwdType", "3")
	form.Set("keyboardPwdName", name)
	form.Set("startDate", strconv.FormatInt(startMs, 10))
	form.Set("endDate", strconv.FormatInt(endMs, 10))
	body, err := g.postForm(ctx, g.client, "/v3/keyboardPwd/get", form)
	if err != nil {
		return TTLockPasscodeResponse{}, err
	}
	var out TTLockPasscodeResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return TTLockPasscodeResponse{}, fmt.Errorf("decode ttlock passcode: %w", err)
	}
	if strings.TrimSpace(out.KeyboardPwd) == "" {
		return TTLockPasscodeResponse{}, errors.New("ttlock returned an empty passcode")
	}
	return out, nil
}

func (g *HTTPTTLockGateway) GetDeletePasscode(ctx context.Context, accessToken string, lockID int64) (string, error) {
	form := g.authedForm(ctx, accessToken)
	form.Set("lockId", strconv.FormatInt(lockID, 10))
	form.Set("keyboardPwdType", "4")
	body, err := g.postForm(ctx, g.client, "/v3/keyboardPwd/get", form)
	if err != nil {
		return "", err
	}
	var out TTLockPasscodeResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return "", fmt.Errorf("decode ttlock delete passcode: %w", err)
	}
	return strings.TrimSpace(out.KeyboardPwd), nil
}

func (g *HTTPTTLockGateway) AddCustomPasscode(ctx context.Context, accessToken string, lockID int64, code, name string, startMs, endMs int64) (int64, error) {
	form := g.authedForm(ctx, accessToken)
	form.Set("lockId", strconv.FormatInt(lockID, 10))
	form.Set("keyboardPwd", code)
	form.Set("keyboardPwdName", name)
	form.Set("startDate", strconv.FormatInt(startMs, 10))
	form.Set("endDate", strconv.FormatInt(endMs, 10))
	form.Set("addType", "2")
	body, err := g.postForm(ctx, g.remoteClient, "/v3/keyboardPwd/add", form)
	if err != nil {
		return 0, err
	}
	var out TTLockPasscodeResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return 0, fmt.Errorf("decode ttlock add passcode: %w", err)
	}
	return out.KeyboardPwdID, nil
}

func (g *HTTPTTLockGateway) ChangePasscodeWindow(ctx context.Context, accessToken string, lockID, passcodeID int64, code string, startMs, endMs int64) error {
	form := g.authedForm(ctx, accessToken)
	form.Set("lockId", strconv.FormatInt(lockID, 10))
	form.Set("keyboardPwdId", strconv.FormatInt(passcodeID, 10))
	form.Set("newKeyboardPwd", code)
	form.Set("startDate", strconv.FormatInt(startMs, 10))
	form.Set("endDate", strconv.FormatInt(endMs, 10))
	form.Set("changeType", "2")
	_, err := g.postForm(ctx, g.remoteClient, "/v3/keyboardPwd/change", form)
	return err
}

func (g *HTTPTTLockGateway) DeletePasscode(ctx context.Context, accessToken string, lockID, passcodeID int64) error {
	form := g.authedForm(ctx, accessToken)
	form.Set("lockId", strconv.FormatInt(lockID, 10))
	form.Set("keyboardPwdId", strconv.FormatInt(passcodeID, 10))
	form.Set("deleteType", "2")
	_, err := g.postForm(ctx, g.remoteClient, "/v3/keyboardPwd/delete", form)
	return err
}

func (g *HTTPTTLockGateway) Unlock(ctx context.Context, accessToken string, lockID int64) error {
	form := g.authedForm(ctx, accessToken)
	form.Set("lockId", strconv.FormatInt(lockID, 10))
	_, err := g.postForm(ctx, g.remoteClient, "/v3/lock/unlock", form)
	return err
}

func (g *HTTPTTLockGateway) authedForm(ctx context.Context, accessToken string) url.Values {
	return url.Values{
		"clientId":    {g.clientID},
		"accessToken": {strings.TrimSpace(accessToken)},
		"date":        {strconv.FormatInt(date.Now(ctx).UnixMilli(), 10)},
	}
}

func (g *HTTPTTLockGateway) postForm(ctx context.Context, c *httpclient.Client, path string, form url.Values) ([]byte, error) {
	if !g.ready {
		return nil, ErrTTLockNotConfigured
	}
	res, err := c.Form(form).Post(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("ttlock request %s: %w", path, err)
	}
	if !res.Successful() {
		return nil, &TTLockError{Code: res.Status, Message: strings.TrimSpace(res.Text())}
	}
	var errEnv struct {
		ErrCode     int    `json:"errcode"`
		ErrMsg      string `json:"errmsg"`
		Description string `json:"description"`
	}
	if json.Unmarshal(res.Body, &errEnv) == nil && errEnv.ErrCode != 0 {
		return nil, &TTLockError{Code: errEnv.ErrCode, Message: errEnv.ErrMsg, Description: errEnv.Description}
	}
	return res.Body, nil
}
