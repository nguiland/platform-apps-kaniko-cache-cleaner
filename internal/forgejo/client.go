package forgejo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	httperrors "github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/errorutils/http"
	queryutils "github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/urlutils/query"
)

type client struct {
	baseURL            string
	credentials        credentials
	http               *http.Client
	queryParamAppender queryutils.ParamAppender
}

func newClient(
	baseURL string,
	credentials credentials,
	http *http.Client,
	queryParamAppender queryutils.ParamAppender,
) *client {
	return &client{
		baseURL:            baseURL,
		credentials:        credentials,
		http:               http,
		queryParamAppender: queryParamAppender,
	}
}

func (c *client) do(ctx context.Context, method, path string, result any) (http.Header, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, nil)
	if err != nil {
		return nil, fmt.Errorf("could not create registry request: %w", err)
	}
	req.SetBasicAuth(c.credentials.username, c.credentials.password)
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("registry request %s %s failed: %w", method, path, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("could not read registry response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, httperrors.New(resp.StatusCode, strings.TrimSpace(string(data)))
	}
	if result != nil && len(data) > 0 {
		if err := json.Unmarshal(data, result); err != nil {
			return nil, fmt.Errorf("could not decode registry response: %w", err)
		}
	}
	return resp.Header, nil
}

func (c *client) get(ctx context.Context, path string, result any) error {
	_, err := c.do(ctx, http.MethodGet, path, result)
	return err
}

func (c *client) delete(ctx context.Context, path string) error {
	_, err := c.do(ctx, http.MethodDelete, path, nil)
	return err
}
