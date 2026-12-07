package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/tonkago/tonkago/site"
)

func contactPage(_ context.Context, request site.PageRequest) (map[string]any, error) {
	return map[string]any{"Submitted": request.Query.Get("submitted") == "1"}, nil
}

func contactForm(ctx context.Context, request site.FormRequest) (site.FormResult, error) {
	name := strings.TrimSpace(request.Values.Get("name"))
	email := strings.TrimSpace(request.Values.Get("email"))
	message := strings.TrimSpace(request.Values.Get("message"))
	errors := map[string]string{}
	if name == "" || utf8.RuneCountInString(name) > 100 {
		errors["name"] = "Bitte einen Namen mit höchstens 100 Zeichen eingeben."
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 254 {
		errors["email"] = "Bitte eine gültige E-Mail-Adresse eingeben."
	}
	if message == "" || utf8.RuneCountInString(message) > 2000 {
		errors["message"] = "Bitte eine Nachricht mit höchstens 2000 Zeichen eingeben."
	}
	if len(errors) > 0 {
		return site.FormResult{Errors: errors}, nil
	}
	if request.Objects == nil {
		return site.FormResult{}, fmt.Errorf("object creator unavailable")
	}
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return site.FormResult{}, fmt.Errorf("generate object key: %w", err)
	}
	_, err = request.Objects.Create(ctx, site.NewObject{
		Key: "contact-" + hex.EncodeToString(random), ClassKey: "demo_contact",
		Data: map[string]any{"name": name, "email": email, "message": message},
	})
	if err != nil {
		return site.FormResult{}, fmt.Errorf("create contact object: %w", err)
	}
	return site.FormResult{Redirect: request.RequestPath + "?submitted=1"}, nil
}
