package service

import "testing"

func TestInvoiceFeeRateBoundaries(t *testing.T) {
	tests := []struct{ amount, want float64 }{
		{0.01, 9}, {99.99, 9}, {100, 6}, {199.99, 6}, {200, 6}, {499.99, 6},
		{500, 5}, {1599.99, 5}, {1600, 4}, {3999.99, 4}, {4000, 3},
		{9999.99, 3}, {10000, 2},
	}
	for _, tt := range tests {
		if got := invoiceFeeRate(tt.amount); got != tt.want {
			t.Fatalf("invoiceFeeRate(%v) = %v, want %v", tt.amount, got, tt.want)
		}
	}
}
