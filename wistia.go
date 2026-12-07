// Package wistia is a Wistia Data API v1 client for Laravel for Go: account, projects, medias,
// stats, visitors, events and captions.
package wistia

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Config is the client config, read from WISTIA_* env vars.
type Config struct {
	// Token (WISTIA_API_KEY) is the API token, sent as the basic-auth user.
	Token string
	// Timeout (WISTIA_TIMEOUT, seconds), default 8.
	Timeout time.Duration
	BaseURL string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{Timeout: 8 * time.Second, BaseURL: "https://api.wistia.com/v1"}
}

// APIError is a call Wistia refused: its error (else the raw body), the HTTP status and the
// decoded body.
type APIError struct {
	Status  int
	Message string
	Body    any
}

func (e *APIError) Error() string { return e.Message }

// Client is the package and the client.
type Client struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Client {
	c := &Client{configure: configure, config: DefaultConfig()}
	for _, f := range configure {
		f(&c.config)
	}
	return c
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *Client { return &Client{config: cfg} }

// Register reads WISTIA_* and installs the client.
func (c *Client) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.Token = env.String("WISTIA_API_KEY", "")
	cfg.Timeout = time.Duration(env.Int("WISTIA_TIMEOUT", 8)) * time.Second
	for _, f := range c.configure {
		f(&cfg)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From resolves the registered client.
func From(ctx context.Context) *Client { return laravel.ServicesOf[*Client](ctx) }

func (c *Client) send(ctx context.Context, method, path string, query url.Values, body any) (any, error) {
	req := httpclient.BaseURL(strings.TrimRight(c.config.BaseURL, "/")).Timeout(c.config.Timeout).AcceptJSON()
	if c.config.Token != "" {
		req = req.BasicAuth(c.config.Token, "")
	}
	if len(query) > 0 {
		req = req.Query(query)
	}
	if body != nil {
		req = req.JSON(body)
	}
	res, err := req.Send(ctx, method, path)
	if err != nil {
		return nil, err
	}
	data, _ := res.JSON[any]()
	if res.Failed() {
		var message string
		if m, ok := data.(map[string]any); ok {
			message, _ = m["error"].(string)
		}
		message = cmp.Or(message, res.Text(), fmt.Sprintf("Wistia API error (HTTP %d).", res.Status))
		return nil, &APIError{Status: res.Status, Message: message, Body: data}
	}
	return data, nil
}

func object(data any, err error) (map[string]any, error) {
	m, _ := data.(map[string]any)
	return m, err
}

// list is the rows of an array, or the values of an object.
func list(data any, err error) ([]map[string]any, error) {
	if err != nil {
		return nil, err
	}
	rows := []map[string]any{}
	add := func(item any) {
		if row, ok := item.(map[string]any); ok {
			rows = append(rows, row)
		}
	}
	switch data := data.(type) {
	case []any:
		for _, item := range data {
			add(item)
		}
	case map[string]any:
		for _, item := range data {
			add(item)
		}
	}
	return rows, nil
}

// Get sends a GET with params (page, per_page, sort_by, project_id, media_id, ...).
func (c *Client) Get(ctx context.Context, path string, params url.Values) (map[string]any, error) {
	return object(c.send(ctx, http.MethodGet, path, params, nil))
}

func (c *Client) Post(ctx context.Context, path string, body any) (map[string]any, error) {
	return object(c.send(ctx, http.MethodPost, path, nil, body))
}

func (c *Client) Put(ctx context.Context, path string, body any) (map[string]any, error) {
	return object(c.send(ctx, http.MethodPut, path, nil, body))
}

func (c *Client) Delete(ctx context.Context, path string) error {
	_, err := c.send(ctx, http.MethodDelete, path, nil, nil)
	return err
}

func (c *Client) Account(ctx context.Context) (map[string]any, error) {
	return c.Get(ctx, "/account.json", nil)
}

// Projects

func (c *Client) Projects(ctx context.Context, params url.Values) ([]map[string]any, error) {
	return list(c.send(ctx, http.MethodGet, "/projects.json", params, nil))
}

func (c *Client) Project(ctx context.Context, id string) (map[string]any, error) {
	return c.Get(ctx, "/projects/"+id+".json", nil)
}

// CreateProject sends public when not nil and description when not empty.
func (c *Client) CreateProject(ctx context.Context, name string, public *bool, description string) (map[string]any, error) {
	body := map[string]any{"name": name}
	if public != nil {
		body["public"] = *public
	}
	if description != "" {
		body["description"] = description
	}
	return c.Post(ctx, "/projects.json", body)
}

func (c *Client) UpdateProject(ctx context.Context, id string, attributes map[string]any) (map[string]any, error) {
	return c.Put(ctx, "/projects/"+id+".json", attributes)
}

func (c *Client) DeleteProject(ctx context.Context, id string) error {
	return c.Delete(ctx, "/projects/"+id+".json")
}

// Medias

func (c *Client) Medias(ctx context.Context, params url.Values) ([]map[string]any, error) {
	return list(c.send(ctx, http.MethodGet, "/medias.json", params, nil))
}

func (c *Client) Media(ctx context.Context, id string) (map[string]any, error) {
	return c.Get(ctx, "/medias/"+id+".json", nil)
}

func (c *Client) UpdateMedia(ctx context.Context, id string, attributes map[string]any) (map[string]any, error) {
	return c.Put(ctx, "/medias/"+id+".json", attributes)
}

func (c *Client) DeleteMedia(ctx context.Context, id string) error {
	return c.Delete(ctx, "/medias/"+id+".json")
}

// CopyMedia copies into another project ("" = the same one).
func (c *Client) CopyMedia(ctx context.Context, id, targetProjectID string) (map[string]any, error) {
	body := map[string]any{}
	if targetProjectID != "" {
		body["project_id"] = targetProjectID
	}
	return c.Post(ctx, "/medias/"+id+"/copy.json", body)
}

func (c *Client) MediaStats(ctx context.Context, id string) (map[string]any, error) {
	return c.Get(ctx, "/medias/"+id+"/stats.json", nil)
}

// Stats

func (c *Client) AccountStats(ctx context.Context) (map[string]any, error) {
	return c.Get(ctx, "/stats/account.json", nil)
}

func (c *Client) ProjectStats(ctx context.Context, id string) (map[string]any, error) {
	return c.Get(ctx, "/stats/projects/"+id+".json", nil)
}

// MediaStatsByDate returns daily stats, optionally between YYYY-MM-DD dates ("" = not sent).
// Wistia answers with an array, so the result is a list.
func (c *Client) MediaStatsByDate(ctx context.Context, id, startDate, endDate string) ([]map[string]any, error) {
	q := url.Values{}
	if startDate != "" {
		q.Set("start_date", startDate)
	}
	if endDate != "" {
		q.Set("end_date", endDate)
	}
	return list(c.send(ctx, http.MethodGet, "/stats/medias/"+id+"/by_date.json", q, nil))
}

func (c *Client) MediaEngagement(ctx context.Context, id string) (map[string]any, error) {
	return c.Get(ctx, "/stats/medias/"+id+"/engagement.json", nil)
}

func (c *Client) Visitors(ctx context.Context, params url.Values) ([]map[string]any, error) {
	return list(c.send(ctx, http.MethodGet, "/stats/visitors.json", params, nil))
}

func (c *Client) Visitor(ctx context.Context, key string) (map[string]any, error) {
	return c.Get(ctx, "/stats/visitors/"+key+".json", nil)
}

func (c *Client) Events(ctx context.Context, params url.Values) ([]map[string]any, error) {
	return list(c.send(ctx, http.MethodGet, "/stats/events.json", params, nil))
}

// Captions

func (c *Client) Captions(ctx context.Context, mediaID string) ([]map[string]any, error) {
	return list(c.send(ctx, http.MethodGet, "/medias/"+mediaID+"/captions.json", nil, nil))
}

// CreateCaption takes language as an ISO 639-2 code (eng, por, ...) and captionFile as SRT
// contents ("" = not sent).
func (c *Client) CreateCaption(ctx context.Context, mediaID, language, captionFile string) (map[string]any, error) {
	body := map[string]any{"language": language}
	if captionFile != "" {
		body["caption_file"] = captionFile
	}
	return c.Post(ctx, "/medias/"+mediaID+"/captions.json", body)
}
