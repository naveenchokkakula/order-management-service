package main

import (
	"log"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"

	"order-service/api"
	"order-service/dataservice"
	"order-service/queue"
)

func main() {

	// Connect to MySQL
	db, err := sqlx.Connect("mysql", "root:root@tcp(localhost:3306)/orderdb?parseTime=true")
	if err != nil {
		log.Fatal("failed to connect to database: ", err)
	}
	defer db.Close()

	// Create DataStore
	store := dataservice.NewDataStore(db)

	//  Create Kafka Producers
	kafkaCreate := queue.NewKafkaProducer("localhost:9092", "order_created")
	kafkaUpdate := queue.NewKafkaProducer("localhost:9092", "order_status_updated")
	defer kafkaCreate.Close()
	defer kafkaUpdate.Close()

	// Step 4: Create Service (bizlogic)
	service := api.NewService(store, kafkaCreate, kafkaUpdate)

	// Step 5: Create Controller
	controller := api.NewController(service)

	// Step 6: Create Router
	router := gin.Default()

	// Step 7: Register Routes
	api.RegisterRoutes(router, controller)

	// Step 8: Start Server
	log.Println("server running on port 8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal("failed to start server: ", err)
	}
}
