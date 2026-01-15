package main

import (
	"context"
	"fmt"
	"log"
	"net"

	pb "hft-exchange-simulator/proto/v1"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
)

type server struct {
	pb.UnimplementedOrderServiceServer
	kafkaProducer *kafka.Producer
}

func (s *server) SubmitOrder(ctx context.Context, in *pb.OrderRequest) (*pb.OrderResponse, error) {
	log.Printf("Received order: UserID=%s Symbol=%s", in.UserId, in.Symbol)

	msgBytes, err := proto.Marshal(in)
	if err != nil {
		log.Printf("Failed to marshal order: %v", err)
		return &pb.OrderResponse{Status: "FAILED"}, err
	}

	topic := "orders"
	err = s.kafkaProducer.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{Topic: &topic, Partition: kafka.PartitionAny},
		Value:          msgBytes,
	}, nil)

	if err != nil {
		log.Printf("Failed to produce message to Kafka: %v", err)
		return &pb.OrderResponse{Status: "FAILED"}, err
	}

	return &pb.OrderResponse{OrderId: "order-123", Status: "QUEUED"}, nil
}

func main() {
	p, err := kafka.NewProducer(&kafka.ConfigMap{"bootstrap.servers": "host.minikube.internal:9092"})
	if err != nil {
		log.Fatalf("Failed to create Kafka producer: %v", err)
	}
	defer p.Close()
	fmt.Println("✅ Kafka producer created")

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterOrderServiceServer(s, &server{kafkaProducer: p})

	fmt.Println("✅ Order Gateway Service listening on port 50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}