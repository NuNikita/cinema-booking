package movieclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: 3 * time.Second},
	}
}

var ErrSessionNotFound = errors.New("session not found")
var ErrMovieUnavailable = errors.New("movie service unavailable")

func (c *Client) GetSession(ctx context.Context, id int64) (*Session, error) {
	url := fmt.Sprintf("%s/sessions/%d", c.baseURL, id)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)

	if err != nil {
		return nil, fmt.Errorf("get session req: %w", err)
	}

	resp, err := c.httpClient.Do(req)

	if err != nil {
		return nil, fmt.Errorf("%w: get session do: %w", ErrMovieUnavailable, err)
	}

	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		var session Session

		err := json.NewDecoder(resp.Body).Decode(&session)

		if err != nil {
			return nil, fmt.Errorf("%w: get session decode: %w", ErrMovieUnavailable, err)
		}

		return &session, nil
	case http.StatusNotFound:
		return nil, ErrSessionNotFound
	default:
		return nil, fmt.Errorf("%w: movie returned HTTP %d", ErrMovieUnavailable, resp.StatusCode)

	}
}

func (c *Client) ListSessionSeats(ctx context.Context, id int64) ([]Seat, error) {
	url := fmt.Sprintf("%s/sessions/%d/seats", c.baseURL, id)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)

	if err != nil {
		return nil, fmt.Errorf("list sessions seats req: %w", err)
	}

	resp, err := c.httpClient.Do(req)

	if err != nil {
		return nil, fmt.Errorf("%w: list sessions seats do: %w", ErrMovieUnavailable, err)
	}

	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		var seats []Seat

		err := json.NewDecoder(resp.Body).Decode(&seats)

		if err != nil {
			return nil, fmt.Errorf("%w: list sessions seats decode: %w", ErrMovieUnavailable, err)
		}

		return seats, nil
	case http.StatusNotFound:
		return nil, ErrSessionNotFound

	default:
		return nil, fmt.Errorf("%w: list session seats: movie returned HTTP %d", ErrMovieUnavailable, resp.StatusCode)
	}

}
