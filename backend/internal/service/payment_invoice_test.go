package service

import (
	"testing"

	dbent "github.com/Wei-Shaw/sub2api/ent"
)

func TestInvoiceFeeRateBoundaries(t *testing.T) {
	tests := []struct{ amount, want float64 }{
		{0.01, 0}, {99.99, 0}, {100, 6}, {199.99, 6}, {200, 6}, {499.99, 6},
		{500, 5}, {1599.99, 5}, {1600, 4}, {3999.99, 4}, {4000, 3},
		{9999.99, 3}, {10000, 2},
	}
	for _, tt := range tests {
		if got := invoiceFeeRate(tt.amount); got != tt.want {
			t.Fatalf("invoiceFeeRate(%v) = %v, want %v", tt.amount, got, tt.want)
		}
	}
}

func TestInvoiceMinimumPerPaidOrder(t *testing.T) {
	for _, tc := range []struct {
		name string
		paid []float64
		want float64
	}{
		{"below minimum despite bonus", []float64{99.99}, 0},
		{"exact minimum", []float64{100}, 100},
		{"cannot pool small payments", []float64{60, 40}, 0},
		{"reject mixed batch", []float64{500, 99.99}, 0},
		{"merge eligible payments", []float64{100.01, 399.99}, 500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var orders []*dbent.PaymentOrder
			for _, paid := range tc.paid {
				orders = append(orders, &dbent.PaymentOrder{PayAmount: paid, Amount: 1000})
			}
			if got := invoiceOrderTotal(orders); got != tc.want {
				t.Fatalf("invoice total = %v, want %v", got, tc.want)
			}
		})
	}
}
