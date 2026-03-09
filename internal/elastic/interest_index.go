package elastic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

func (c *Client) ensureInterestIndex(ctx context.Context, name string) error {
	// โปร่ง (ไม่มี analyzer พิเศษ)
	mapping := map[string]interface{}{
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"name": map[string]interface{}{
					"properties": map[string]interface{}{
						"en": map[string]interface{}{"type": "text"},
						"th": map[string]interface{}{"type": "text"},
					},
				},
				"updated_at": map[string]interface{}{"type": "date"},
			},
		},
	}
	b, _ := json.Marshal(mapping)
	req, _ := http.NewRequest("PUT", fmt.Sprintf("%s/%s", c.Base, name), bytes.NewReader(b))
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 && res.StatusCode != 400 { // 400 เมื่อ index มีอยู่แล้ว
		return fmt.Errorf("ensure interest index status=%d", res.StatusCode)
	}
	return nil
}

func BuildInterestDoc(id int, name map[string]string, updatedAt string) ([]byte, error) {
	doc := map[string]interface{}{
		"name":       name,
		"updated_at": updatedAt,
	}
	return json.Marshal(doc)
}
