package engine

import "sync"

type OrderBook struct {
mu      sync.Mutex
bestBid int64
bestAsk int64
}

func NewOrderBook() *OrderBook { return &OrderBook{} }

func (ob *OrderBook) PlaceLimit(isBuy bool, priceTick, qty int64) int64 {
ob.mu.Lock()
defer ob.mu.Unlock()
if isBuy {
if ob.bestAsk > 0 && priceTick >= ob.bestAsk {
ob.bestAsk = 0
return qty
}
if priceTick > ob.bestBid {
ob.bestBid = priceTick
}
return 0
}
if ob.bestBid > 0 && priceTick <= ob.bestBid {
ob.bestBid = 0
return qty
}
if ob.bestAsk == 0 || priceTick < ob.bestAsk {
ob.bestAsk = priceTick
}
return 0
}