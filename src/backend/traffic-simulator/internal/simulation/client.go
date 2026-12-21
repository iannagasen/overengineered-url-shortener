package simulation

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const userAgent = "traffic-simulator"

// Client calls the shortener's API.
type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimSuffix(baseURL, "/"),
		http: &http.Client{
			Timeout: 5 * time.Second,
			// The 302 is the answer we want, not a link to follow
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

// Shorten posts a JSON body to /api/links. code is set when a link was created.
func (c *Client) Shorten(ctx context.Context, body string) (status int, code string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/links", strings.NewReader(body))
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.do(req)
	if err != nil {
		return 0, "", err
	}
	defer closeBody(resp)

	if resp.StatusCode == http.StatusCreated {
		var link struct {
			Code string `json:"code"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&link); err != nil {
			return resp.StatusCode, "", err
		}
		code = link.Code
	}
	return resp.StatusCode, code, nil
}

// Resolve requests /{code} without following the redirect.
func (c *Client) Resolve(ctx context.Context, code string) (status int, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/"+url.PathEscape(code), nil)
	if err != nil {
		return 0, err
	}
	resp, err := c.do(req)
	if err != nil {
		return 0, err
	}
	defer closeBody(resp)
	return resp.StatusCode, nil
}

func (c *Client) do(req *http.Request) (*http.Response, error) {
	req.Header.Set("User-Agent", userAgent)
	return c.http.Do(req)
}

// closeBody reads what is left of the body before closing it, so the
// connection goes back to the pool and gets reused.
func closeBody(resp *http.Response) {
	// Errors are ignored: the response is already handled, and the worst case
	// is that this connection is not reused.
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
}

// shortenBody is the JSON body for a valid shorten request.
func shortenBody(u string) string {
	b, _ := json.Marshal(struct {
		URL string `json:"url"`
	}{u}) // marshalling a string cannot fail
	return string(b)
}
