package brevo_test

import (
	"encoding/json"
	"errors"
	"net/url"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-brevo"
)

func newApp(t *testing.T) (*laraveltest.Client, *httpclienttest.Fake) {
	t.Helper()
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{brevo.New()}}, laraveltest.Env(map[string]string{
		"BREVO_API_KEY": "key",
	}))
	return client, httpclienttest.New(client)
}

func sameJSON(got []byte, want string) bool {
	var a, b any
	return json.Unmarshal(got, &a) == nil && json.Unmarshal([]byte(want), &b) == nil && reflect.DeepEqual(a, b)
}

func TestCallsTheAPI(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"messageId": "m1"}))
	ctx := client.Context()
	b := brevo.From(ctx)
	if _, err := b.Contacts().List(ctx, url.Values{"limit": {"10"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Contacts().Get(ctx, "ann@acme.com"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Lists().AddContacts(ctx, 7, "ann@acme.com"); err != nil {
		t.Fatal(err)
	}
	res, err := b.SendEmail(ctx, brevo.Email{
		SenderEmail: "no-reply@acme.com", SenderName: "Acme", To: []string{"ann@acme.com"},
		Subject: "Hi", HTMLContent: "<p>Hi</p>", ReplyTo: "help@acme.com",
	})
	if err != nil || res["messageId"] != "m1" {
		t.Fatalf("send = %v %v", res, err)
	}
	if _, err := b.Campaigns().SendNow(ctx, 3); err != nil {
		t.Fatal(err)
	}

	sent := fake.Sent()
	if sent[0].URL != "https://api.brevo.com/v3/contacts?limit=10&offset=0" || sent[0].Header.Get("api-key") != "key" {
		t.Errorf("list = %s %v", sent[0].URL, sent[0].Header)
	}
	if sent[1].URL != "https://api.brevo.com/v3/contacts/ann@acme.com" {
		t.Errorf("get = %s", sent[1].URL)
	}
	if !sameJSON(sent[2].Body, `{"emails":["ann@acme.com"]}`) {
		t.Errorf("add = %s", sent[2].Body)
	}
	if !sameJSON(sent[3].Body, `{"sender":{"email":"no-reply@acme.com","name":"Acme"},"to":[{"email":"ann@acme.com"}],"subject":"Hi","htmlContent":"<p>Hi</p>","replyTo":{"email":"help@acme.com"}}`) {
		t.Errorf("email = %s", sent[3].Body)
	}
	if sent[4].URL != "https://api.brevo.com/v3/emailCampaigns/3/sendNow" {
		t.Errorf("send now = %s", sent[4].URL)
	}
}

func TestErrors(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"code": "invalid_parameter", "message": "email is not valid"}).WithStatus(400))
	ctx := client.Context()
	b := brevo.From(ctx)
	var arg *brevo.ArgumentError
	if _, err := b.SendEmail(ctx, brevo.Email{}); !errors.As(err, &arg) {
		t.Errorf("no content = %v", err)
	}
	if _, err := b.Contacts().Create(ctx, brevo.M{}); !errors.As(err, &arg) {
		t.Errorf("no email = %v", err)
	}
	var apiErr *brevo.APIError
	if _, err := b.Contacts().Create(ctx, brevo.M{"email": "x"}); !errors.As(err, &apiErr) || apiErr.Status != 400 || apiErr.Message != "email is not valid" {
		t.Errorf("create = %v", err)
	}
	if len(fake.Sent()) != 1 {
		t.Errorf("sent %d requests, want 1", len(fake.Sent()))
	}
}
