package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	_ "github.com/lib/pq"
	"google.golang.org/protobuf/proto"

	pb "hft-exchange-simulator/proto/v1"
)

func main() {
	connStr := "user=user password=password dbname=fulcrum sslmode=disable host=host.minikube.internal port=5432"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	fmt.Println("✅ Successfully connected to PostgreSQL")

	createTableSQL := `
    CREATE TABLE IF NOT EXISTS trades (
        id SERIAL PRIMARY KEY,
        trade_id BIGINT NOT NULL,
        buy_order_id BIGINT NOT NULL,
        sell_order_id BIGINT NOT NULL,
        price DOUBLE PRECISION NOT NULL,
        quantity DOUBLE PRECISION NOT NULL,
        created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
    );`
	if _, err = db.Exec(createTableSQL); err != nil {
		log.Fatalf("Failed to create trades table: %v", err)
	}
	fmt.Println("✅ 'trades' table is ready")

	c, err := kafka.NewConsumer(&kafka.ConfigMap{
		"bootstrap.servers": "host.minikube.internal:9092",
		"group.id":          "settlement-group",
		"auto.offset.reset": "earliest",
	})
	if err != nil {
		log.Fatalf("Failed to create Kafka consumer: %v", err)
	}
	defer c.Close()
	fmt.Println("✅ Kafka Consumer created")

	c.SubscribeTopics([]string{"trades"}, nil)
	fmt.Println("✅ Consumer subscribed to 'trades' topic. Waiting for messages...")

	for {
		msg, err := c.ReadMessage(10 * time.Second)
		if err == nil {
			trade := &pb.Trade{}
			if err := proto.Unmarshal(msg.Value, trade); err != nil {
				log.Printf("Failed to unmarshal trade: %v", err)
				continue
			}
			log.Printf("Received trade for settlement: %+v", trade)

			insertSQL := `INSERT INTO trades (trade_id, buy_order_id, sell_order_id, price, quantity)
                          VALUES ($1, $2, $3, $4, $5)`
			if _, err = db.Exec(insertSQL, trade.TradeId, trade.BuyOrderId, trade.SellOrderId, trade.Price, trade.Quantity); err != nil {
				log.Printf("Failed to insert trade into database: %v", err)
			} else {
				log.Printf("Successfully saved trade %d to database", trade.TradeId)
			}
		} else if !err.(kafka.Error).IsTimeout() {
			fmt.Printf("Consumer error: %v (%v)\n", err, msg)
		}
	}
}