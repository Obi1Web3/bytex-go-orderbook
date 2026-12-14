package engine

import "testing"

func TestOrderBook(t *testing.T) {
ob := NewOrderBook()
ob.PlaceLimit(false, 10050, 10)
if filled := ob.PlaceLimit(true, 10050, 10); filled != 10 {
t.Fatalf("expected 10 filled, got %d", filled)
}
}

func BenchmarkOrderBookMatch(b *testing.B) {
ob := NewOrderBook()
b.ReportAllocs()
b.ResetTimer()
for i := 0; i < b.N; i++ {
ob.PlaceLimit(false, 10000, 10)
ob.PlaceLimit(true, 10000, 10)
}
}