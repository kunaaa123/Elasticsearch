package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"ESSTS/internal/config"
	"ESSTS/internal/database"
	"ESSTS/internal/elastic"
	"ESSTS/internal/mq"
	"ESSTS/internal/repository"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load(".env")
	cfg := config.LoadConfig()

	// Connect MySQL
	db, err := database.ConnectMySQL(database.Config{
		Host:     cfg.MySQLHost,
		Port:     cfg.MySQLPort,
		User:     cfg.MySQLUser,
		Password: cfg.MySQLPass,
		Database: cfg.MySQLDB,
	})
	if err != nil {
		log.Fatalf("mysql error: %v", err)
	}
	log.Println("DB connected")

	// ES client + ensure indices
	es := elastic.NewClient(cfg.ESURL)
	_ = es.EnsureIndex(context.Background(), cfg.ESBranchIndex)
	_ = es.EnsureIndex(context.Background(), cfg.ESProductIndex)
	_ = es.EnsureIndex(context.Background(), cfg.ESInterestIndex) // NEW

	// RabbitMQ Consumer
	consumer, err := mq.NewConsumer(mq.ConsumerConfig{
		URL:          cfg.MQURL,
		Queue:        cfg.MQQueue,
		Exchange:     cfg.MQExchange,
		ExchangeType: cfg.MQExchangeType,
		Routing:      cfg.MQRoutingKey,
	})
	if err != nil {
		log.Fatalf("mq consumer error: %v", err)
	}
	defer consumer.Close()

	// Shutdown signal
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
		<-ch
		cancel()
	}()

	aggRepo := repository.NewAggregateRepository()

	log.Println("Worker listening MQ...")

	// Consume events
	err = consumer.Consume(ctx, cfg.MQQueue, func(env mq.EventEnvelope) error {
		switch env.Type {

		case "product.updated":
			if id, ok := getID(env.Data, "product_id"); ok {
				agg, err := aggRepo.LoadProductAggregate(db, id)
				if err != nil {
					log.Printf("product.aggregate id=%d error=%v", id, err)
					return nil
				}
				// map to ES doc
				opts := make([]map[string]interface{}, 0, len(agg.Options))
				for _, o := range agg.Options {
					opts = append(opts, map[string]interface{}{
						"normal_price_thb":  o.NormalPrice,
						"tagthai_price_thb": o.TagthaiPrice,
					})
				}
				brs := make([]map[string]interface{}, 0, len(agg.Branches))
				for _, b := range agg.Branches {
					ints := make([]map[string]interface{}, 0, len(b.Interests))
					for _, in := range b.Interests {
						ints = append(ints, map[string]interface{}{"id": in.ID, "name": in.Name})
					}
					brs = append(brs, map[string]interface{}{
						"branch_id":   b.BranchID,
						"name":        b.BranchName,
						"province_id": b.ProvinceID,
						"interests":   ints,
						"updated_at":  b.UpdatedAt,
					})
				}
				body, _ := elastic.BuildProductDoc(agg.ProductID, agg.ProductName, opts, brs, agg.UpdatedAt)
				err = es.Upsert(cfg.ESProductIndex, strconv.Itoa(agg.ProductID), body)
				if err != nil {
					log.Printf("ES product upsert id=%d error=%v", agg.ProductID, err)
				} else {
					log.Printf("ES upsert id=%d name=%v", agg.ProductID, agg.ProductName)
				}
			}

		case "product.deleted":
			if id, ok := getID(env.Data, "product_id"); ok {
				_ = es.Delete(cfg.ESProductIndex, strconv.Itoa(id))
				log.Printf("product.deleted → ES id=%d", id)
			}

		case "branch.updated":
			if id, ok := getID(env.Data, "branch_id"); ok {
				agg, err := aggRepo.LoadBranchAggregate(db, id)
				if err != nil {
					log.Printf("branch.aggregate id=%d error=%v", id, err)
					return nil
				}
				ints := make([]map[string]interface{}, 0, len(agg.Interests))
				for _, in := range agg.Interests {
					ints = append(ints, map[string]interface{}{"id": in.ID, "name": in.Name})
				}
				body, _ := elastic.BuildBranchDoc(agg.BranchID, agg.BranchName, agg.ProvinceID, ints, agg.UpdatedAt)
				if err := es.Upsert(cfg.ESBranchIndex, strconv.Itoa(agg.BranchID), body); err != nil {
					log.Printf("ES branch upsert id=%d error=%v", agg.BranchID, err)
				} else {
					log.Printf("branch.updated → ES id=%d", agg.BranchID)
				}
			}

		case "branch.deleted":
			if id, ok := getID(env.Data, "branch_id"); ok {
				_ = es.Delete(cfg.ESBranchIndex, strconv.Itoa(id))
				log.Printf("branch.deleted → ES id=%d", id)
			}

		case "product_option.updated":
			if pid, ok := getID(env.Data, "product_id"); ok {
				agg, err := aggRepo.LoadProductAggregate(db, pid)
				if err != nil || agg.ProductID == 0 {
					log.Printf("product_option.updated aggregate error product_id=%d err=%v", pid, err)
					return nil
				}
				body := buildProductESDoc(agg)
				if err := es.Upsert(cfg.ESProductIndex, strconv.Itoa(agg.ProductID), body); err != nil {
					log.Printf("product_option.updated upsert error=%v", err)
				} else {
					log.Printf("product_option.updated → product reindexed id=%d", agg.ProductID)
				}
			}

		case "product_option.deleted":
			if pid, ok := getID(env.Data, "product_id"); ok {
				agg, err := aggRepo.LoadProductAggregate(db, pid)
				if err != nil || agg.ProductID == 0 {
					log.Printf("product_option.deleted aggregate error product_id=%d err=%v", pid, err)
					return nil
				}
				body := buildProductESDoc(agg)
				if err := es.Upsert(cfg.ESProductIndex, strconv.Itoa(agg.ProductID), body); err != nil {
					log.Printf("product_option.deleted upsert error=%v", err)
				} else {
					log.Printf("product_option.deleted → product reindexed id=%d", agg.ProductID)
				}
			}

		case "interest.updated":
			if iid, ok := getID(env.Data, "interest_id"); ok {
				// โหลด interest (มีใน aggregate branch หรือใช้ repo แยก ถ้าคุณมี InterestRepository)
				var nameJSON string
				var updated string
				err := db.Table("interest").Select("name, updated_at").Where("id = ?", iid).Scan(&struct {
					Name      *string
					UpdatedAt *string
				}{&nameJSON, &updated}).Error
				if err == nil && nameJSON != "" {
					nameMap := parseNameJSON(nameJSON)
					if body, e := elastic.BuildInterestDoc(iid, nameMap, updated); e == nil {
						_ = es.Upsert(cfg.ESInterestIndex, strconv.Itoa(iid), body)
						log.Printf("interest.updated → interest doc id=%d", iid)
					}
				}
				// เดิม reindex branch + product (คงไว้)
				var branchIDs []int
				if err := db.Table("branches_interests").Select("branch_id").Where("interest_id = ?", iid).Scan(&branchIDs).Error; err != nil {
					log.Printf("interest.updated load branches error=%v", err)
					return nil
				}
				seen := map[int]bool{}
				for _, bid := range branchIDs {
					if bAgg, err := aggRepo.LoadBranchAggregate(db, bid); err == nil && bAgg.BranchID != 0 {
						body := buildBranchESDoc(bAgg)
						_ = es.Upsert(cfg.ESBranchIndex, strconv.Itoa(bAgg.BranchID), body)
						log.Printf("interest.updated → branch reindexed id=%d", bAgg.BranchID)
					}
					var pids []int
					_ = db.Table("branches_products").Select("product_id").Where("branch_id = ?", bid).Scan(&pids)
					for _, pid := range pids {
						if seen[pid] {
							continue
						}
						pAgg, err := aggRepo.LoadProductAggregate(db, pid)
						if err != nil || pAgg.ProductID == 0 {
							continue
						}
						body := buildProductESDoc(pAgg)
						_ = es.Upsert(cfg.ESProductIndex, strconv.Itoa(pAgg.ProductID), body)
						log.Printf("interest.updated → product reindexed id=%d", pAgg.ProductID)
						seen[pid] = true
					}
				}
			}

		case "interest.deleted":
			if iid, ok := getID(env.Data, "interest_id"); ok {
				_ = es.Delete(cfg.ESInterestIndex, strconv.Itoa(iid))
				log.Printf("interest.deleted → interest doc id=%d", iid)
				// เดิม reindex branch (คงไว้)
				var branchIDs []int
				_ = db.Table("branches_interests").Select("branch_id").Where("interest_id = ?", iid).Scan(&branchIDs)
				for _, bid := range branchIDs {
					if bAgg, err := aggRepo.LoadBranchAggregate(db, bid); err == nil && bAgg.BranchID != 0 {
						body := buildBranchESDoc(bAgg)
						_ = es.Upsert(cfg.ESBranchIndex, strconv.Itoa(bAgg.BranchID), body)
						log.Printf("interest.deleted → branch reindexed id=%d", bAgg.BranchID)
					}
				}
			}

		default:
			// ignore others (interest/product_option ไว้ทีหลัง)
		}
		return nil
	})
	if err != nil && err != context.Canceled {
		log.Printf("consume stopped: %v", err)
	}
}

