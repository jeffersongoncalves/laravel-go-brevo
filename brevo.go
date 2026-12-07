// Package brevo is a Brevo (Sendinblue) API v3 client for Laravel for Go: account, contacts,
// lists, email and SMS campaigns, senders, transactional email and SMS.
package brevo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// ArgumentError is a missing required argument; nothing was sent.
type ArgumentError struct{ Message string }

func (e *ArgumentError) Error() string { return "brevo: " + e.Message }

// APIError is a refused call: message, the HTTP status and the whole JSON body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
}

func (e *APIError) Error() string { return "brevo: " + e.Message }

// Result is an API answer.
type Result = map[string]any

// M is a JSON object of attributes.
type M = map[string]any

// Config holds the package settings.
type Config struct {
	// APIURL is BREVO_API_URL, default https://api.brevo.com/v3.
	APIURL string
	// APIKey is BREVO_API_KEY, sent as the api-key header.
	APIKey string
	// DefaultLimit is BREVO_DEFAULT_LIMIT, the page size of list calls, default 50.
	DefaultLimit int
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config { return Config{APIURL: "https://api.brevo.com/v3", DefaultLimit: 50} }

// Email is a transactional email for SendEmail; it needs HTMLContent or TextContent.
type Email struct {
	SenderEmail, SenderName string
	To                      []string
	Subject                 string
	HTMLContent             string
	TextContent             string
	ReplyTo                 string
	Tags                    []string
}

// Brevo is the API client.
type Brevo struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Brevo {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &Brevo{configure: configure, config: cfg}
}

// WithConfig returns a client for cfg (for use without registering the package).
func WithConfig(cfg Config) *Brevo { return &Brevo{config: cfg} }

// Register reads BREVO_*.
func (b *Brevo) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.APIURL = env.String("BREVO_API_URL", cfg.APIURL)
	cfg.APIKey = env.String("BREVO_API_KEY", "")
	cfg.DefaultLimit = env.Int("BREVO_DEFAULT_LIMIT", cfg.DefaultLimit)
	for _, c := range b.configure {
		c(&cfg)
	}
	b.config = cfg
	app.Services(b)
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Brevo { return laravel.ServicesOf[*Brevo](ctx) }

func (b *Brevo) http() *httpclient.Client {
	return httpclient.BaseURL(strings.TrimRight(b.config.APIURL, "/")).AcceptJSON().Header("api-key", b.config.APIKey)
}

func decode(res *httpclient.Response, err error) (Result, error) {
	if err != nil {
		return nil, err
	}
	var body Result
	_ = json.Unmarshal(res.Body, &body)
	if res.Failed() {
		e := &APIError{Status: res.Status, Message: fmt.Sprintf("Brevo API error (HTTP %d).", res.Status), Body: body}
		if m, ok := body["message"].(string); ok {
			e.Message = m
		}
		return nil, e
	}
	return body, nil
}

// Get reads a path.
func (b *Brevo) Get(ctx context.Context, path string, query url.Values) (Result, error) {
	return decode(b.http().Query(query).Get(ctx, path))
}

// Post writes to a path.
func (b *Brevo) Post(ctx context.Context, path string, body any) (Result, error) {
	return decode(b.http().JSON(body).Post(ctx, path))
}

// Put replaces at a path.
func (b *Brevo) Put(ctx context.Context, path string, body any) (Result, error) {
	return decode(b.http().JSON(body).Put(ctx, path))
}

// Delete deletes at a path.
func (b *Brevo) Delete(ctx context.Context, path string) (Result, error) {
	return decode(b.http().Delete(ctx, path))
}

// list adds limit (default DefaultLimit) and offset 0 unless params set them.
func (b *Brevo) list(ctx context.Context, path string, params url.Values) (Result, error) {
	query := url.Values{"limit": {strconv.Itoa(b.config.DefaultLimit)}, "offset": {"0"}}
	for k, v := range params {
		query[k] = v
	}
	return b.Get(ctx, path, query)
}

// Account returns the account.
func (b *Brevo) Account(ctx context.Context) (Result, error) { return b.Get(ctx, "/account", nil) }

// SMSCampaigns lists SMS campaigns.
func (b *Brevo) SMSCampaigns(ctx context.Context, params url.Values) (Result, error) {
	return b.list(ctx, "/smsCampaigns", params)
}

// Senders lists senders.
func (b *Brevo) Senders(ctx context.Context) (Result, error) { return b.Get(ctx, "/senders", nil) }

// CreateSender creates a sender.
func (b *Brevo) CreateSender(ctx context.Context, name, email string) (Result, error) {
	if name == "" || email == "" {
		return nil, &ArgumentError{Message: `Both "name" and "email" are required.`}
	}
	return b.Post(ctx, "/senders", M{"name": name, "email": email})
}

// SendEmail sends a transactional email (/smtp/email).
func (b *Brevo) SendEmail(ctx context.Context, e Email) (Result, error) {
	if e.HTMLContent == "" && e.TextContent == "" {
		return nil, &ArgumentError{Message: `Either "htmlContent" or "textContent" is required.`}
	}
	to := make([]M, len(e.To))
	for i, addr := range e.To {
		to[i] = M{"email": addr}
	}
	body := M{"sender": M{"email": e.SenderEmail, "name": e.SenderName}, "to": to, "subject": e.Subject}
	if e.HTMLContent != "" {
		body["htmlContent"] = e.HTMLContent
	}
	if e.TextContent != "" {
		body["textContent"] = e.TextContent
	}
	if e.ReplyTo != "" {
		body["replyTo"] = M{"email": e.ReplyTo}
	}
	if len(e.Tags) > 0 {
		body["tags"] = e.Tags
	}
	return b.Post(ctx, "/smtp/email", body)
}

// SendSMS sends a transactional SMS; kind is transactional or marketing.
func (b *Brevo) SendSMS(ctx context.Context, sender, recipient, content, kind string) (Result, error) {
	return b.Post(ctx, "/transactionalSMS/sms", M{"sender": sender, "recipient": recipient, "content": content, "type": kind})
}

// Contacts manages contacts, by id or email.
func (b *Brevo) Contacts() Contacts { return Contacts{b} }

// Lists manages contact lists.
func (b *Brevo) Lists() Lists { return Lists{b} }

// Campaigns manages email campaigns.
func (b *Brevo) Campaigns() Campaigns { return Campaigns{b} }

// Contacts manages contacts.
type Contacts struct{ b *Brevo }

func contactPath(identifier any) string { return "/contacts/" + url.PathEscape(fmt.Sprint(identifier)) }

// List lists contacts.
func (c Contacts) List(ctx context.Context, params url.Values) (Result, error) {
	return c.b.list(ctx, "/contacts", params)
}

// Get returns a contact by id or email.
func (c Contacts) Get(ctx context.Context, identifier any) (Result, error) {
	return c.b.Get(ctx, contactPath(identifier), nil)
}

// Create creates a contact; attributes needs email.
func (c Contacts) Create(ctx context.Context, attributes M) (Result, error) {
	if email, _ := attributes["email"].(string); email == "" {
		return nil, &ArgumentError{Message: `The "email" attribute is required.`}
	}
	return c.b.Post(ctx, "/contacts", attributes)
}

// Update changes a contact.
func (c Contacts) Update(ctx context.Context, identifier any, attributes M) (Result, error) {
	return c.b.Put(ctx, contactPath(identifier), attributes)
}

// Delete deletes a contact.
func (c Contacts) Delete(ctx context.Context, identifier any) (Result, error) {
	return c.b.Delete(ctx, contactPath(identifier))
}

// Import imports contacts (jsonBody), into listIDs when given.
func (c Contacts) Import(ctx context.Context, contacts []M, listIDs ...int64) (Result, error) {
	body := M{"jsonBody": contacts}
	if len(listIDs) > 0 {
		body["listIds"] = listIDs
	}
	return c.b.Post(ctx, "/contacts/import", body)
}

// Lists manages contact lists.
type Lists struct{ b *Brevo }

func listPath(id int64, suffix string) string {
	return "/contacts/lists/" + strconv.FormatInt(id, 10) + suffix
}

// List lists the lists.
func (l Lists) List(ctx context.Context, params url.Values) (Result, error) {
	return l.b.list(ctx, "/contacts/lists", params)
}

// Get returns one list.
func (l Lists) Get(ctx context.Context, id int64) (Result, error) {
	return l.b.Get(ctx, listPath(id, ""), nil)
}

// Create creates a list in a folder.
func (l Lists) Create(ctx context.Context, name string, folderID int64) (Result, error) {
	if name == "" {
		return nil, &ArgumentError{Message: `The "name" attribute is required.`}
	}
	return l.b.Post(ctx, "/contacts/lists", M{"name": name, "folderId": folderID})
}

// Update renames a list.
func (l Lists) Update(ctx context.Context, id int64, name string) (Result, error) {
	return l.b.Put(ctx, listPath(id, ""), M{"name": name})
}

// Delete deletes a list.
func (l Lists) Delete(ctx context.Context, id int64) (Result, error) {
	return l.b.Delete(ctx, listPath(id, ""))
}

// Contacts lists a list's contacts.
func (l Lists) Contacts(ctx context.Context, id int64, params url.Values) (Result, error) {
	return l.b.list(ctx, listPath(id, "/contacts"), params)
}

// AddContacts adds contacts by email.
func (l Lists) AddContacts(ctx context.Context, id int64, emails ...string) (Result, error) {
	return l.b.Post(ctx, listPath(id, "/contacts/add"), M{"emails": emails})
}

// RemoveContacts removes contacts by email.
func (l Lists) RemoveContacts(ctx context.Context, id int64, emails ...string) (Result, error) {
	return l.b.Post(ctx, listPath(id, "/contacts/remove"), M{"emails": emails})
}

// Campaigns manages email campaigns.
type Campaigns struct{ b *Brevo }

func campaignPath(id int64, suffix string) string {
	return "/emailCampaigns/" + strconv.FormatInt(id, 10) + suffix
}

// List lists campaigns.
func (c Campaigns) List(ctx context.Context, params url.Values) (Result, error) {
	return c.b.list(ctx, "/emailCampaigns", params)
}

// Get returns one campaign.
func (c Campaigns) Get(ctx context.Context, id int64) (Result, error) {
	return c.b.Get(ctx, campaignPath(id, ""), nil)
}

// Create creates a campaign; sender is {"name", "email"} or {"id"}.
func (c Campaigns) Create(ctx context.Context, name string, sender M, subject, htmlContent string, listIDs []int64) (Result, error) {
	if name == "" {
		return nil, &ArgumentError{Message: `The "name" attribute is required.`}
	}
	return c.b.Post(ctx, "/emailCampaigns", M{
		"name": name, "sender": sender, "subject": subject, "htmlContent": htmlContent,
		"recipients": M{"listIds": listIDs},
	})
}

// Update changes a campaign.
func (c Campaigns) Update(ctx context.Context, id int64, attributes M) (Result, error) {
	return c.b.Put(ctx, campaignPath(id, ""), attributes)
}

// Delete deletes a campaign.
func (c Campaigns) Delete(ctx context.Context, id int64) (Result, error) {
	return c.b.Delete(ctx, campaignPath(id, ""))
}

// SendNow sends a campaign now.
func (c Campaigns) SendNow(ctx context.Context, id int64) (Result, error) {
	return c.b.Post(ctx, campaignPath(id, "/sendNow"), M{})
}

// SendTest sends a test of a campaign.
func (c Campaigns) SendTest(ctx context.Context, id int64, emailTo ...string) (Result, error) {
	return c.b.Post(ctx, campaignPath(id, "/sendTest"), M{"emailTo": emailTo})
}
