![Laravel Go Brevo](banners/laravel-go-brevo.png)

# Laravel Go Brevo

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-brevo?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-brevo/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-brevo/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-brevo/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-brevo?style=flat-square)](LICENSE.md)

Brevo (Sendinblue) API v3 client for [Laravel for Go](https://go.laravel.com): account, contacts, lists, email and SMS campaigns, senders, transactional email and SMS.

Go port of [jeffersongoncalves/laravel-brevo](https://github.com/jeffersongoncalves/laravel-brevo). A refused call is a `*brevo.APIError` (the body's `message`, the status and the whole body); a missing required argument is a `*brevo.ArgumentError` and sends nothing.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-brevo
```

```go
import "github.com/jeffersongoncalves/laravel-go-brevo"

laravel.Options{
	Packages: []laravel.Package{brevo.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `BREVO_API_URL` | `https://api.brevo.com/v3` | API base URL |
| `BREVO_API_KEY` | | Sent as the `api-key` header |
| `BREVO_DEFAULT_LIMIT` | `50` | Page size of list calls (a `limit` param overrides it) |

## Usage

```go
b := brevo.From(r)

b.Account(r)
b.Contacts().List(r, url.Values{"limit": {"10"}})
b.Contacts().Get(r, "ann@acme.com") // id or email
b.Contacts().Create(r, brevo.M{"email": "ann@acme.com", "listIds": []int{7}})
b.Lists().AddContacts(r, 7, "ann@acme.com", "bob@acme.com")

b.SendEmail(r, brevo.Email{
	SenderEmail: "no-reply@acme.com", SenderName: "Acme",
	To:          []string{"ann@acme.com"},
	Subject:     "Hi", HTMLContent: "<p>Hi</p>",
})
b.SendSMS(r, "Acme", "+5511999999999", "Your code is 1234", "transactional")

campaign, err := b.Campaigns().Create(r, "Launch", brevo.M{"id": 1}, "We launched", "<p>...</p>", []int64{7})
b.Campaigns().SendTest(r, 3, "me@acme.com")
b.Campaigns().SendNow(r, 3)
```

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