// Extract integer id from event payload
func getID(data interface{}, key string) (int, bool) {
	m, ok := data.(map[string]interface{})
	if !ok {
		return 0, false
	}
	v, ok := m[key]
	if !ok {
		return 0, false
	}
	switch t := v.(type) {
	case float64:
		return int(t), true
	case string:
		var iv int
		if _, err := fmt.Sscanf(t, "%d", &iv); err == nil {
			return iv, true
		}
	}
	return 0, false
}

// เพิ่มด้านบน switch (ใต้ aggRepo init)
func buildProductESDoc(agg *repository.ProductAggregate) []byte {
	opts := make([]map[string]interface{}, 0, len(agg.Options))
	for _, o := range agg.Options {
		opts = append(opts, map[string]interface{}{
			"normal_price_thb":  o.NormalPrice,
			"tagthai_price_thb": o.TagthaiPrice,
		})
	}
	brs := make([]map[string]interface{}, 0, len(agg.Branches))
	for _, b := range agg.Branches {
		ints := make([]map[string]interface{}, 0, len(b.Interests))
		for _, in := range b.Interests {
			ints = append(ints, map[string]interface{}{"id": in.ID, "name": in.Name})
		}
		brs = append(brs, map[string]interface{}{
			"branch_id":   b.BranchID,
			"name":        b.BranchName,
			"province_id": b.ProvinceID,
			"interests":   ints,
			"updated_at":  b.UpdatedAt,
		})
	}
	body, _ := elastic.BuildProductDoc(agg.ProductID, agg.ProductName, opts, brs, agg.UpdatedAt)
	return body
}

func buildBranchESDoc(agg *repository.BranchAggregate) []byte {
	ints := make([]map[string]interface{}, 0, len(agg.Interests))
	for _, in := range agg.Interests {
		ints = append(ints, map[string]interface{}{"id": in.ID, "name": in.Name})
	}
	body, _ := elastic.BuildBranchDoc(agg.BranchID, agg.BranchName, agg.ProvinceID, ints, agg.UpdatedAt)
	return body
}

func parseNameJSON(raw string) map[string]string {
	m := map[string]string{}
	_ = json.Unmarshal([]byte(raw), &m)
	return m
}
