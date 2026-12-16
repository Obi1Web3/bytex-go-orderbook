package main

import (
"encoding/json"
"log"
"net/http"
"sync"

"github.com/Obi1Web3/bytex-go-orderbook/engine"
)

func main() {
ob := engine.NewOrderBook()
var mu sync.Mutex

http.HandleFunc("/order", func(w http.ResponseWriter, r *http.Request) {
var ord engine.Order
if err := json.NewDecoder(r.Body).Decode(&ord); err != nil {
http.Error(w, err.Error(), http.StatusBadRequest)
return
}
mu.Lock()
var rem int64
if ord.Side == "buy" {
rem = ob.AddBid(ord.PriceTick, ord.Qty)
} else {
rem = ob.AddAsk(ord.PriceTick, ord.Qty)
}
tob := ob.TOB()
mu.Unlock()

w.Header().Set("Content-Type", "application/json")
_ = json.NewEncoder(w).Encode(map[string]any{"remaining_qty": rem, "tob": tob})
})

http.HandleFunc("/tob", func(w http.ResponseWriter, r *http.Request) {
mu.Lock()
tob := ob.TOB()
mu.Unlock()
w.Header().Set("Content-Type", "application/json")
_ = json.NewEncoder(w).Encode(tob)
})

log.Fatal(http.ListenAndServe(":8084", nil))
}