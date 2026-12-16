package engine

import "testing"

func TestOrderBookMatchAndTOB(t *testing.T) {
ob := NewOrderBook()
ob.AddBid(10000, 10)
ob.AddAsk(10050, 5)

tob := ob.TOB()
if tob.BestBidTick != 10000 || tob.BestBidQty != 10 {
t.Fatalf("unexpected best bid: %+v", tob)
}
if tob.BestAskTick != 10050 || tob.BestAskQty != 5 {
t.Fatalf("unexpected best ask: %+v", tob)
}

// Crossing bid matches resting ask
rem := ob.AddBid(10050, 3)
if rem != 0 || ob.TOB().BestAskQty != 2 {
t.Fatalf("expected partial fill leaving 2 ask qty, got rem=%d tob=%+v", rem, ob.TOB())
}
}

func BenchmarkAddAndMatchZeroAlloc(b *testing.B) {
ob := NewOrderBook()
b.ReportAllocs()
b.ResetTimer()
for i := 0; i < b.N; i++ {
ob.AddBid(10000, 1)
ob.AddAsk(10000, 1)
}
}