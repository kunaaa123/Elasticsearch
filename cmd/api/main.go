package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"ESSTS/internal/config"
	"ESSTS/internal/database"
	"ESSTS/internal/elastic"
	"ESSTS/internal/events"
	"ESSTS/internal/handlers"
	"ESSTS/internal/mq"
	"ESSTS/internal/repository"
	"ESSTS/internal/service"
)

func main() {
	_ = godotenv.Load(".env")
	cfg := config.LoadConfig()

	fmt.Println("ES_URL:", cfg.ESURL)

	db, err := database.ConnectMySQL(database.Config{
		Host:     cfg.MySQLHost,
		Port:     cfg.MySQLPort,
		User:     cfg.MySQLUser,
		Password: cfg.MySQLPass,
		Database: cfg.MySQLDB,
	})
	if err != nil {
		log.Fatalf("MySQL connect error: %v", err)
	}

	// 3) Event producer (RabbitMQ)
	mqProd, err := mq.NewProducer(mq.ProducerConfig{
		URL:          cfg.MQURL,
		Exchange:     cfg.MQExchange,
		ExchangeType: cfg.MQExchangeType,
	})
	if err != nil {
		log.Fatalf("mq producer error: %v", err)
	}
	producer := events.NewEventProducerWithMQ(mqProd, cfg.MQRoutingKey)

	// 4) Repositories
	branchRepo := repository.NewBranchRepository()
	productRepo := repository.NewProductRepository()
	interestRepo := repository.NewInterestRepository()
	productOptionRepo := repository.NewProductOptionRepository()

	// 5) Services
	branchSvc := service.NewBranchService(db, branchRepo, producer)
	productSvc := service.NewProductService(db, productRepo, producer)
	interestSvc := service.NewInterestService(db, interestRepo, producer)
	productOptionSvc := service.NewProductOptionService(db, productOptionRepo, producer)

	// 6) Handlers
	branchHandler := handlers.NewBranchHandler(branchSvc)
	productHandler := handlers.NewProductHandler(productSvc)
	interestHandler := handlers.NewInterestHandler(interestSvc)
	productOptionHandler := handlers.NewProductOptionHandler(productOptionSvc)

	// 7) Router
	r := gin.Default()

	branches := r.Group("/branches")
	{
		branches.PUT("/:id", branchHandler.UpdateBranch)
		branches.DELETE("/:id", branchHandler.DeleteBranch)
	}

	products := r.Group("/products")
	{
		products.PUT("/:id", productHandler.UpdateProduct)
		products.DELETE("/:id", productHandler.DeleteProduct)
	}

	interests := r.Group("/interests")
	{
		interests.PUT("/:id", interestHandler.UpdateInterest)
		interests.DELETE("/:id", interestHandler.DeleteInterest)
	}

	productOptions := r.Group("/product-options")
	{
		productOptions.PUT("/:id", productOptionHandler.UpdateProductOption)
		productOptions.DELETE("/:id", productOptionHandler.DeleteProductOption)
	}

	// 8) Start
	esClient := elastic.NewClient(cfg.ESURL)
	searchHandler := handlers.NewSearchHandler(esClient, cfg.ESProductIndex)
	r.GET("/search/products", searchHandler.SearchProducts)

	log.Println("API listening :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
