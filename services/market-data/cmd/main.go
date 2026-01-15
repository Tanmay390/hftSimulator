package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/proto"

	pb "hft-exchange-simulator/proto/v1"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type ClientManager struct {
	clients map[*websocket.Conn]bool
	mutex   sync.Mutex
}

func (cm *ClientManager) addClient(conn *websocket.Conn) {
	cm.mutex.Lock()
	defer cm.mutex.Unlock()
	cm.clients[conn] = true
}

func (cm *ClientManager) removeClient(conn *websocket.Conn) {
	cm.mutex.Lock()
	defer cm.mutex.Unlock()
	delete(cm.clients, conn)
}

func (cm *ClientManager) broadcast(message []byte) {
	cm.mutex.Lock()
	defer cm.mutex.Unlock()
	for client := range cm.clients {
		client.WriteMessage(websocket.TextMessage, message)
	}
}

func main() {
	clientManager := &ClientManager{ clients: make(map[*websocket.Conn]bool) }

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		handleConnections(w, r, clientManager)
	})
	go func() {
		fmt.Println("✅ WebSocket server listening on :8080")
		if err := http.ListenAndServe(":8080", nil); err != nil {
			log.Fatalf("WebSocket server failed: %v", err)
		}
	}()

	c, err := kafka.NewConsumer(&kafka.ConfigMap{
		"bootstrap.servers": "host.minikube.internal:9092",
		"group.id":          "market-data-group",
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
		msg, err := c.ReadMessage(-1)
		if err == nil {
			trade := &pb.Trade{}
			if err := proto.Unmarshal(msg.Value, trade); err != nil {
				log.Printf("Failed to unmarshal trade: %v", err)
				continue
			}
			log.Printf("Received trade for broadcast: %+v", trade)
			tradeJSON := fmt.Sprintf(`{"tradeId":%d,"price":%f,"quantity":%f}`, trade.TradeId, trade.Price, trade.Quantity)
			clientManager.broadcast([]byte(tradeJSON))
		} else {
			fmt.Printf("Consumer error: %v (%v)\n", err, msg)
		}
	}
}

func handleConnections(w http.ResponseWriter, r *http.Request, cm *ClientManager) {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil { log.Fatal(err) }
	defer ws.Close()
	cm.addClient(ws)
	defer cm.removeClient(ws)
	for {
		if _, _, err := ws.ReadMessage(); err != nil { break }
	}
}