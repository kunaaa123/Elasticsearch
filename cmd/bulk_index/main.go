package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/joho/godotenv"

	"ESSTS/internal/config"
	"ESSTS/internal/database"
	"ESSTS/internal/elastic"
	"ESSTS/internal/repository"

	"gorm.io/gorm"
)

const (
	batchSize     = 500
	refreshAtEnd  = true
	retryAttempts = 3
)

func main() {
	_ = godotenv.Load(".env")
	start := time.Now()
	cfg := config.LoadConfig()
	es := elastic.NewClient(cfg.ESURL)

	ensureIndex(es, cfg.ESBranchIndex, branchMapping())
	ensureIndex(es, cfg.ESProductIndex, productMapping())

	db, err := database.ConnectMySQL(database.Config{
		Host:     cfg.MySQLHost,
		Port:     cfg.MySQLPort,
		User:     cfg.MySQLUser,
		Password: cfg.MySQLPass,
		Database: cfg.MySQLDB,
	})
	if err != nil {
		log.Fatalf("mysql connect error: %v", err)
	}

	aggRepo := repository.NewAggregateRepository()

	totalBranches := bulkBranches(es, db, aggRepo, cfg.ESBranchIndex)
	totalProducts := bulkProducts(es, db, aggRepo, cfg.ESProductIndex)

	if refreshAtEnd {
		_ = refreshAll(es)
	}
	log.Printf("Bulk index completed branches=%d products=%d elapsed=%s", totalBranches, totalProducts, time.Since(start))
}

func branchMapping() map[string]any {
	return map[string]any{
		"mappings": map[string]any{
			"properties": map[string]any{
				"id":          map[string]any{"type": "integer"},
				"name":        map[string]any{"properties": map[string]any{"en": map[string]any{"type": "text"}, "th": map[string]any{"type": "text"}}},
				"province_id": map[string]any{"type": "integer"},
				"interests": map[string]any{
					"type": "nested",
					"properties": map[string]any{
						"id":   map[string]any{"type": "integer"},
						"name": map[string]any{"properties": map[string]any{"en": map[string]any{"type": "text"}, "th": map[string]any{"type": "text"}}},
					},
				},
				"updated_at": map[string]any{"type": "date"},
			},
		},
	}
}

func productMapping() map[string]any {
	return map[string]any{
		"mappings": map[string]any{
			"properties": map[string]any{
				"id":   map[string]any{"type": "integer"},
				"name": map[string]any{"properties": map[string]any{"en": map[string]any{"type": "text"}, "th": map[string]any{"type": "text"}}},
				"options": map[string]any{
					"type": "nested",
					"properties": map[string]any{
						"normal_price_thb":  map[string]any{"type": "double"},
						"tagthai_price_thb": map[string]any{"type": "double"},
					},
				},
				"branches": map[string]any{
					"type": "nested",
					"properties": map[string]any{
						"branch_id":   map[string]any{"type": "integer"},
						"name":        map[string]any{"properties": map[string]any{"en": map[string]any{"type": "text"}, "th": map[string]any{"type": "text"}}},
						"province_id": map[string]any{"type": "integer"},
						"interests": map[string]any{
							"type": "nested",
							"properties": map[string]any{
								"id":   map[string]any{"type": "integer"},
								"name": map[string]any{"properties": map[string]any{"en": map[string]any{"type": "text"}, "th": map[string]any{"type": "text"}}},
							},
						},
						"updated_at": map[string]any{"type": "date"},
					},
				},
				"updated_at": map[string]any{"type": "date"},
			},
		},
	}
}

