package elastic

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
)

type Client struct {
	Base string
	HTTP *http.Client
}

func NewClient(base string) *Client {
	return &Client{Base: base, HTTP: &http.Client{}}
}

func (c *Client) EnsureIndex(ctx context.Context, index string) error {
	req, _ := http.NewRequestWithContext(ctx, "HEAD", fmt.Sprintf("%s/%s", c.Base, index), nil)
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	res.Body.Close()
	if res.StatusCode == http.StatusOK {
		return nil
	}
	// create minimal index
	req, _ = http.NewRequestWithContext(ctx, "PUT", fmt.Sprintf("%s/%s", c.Base, index), bytes.NewReader([]byte(`{}`)))
	req.Header.Set("Content-Type", "application/json")
	res, err = c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return fmt.Errorf("ensure index %s status=%d", index, res.StatusCode)
	}
	return nil
}

func (c *Client) Upsert(index, id string, body []byte) error {
	req, _ := http.NewRequest("PUT", fmt.Sprintf("%s/%s/_doc/%s", c.Base, index, id), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return fmt.Errorf("upsert %s/%s status=%d", index, id, res.StatusCode)
	}
	return nil
}

func (c *Client) Delete(index, id string) error {
	req, _ := http.NewRequest("DELETE", fmt.Sprintf("%s/%s/_doc/%s?refresh=wait_for", c.Base, index, id), nil)
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 && res.StatusCode != 404 {
		return fmt.Errorf("delete %s/%s status=%d", index, id, res.StatusCode)
	}
	return nil
}

func (c *Client) RawSearch(index string, body []byte) (*http.Response, []byte, error) {
	req, _ := http.NewRequest("POST", fmt.Sprintf("%s/%s/_search", c.Base, index), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, nil, err
	}
	b, _ := io.ReadAll(res.Body)
	return res, b, nil
}
