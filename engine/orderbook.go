package engine

const MaxTicks = 65536

type Order struct {
Side      string `json:"side"`
PriceTick uint16 `json:"price_tick"`
Qty       int64  `json:"qty"`
}

type TopOfBook struct {
BestBidTick uint16 `json:"best_bid_tick"`
BestBidQty  int64  `json:"best_bid_qty"`
BestAskTick uint16 `json:"best_ask_tick"`
BestAskQty  int64  `json:"best_ask_qty"`
}

type OrderBook struct {
bids    [MaxTicks]int64
asks    [MaxTicks]int64
bestBid int
bestAsk int
}

func NewOrderBook() *OrderBook {
return &OrderBook{
bestBid: -1,
bestAsk: MaxTicks,
}
}

func (ob *OrderBook) AddBid(tick uint16, qty int64) int64 {
t := int(tick)
for qty > 0 && ob.bestAsk <= t && ob.bestAsk < MaxTicks {
avail := ob.asks[ob.bestAsk]
if avail <= qty {
qty -= avail
ob.asks[ob.bestAsk] = 0
ob.advanceAsk()
} else {
ob.asks[ob.bestAsk] -= qty
qty = 0
}
}
if qty > 0 {
ob.bids[t] += qty
if t > ob.bestBid {
ob.bestBid = t
}
}
return qty
}

func (ob *OrderBook) AddAsk(tick uint16, qty int64) int64 {
t := int(tick)
for qty > 0 && ob.bestBid >= t && ob.bestBid >= 0 {
avail := ob.bids[ob.bestBid]
if avail <= qty {
qty -= avail
ob.bids[ob.bestBid] = 0
ob.retreatBid()
} else {
ob.bids[ob.bestBid] -= qty
qty = 0
}
}
if qty > 0 {
ob.asks[t] += qty
if t < ob.bestAsk {
ob.bestAsk = t
}
}
return qty
}

func (ob *OrderBook) advanceAsk() {
for ob.bestAsk < MaxTicks && ob.asks[ob.bestAsk] == 0 {
ob.bestAsk++
}
}

func (ob *OrderBook) retreatBid() {
for ob.bestBid >= 0 && ob.bids[ob.bestBid] == 0 {
ob.bestBid--
}
}

func (ob *OrderBook) TOB() TopOfBook {
var tob TopOfBook
if ob.bestBid >= 0 {
tob.BestBidTick = uint16(ob.bestBid)
tob.BestBidQty = ob.bids[ob.bestBid]
}
if ob.bestAsk < MaxTicks {
tob.BestAskTick = uint16(ob.bestAsk)
tob.BestAskQty = ob.asks[ob.bestAsk]
}
return tob
}