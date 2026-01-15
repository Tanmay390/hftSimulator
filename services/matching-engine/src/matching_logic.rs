use std::collections::BTreeMap;
use crate::data_structures::{Order, OrderSide, Trade};
use chrono::Utc;

pub struct OrderBook {
    pub bids: BTreeMap<u64, Vec<Order>>,
    pub asks: BTreeMap<u64, Vec<Order>>,
    trade_id_counter: u64,
}

impl OrderBook {
    pub fn new() -> OrderBook {
        OrderBook {
            bids: BTreeMap::new(),
            asks: BTreeMap::new(),
            trade_id_counter: 0,
        }
    }

    pub fn add_order(&mut self, mut order: Order) -> Vec<Trade> {
        let mut trades = Vec::new();

        match order.side {
            OrderSide::Buy => {
                self.match_buy_order(&mut order, &mut trades);
                if order.quantity > 0.0 {
                    let price_key = (order.price * 100.0) as u64;
                    self.bids.entry(price_key).or_default().push(order);
                }
            }
            OrderSide::Sell => {
                self.match_sell_order(&mut order, &mut trades);
                if order.quantity > 0.0 {
                    let price_key = (order.price * 100.0) as u64;
                    self.asks.entry(price_key).or_default().push(order);
                }
            }
        }
        trades
    }

    fn match_buy_order(&mut self, buy_order: &mut Order, trades: &mut Vec<Trade>) {
        let mut empty_asks = Vec::new();

        for (&price, orders_at_price) in self.asks.iter_mut() {
            if buy_order.price * 100.0 < price as f64 {
                break;
            }
            if buy_order.quantity == 0.0 {
                break;
            }

            let mut filled_order_indices = Vec::new();
            for (i, sell_order) in orders_at_price.iter_mut().enumerate() {
                if buy_order.quantity == 0.0 {
                    break;
                }

                let trade_quantity = buy_order.quantity.min(sell_order.quantity);
                self.trade_id_counter += 1;

                trades.push(Trade {
                    trade_id: self.trade_id_counter,
                    buy_order_id: buy_order.order_id,
                    sell_order_id: sell_order.order_id,
                    price: sell_order.price,
                    quantity: trade_quantity,
                    timestamp: Utc::now(),
                });

                buy_order.quantity -= trade_quantity;
                sell_order.quantity -= trade_quantity;

                if sell_order.quantity == 0.0 {
                    filled_order_indices.push(i);
                }
            }

            for i in filled_order_indices.iter().rev() {
                orders_at_price.remove(*i);
            }

            if orders_at_price.is_empty() {
                empty_asks.push(price);
            }
        }

        for price in empty_asks {
            self.asks.remove(&price);
        }
    }

    fn match_sell_order(&mut self, sell_order: &mut Order, trades: &mut Vec<Trade>) {
        let mut empty_bids = Vec::new();

        for (&price, orders_at_price) in self.bids.iter_mut().rev() {
            if sell_order.price * 100.0 > price as f64 {
                break;
            }
            if sell_order.quantity == 0.0 {
                break;
            }

            let mut filled_order_indices = Vec::new();
            for (i, buy_order) in orders_at_price.iter_mut().enumerate() {
                if sell_order.quantity == 0.0 {
                    break;
                }

                let trade_quantity = sell_order.quantity.min(buy_order.quantity);
                self.trade_id_counter += 1;

                trades.push(Trade {
                    trade_id: self.trade_id_counter,
                    buy_order_id: buy_order.order_id,
                    sell_order_id: sell_order.order_id,
                    price: buy_order.price,
                    quantity: trade_quantity,
                    timestamp: Utc::now(),
                });

                sell_order.quantity -= trade_quantity;
                buy_order.quantity -= trade_quantity;

                if buy_order.quantity == 0.0 {
                    filled_order_indices.push(i);
                }
            }

            for i in filled_order_indices.iter().rev() {
                orders_at_price.remove(*i);
            }

            if orders_at_price.is_empty() {
                empty_bids.push(price);
            }
        }
        
        for price in empty_bids {
            self.bids.remove(&price);
        }
    }
}