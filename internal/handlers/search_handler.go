package handlers

import (
	"net/http"
	"strings"

	"ESSTS/internal/elastic"

	"github.com/gin-gonic/gin"
)

type SearchHandler struct {
	ES    *elastic.Client
	Index string
}

func NewSearchHandler(es *elastic.Client, index string) *SearchHandler {
	return &SearchHandler{ES: es, Index: index}
}

func (h *SearchHandler) SearchProducts(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	if q == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing q"})
		return
	}
	body := []byte(`{
      "query": {
        "multi_match": {
          "query": "` + strings.ReplaceAll(q, `"`, `\"`) + `",
          "fields": ["name.en","name.th"]
        }
      },
      "size": 20
    }`)
	res, raw, err := h.ES.RawSearch(h.Index, body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer res.Body.Close()
	c.Data(http.StatusOK, "application/json", raw)
}
