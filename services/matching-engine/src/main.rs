mod data_structures;
mod matching_logic;

use data_structures::{Order, OrderSide};
use matching_logic::OrderBook;
use prost::Message;
use rdkafka::config::ClientConfig;
use rdkafka::consumer::{CommitMode, Consumer, StreamConsumer};
use rdkafka::message::Message as KafkaMessage;
use rdkafka::producer::{FutureProducer, FutureRecord};
use std::time::Duration;

pub mod order {
    tonic::include_proto!("v1");
}

impl From<i32> for OrderSide {
    fn from(item: i32) -> Self {
        match item {
            0 => OrderSide::Buy,
            _ => OrderSide::Sell,
        }
    }
}

#[tokio::main]
async fn main() {
    println!("--- Starting Matching Engine...");

    let mut order_book = OrderBook::new();
    let mut order_id_counter: u64 = 0;
    

    let consumer: StreamConsumer = ClientConfig::new()
        .set("group.id", "matching-engine-group")
        .set("bootstrap.servers", "host.minikube.internal:9092")
        .set("auto.offset.reset", "earliest")
        .create()
        .expect("Consumer creation failed");
    consumer.subscribe(&["orders"]).expect("Can't subscribe");
    println!("--- Consumer subscribed. Waiting for orders...");

    let producer: FutureProducer = ClientConfig::new()
        .set("bootstrap.servers", "host.minikube.internal:9092")
        .set("message.timeout.ms", "5000")
        .create()
        .expect("Producer creation failed");
    println!("--- Kafka Producer created.");

    loop {
        match consumer.recv().await {
            Err(e) => eprintln!("Kafka error: {}", e),
            Ok(m) => {
                if let Some(payload) = m.payload() {
                    match order::OrderRequest::decode(payload) {
                        Ok(proto_order) => {
                            order_id_counter += 1;
                            let new_order = Order {
                                order_id: order_id_counter,
                                user_id: proto_order.user_id.parse().unwrap_or(0),
                                side: OrderSide::from(proto_order.side),
                                price: proto_order.price,
                                quantity: proto_order.quantity,
                                timestamp: chrono::Utc::now(),
                            };

                            let trades = order_book.add_order(new_order);

                            if !trades.is_empty() {
                                println!("--- Trades Executed ---");
                                for trade in trades {
                                    println!("{:?}", trade);

                                    let proto_trade = order::Trade {
                                        trade_id: trade.trade_id,
                                        buy_order_id: trade.buy_order_id,
                                        sell_order_id: trade.sell_order_id,
                                        price: trade.price,
                                        quantity: trade.quantity,
                                    };

                                    let mut trade_payload = Vec::new();
                                    proto_trade.encode(&mut trade_payload).unwrap();
                                    let trade_key = trade.trade_id.to_string();
                                    let record = FutureRecord::to("trades")
                                        .payload(&trade_payload)
                                        .key(&trade_key);
                                    
                                    if let Err(e) = producer.send(record, Duration::from_secs(0)).await {
                                        eprintln!("Failed to produce trade message: {:?}", e);
                                    } else {
                                        println!("Published trade {:?} to Kafka", trade.trade_id);
                                    }
                                }
                            }
                        }
                        Err(e) => eprintln!("Failed to deserialize order: {}", e),
                    }
                }
                consumer.commit_message(&m, CommitMode::Async).unwrap();
            }
        };
    }
}