package main

import (
"encoding/json"
"fmt"
"log"
"net/http"

"github.com/Obi1Web3/bytex-go-orderbook/engine"
)

type orderReq struct {
Side      string json:"side"
PriceTick int64  json:"price_tick"
Qty       int64  json:"qty"
}

func main() {
ob := engine.NewOrderBook()
http.HandleFunc("/order", func(w http.ResponseWriter, r *http.Request) {
var req orderReq
if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
http.Error(w, err.Error(), http.StatusBadRequest)
return
}
side := engine.Buy
if req.Side == "sell" || req.Side == "SELL" {
side = engine.Sell
}
id, trades, err := ob.PlaceLimit(side, req.PriceTick, req.Qty)
if err != nil {
http.Error(w, err.Error(), http.StatusBadRequest)
return
}
w.Header().Set("Content-Type", "application/json")
_ = json.NewEncoder(w).Encode(map[string]any{"order_id": id, "trades": trades})
})
http.HandleFunc("/tob", func(w http.ResponseWriter, r *http.Request) {
bid, ask := ob.BestBidAsk()
w.Header().Set("Content-Type", "application/json")
_ = json.NewEncoder(w).Encode(map[string]int64{"best_bid": bid, "best_ask": ask})
})
fmt.Println("Bytex Go Matching Engine listening on :8084")
log.Fatal(http.ListenAndServe(":8084", nil))
}