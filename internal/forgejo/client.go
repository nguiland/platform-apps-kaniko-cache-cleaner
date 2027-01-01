package forgejo

import (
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

func (c *client) do[T requestContext[T]](requestContext T) (http.Header, error) {
	req, err := http.NewRequestWithContext(
		requestContext.ctx(),
		requestContext.method(),
		c.baseURL+requestContext.path(),
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("could not create registry request: %w", err)
	}
	req.SetBasicAuth(c.credentials.username, c.credentials.password)
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("registry request %s %s failed: %w", requestContext.method(), requestContext.path(), err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("could not read registry response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, httperrors.New(resp.StatusCode, strings.TrimSpace(string(data)))
	}
	result := requestContext.result()
	if result != nil && len(data) > 0 {
		if err := json.Unmarshal(data, result); err != nil {
			return nil, fmt.Errorf("could not decode registry response: %w", err)
		}
	}
	return resp.Header, nil
}

func (c *client) get[T requestContext[T]](requestContext T) error {
	requestContext.withMethod(http.MethodGet)
	_, err := c.do(requestContext)
	return err
}

func (c *client) delete[T requestContext[T]](requestContext T) error {
	requestContext.withMethod(http.MethodDelete)
	_, err := c.do(requestContext)
	return err
}

func (c *client) list[T pageRequestContext[T], U any](requestContext T) ([]U, error) {
	requestContext.withMethod(http.MethodGet)
	return newPagination[T](c.queryParamAppender, c.do).list[U](requestContext)
}