func ensureIndex(es *elastic.Client, name string, mapping map[string]any) {
	// HEAD check
	req, _ := http.NewRequest("HEAD", fmt.Sprintf("%s/%s", es.Base, name), nil)
	res, err := es.HTTP.Do(req)
	if err == nil && res.StatusCode == 200 {
		res.Body.Close()
		return
	}
	// Create
	b, _ := json.Marshal(mapping)
	req, _ = http.NewRequest("PUT", fmt.Sprintf("%s/%s", es.Base, name), bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	res, err = es.HTTP.Do(req)
	if err != nil {
		log.Fatalf("ensure index %s error: %v", name, err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 && res.StatusCode != 400 {
		log.Fatalf("ensure index %s status=%d", name, res.StatusCode)
	}
}

// ---------------- BULK BRANCHES ----------------

func bulkBranches(es *elastic.Client, db *gorm.DB, aggRepo repository.AggregateRepository, index string) int {
	var ids []int
	_ = db.Table("branch").Select("id").Scan(&ids)
	return bulkAggregate(es, index, ids, func(id int) ([]byte, string, error) {
		agg, err := aggRepo.LoadBranchAggregate(db, id)
		if err != nil {
			return nil, "", err
		}
		ints := make([]map[string]any, 0, len(agg.Interests))
		for _, in := range agg.Interests {
			ints = append(ints, map[string]any{"id": in.ID, "name": in.Name})
		}
		doc, _ := elastic.BuildBranchDoc(agg.BranchID, agg.BranchName, agg.ProvinceID, ints, agg.UpdatedAt)
		return doc, strconv.Itoa(agg.BranchID), nil
	})
}

// ---------------- BULK PRODUCTS ----------------

func bulkProducts(es *elastic.Client, db *gorm.DB, aggRepo repository.AggregateRepository, index string) int {
	var ids []int
	_ = db.Table("product").Select("id").Scan(&ids)
	return bulkAggregate(es, index, ids, func(id int) ([]byte, string, error) {
		agg, err := aggRepo.LoadProductAggregate(db, id)
		if err != nil {
			return nil, "", err
		}
		opts := make([]map[string]any, 0, len(agg.Options))
		for _, o := range agg.Options {
			opts = append(opts, map[string]any{
				"normal_price_thb":  o.NormalPrice,
				"tagthai_price_thb": o.TagthaiPrice,
			})
		}
		brs := make([]map[string]any, 0, len(agg.Branches))
		for _, b := range agg.Branches {
			ints := make([]map[string]any, 0, len(b.Interests))
			for _, in := range b.Interests {
				ints = append(ints, map[string]any{"id": in.ID, "name": in.Name})
			}
			brs = append(brs, map[string]any{
				"branch_id":   b.BranchID,
				"name":        b.BranchName,
				"province_id": b.ProvinceID,
				"interests":   ints,
				"updated_at":  b.UpdatedAt,
			})
		}
		doc, _ := elastic.BuildProductDoc(agg.ProductID, agg.ProductName, opts, brs, agg.UpdatedAt)
		return doc, strconv.Itoa(agg.ProductID), nil
	})
}

// ---------------- BULK CORE ----------------

type docBuilder func(id int) (doc []byte, docID string, err error)

func bulkAggregate(es *elastic.Client, index string, ids []int, build docBuilder) int {
	if len(ids) == 0 {
		return 0
	}
	buf := &bytes.Buffer{}
	w := bufio.NewWriter(buf)
	client := es.HTTP
	total := 0
	batchDocs := 0

	flush := func() {
		_ = w.Flush()
		if buf.Len() == 0 {
			return
		}
		err := postBulk(es.Base, index, buf.Bytes(), client)
		if err != nil {
			log.Printf("bulk flush error: %v", err)
		}
		buf.Reset()
		batchDocs = 0
	}

	for _, id := range ids {
		doc, docID, err := build(id)
		if err != nil {
			continue
		}
		meta := map[string]map[string]interface{}{"index": {"_id": docID}}
		mb, _ := json.Marshal(meta)
		w.Write(mb)
		w.WriteByte('\n')
		w.Write(doc)
		w.WriteByte('\n')

		total++
		batchDocs++
		if batchDocs >= batchSize {
			flush()
		}
	}
	flush()
	return total
}

func postBulk(base, index string, payload []byte, client *http.Client) error {
	for i := 0; i < retryAttempts; i++ {
		req, _ := http.NewRequest("POST", fmt.Sprintf("%s/%s/_bulk?refresh=false", base, index), bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/x-ndjson")
		res, err := client.Do(req)
		if err != nil {
			if i == retryAttempts-1 {
				return err
			}
			time.Sleep(time.Duration(i+1) * 200 * time.Millisecond)
			continue
		}
		defer res.Body.Close()
		if res.StatusCode >= 300 {
			if i == retryAttempts-1 {
				return fmt.Errorf("bulk status=%d", res.StatusCode)
			}
			time.Sleep(time.Duration(i+1) * 200 * time.Millisecond)
			continue
		}
		var r struct {
			Errors bool `json:"errors"`
			Items  []map[string]struct {
				Status int            `json:"status"`
				Error  map[string]any `json:"error"`
			} `json:"items"`
		}
		_ = json.NewDecoder(res.Body).Decode(&r)
		if r.Errors {
			fail := 0
			for _, it := range r.Items {
				for _, v := range it {
					if v.Status >= 300 {
						fail++
					}
				}
			}
			log.Printf("bulk partial errors=%d", fail)
		}
		return nil
	}
	return fmt.Errorf("bulk unknown error")
}

// ---------------- REFRESH ----------------

func refreshAll(es *elastic.Client) error {
	req, _ := http.NewRequest("POST", es.Base+"/_refresh", nil)
	res, err := es.HTTP.Do(req)
	if err != nil {
		return err
	}
	res.Body.Close()
	return nil
}
