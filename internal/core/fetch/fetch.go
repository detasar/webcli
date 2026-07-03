package fetch

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	HTTP      *http.Client
	UserAgent string
	Delay     time.Duration
}

func New(timeout time.Duration, rateLimit string) Client {
	delay := time.Second
	if rateLimit == "none" || rateLimit == "0" {
		delay = 0
	}
	return Client{
		HTTP:      &http.Client{Timeout: timeout},
		UserAgent: "webcli/0.1 (+https://github.com/detasar/webcli)",
		Delay:     delay,
	}
}

func (c Client) Get(ctx context.Context, rawURL string) ([]byte, error) {
	if c.Delay > 0 {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(c.Delay):
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.UserAgent)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP_%d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 5<<20))
}
