package access

import (
	"net/netip"
	"strings"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/guards"
	"app/models"
)

func RecordSignInByEmail(r *web.Request, email string, result models.SignInResult) error {
	user, err := model.Query[models.User]().WhereEq("email", email).First(r)
	if db.IsNotFound(err) {
		return RecordSignIn(r, nil, result)
	}
	if err != nil {
		return err
	}
	return RecordSignIn(r, &user, result)
}

func RecordSignIn(r *web.Request, user *models.User, result models.SignInResult) error {
	browser, os := signInDevice(r.UserAgent())
	event := models.SignInEvent{Result: result, Browser: browser, OS: os, OccurredAt: date.Now(r)}
	if user != nil {
		event.UserID = &user.ID
	}
	if ip, err := netip.ParseAddr(r.IP()); err == nil {
		sealed, err := crypt.EncryptString(r, ip.String())
		if err != nil {
			return err
		}
		event.EncryptedIP = sealed
	}
	if result == models.SignInSucceeded {
		event.LastActiveAt = new(event.OccurredAt)
	}
	if err := model.Create(r, &event); err != nil {
		return err
	}
	if result == models.SignInSucceeded {
		guards.RememberSignInEvent(r, event.ID)
	}
	return nil
}

func signInDevice(agent string) (string, string) {
	browser := deviceLabel(agent, [][2]string{
		{"Edg", "Edge"}, {"OPR/", "Opera"}, {"SamsungBrowser", "Samsung Internet"},
		{"Firefox/", "Firefox"}, {"FxiOS/", "Firefox"}, {"Chrome/", "Chrome"},
		{"CriOS/", "Chrome"}, {"Safari/", "Safari"},
	})
	os := deviceLabel(agent, [][2]string{
		{"Android", "Android"}, {"iPhone", "iOS"}, {"iPad", "iOS"},
		{"Windows", "Windows"}, {"Macintosh", "macOS"}, {"Linux", "Linux"},
	})
	return browser, os
}

func deviceLabel(agent string, values [][2]string) string {
	for _, value := range values {
		if strings.Contains(agent, value[0]) {
			return value[1]
		}
	}
	return "Unknown"
}
