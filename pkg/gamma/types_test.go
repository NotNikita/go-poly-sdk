//go:build !integration

package gamma

import (
	"testing"
)

func TestMarket_Helpers(t *testing.T) {
	tests := []struct {
		name   string
		market Market
		want   struct {
			isActive     bool
			isClosed     bool
			canTrade     bool
			midPrice     float64
			hasLiquidity bool
		}
	}{
		{
			name: "active tradeable market",
			market: Market{
				Active:          boolPtr(true),
				Closed:          boolPtr(false),
				EnableOrderBook: boolPtr(true),
				AcceptingOrders: boolPtr(true),
				BestBid:         float64Ptr(0.50),
				BestAsk:         float64Ptr(0.52),
				LiquidityNum:    float64Ptr(10000),
			},
			want: struct {
				isActive     bool
				isClosed     bool
				canTrade     bool
				midPrice     float64
				hasLiquidity bool
			}{
				isActive:     true,
				isClosed:     false,
				canTrade:     true,
				midPrice:     0.51,
				hasLiquidity: true,
			},
		},
		{
			name: "closed market",
			market: Market{
				Active: boolPtr(false),
				Closed: boolPtr(true),
			},
			want: struct {
				isActive     bool
				isClosed     bool
				canTrade     bool
				midPrice     float64
				hasLiquidity bool
			}{
				isActive:     false,
				isClosed:     true,
				canTrade:     false,
				midPrice:     0,
				hasLiquidity: false,
			},
		},
	}

	//nolint:dupl // Test patterns are inherently similar
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.market.IsActive(); got != tt.want.isActive {
				t.Errorf("IsActive() = %v, want %v", got, tt.want.isActive)
			}
			if got := tt.market.IsClosed(); got != tt.want.isClosed {
				t.Errorf("IsClosed() = %v, want %v", got, tt.want.isClosed)
			}
			if got := tt.market.CanTrade(); got != tt.want.canTrade {
				t.Errorf("CanTrade() = %v, want %v", got, tt.want.canTrade)
			}
			if got := tt.market.GetMidPrice(); got != tt.want.midPrice {
				t.Errorf("GetMidPrice() = %v, want %v", got, tt.want.midPrice)
			}
			if got := tt.market.HasLiquidity(); got != tt.want.hasLiquidity {
				t.Errorf("HasLiquidity() = %v, want %v", got, tt.want.hasLiquidity)
			}
		})
	}
}

func TestMarket_ToSummary(t *testing.T) {
	market := Market{
		ID:              "market-123",
		ConditionID:     "cond-456",
		Question:        stringPtr("Will it rain?"),
		Active:          boolPtr(true),
		Closed:          boolPtr(false),
		Volume24hr:      float64Ptr(5000),
		LiquidityNum:    float64Ptr(10000),
		BestBid:         float64Ptr(0.45),
		BestAsk:         float64Ptr(0.55),
		EnableOrderBook: boolPtr(true),
		AcceptingOrders: boolPtr(true),
	}

	summary := market.ToSummary()

	if summary.ID != "market-123" {
		t.Errorf("Summary.ID = %v, want market-123", summary.ID)
	}
	if summary.Question != "Will it rain?" {
		t.Errorf("Summary.Question = %v, want 'Will it rain?'", summary.Question)
	}
	if summary.Volume24hr != 5000 {
		t.Errorf("Summary.Volume24hr = %v, want 5000", summary.Volume24hr)
	}
	if summary.MidPrice != 0.5 {
		t.Errorf("Summary.MidPrice = %v, want 0.5", summary.MidPrice)
	}
	if !summary.CanTrade {
		t.Error("Summary.CanTrade = false, want true")
	}
}

func TestEvent_Helpers(t *testing.T) {
	tests := []struct {
		name  string
		event Event
		want  struct {
			isActive    bool
			isClosed    bool
			isLive      bool
			hasMarkets  bool
			activeCount int
		}
	}{
		{
			name: "active event with markets",
			event: Event{
				Active: boolPtr(true),
				Closed: boolPtr(false),
				Live:   boolPtr(true),
				Markets: []Market{
					{Active: boolPtr(true)},
					{Active: boolPtr(true)},
					{Active: boolPtr(false)},
				},
			},
			want: struct {
				isActive    bool
				isClosed    bool
				isLive      bool
				hasMarkets  bool
				activeCount int
			}{
				isActive:    true,
				isClosed:    false,
				isLive:      true,
				hasMarkets:  true,
				activeCount: 2,
			},
		},
		{
			name: "closed event",
			event: Event{
				Active: boolPtr(false),
				Closed: boolPtr(true),
			},
			want: struct {
				isActive    bool
				isClosed    bool
				isLive      bool
				hasMarkets  bool
				activeCount int
			}{
				isActive:    false,
				isClosed:    true,
				isLive:      false,
				hasMarkets:  false,
				activeCount: 0,
			},
		},
	}

	//nolint:dupl // Test patterns are inherently similar
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.event.IsActive(); got != tt.want.isActive {
				t.Errorf("IsActive() = %v, want %v", got, tt.want.isActive)
			}
			if got := tt.event.IsClosed(); got != tt.want.isClosed {
				t.Errorf("IsClosed() = %v, want %v", got, tt.want.isClosed)
			}
			if got := tt.event.IsLive(); got != tt.want.isLive {
				t.Errorf("IsLive() = %v, want %v", got, tt.want.isLive)
			}
			if got := tt.event.HasMarkets(); got != tt.want.hasMarkets {
				t.Errorf("HasMarkets() = %v, want %v", got, tt.want.hasMarkets)
			}
			if got := tt.event.ActiveMarketCount(); got != tt.want.activeCount {
				t.Errorf("ActiveMarketCount() = %v, want %v", got, tt.want.activeCount)
			}
		})
	}
}

func TestEvent_ToSummary(t *testing.T) {
	event := Event{
		ID:         "event-123",
		Title:      stringPtr("Test Event"),
		Slug:       stringPtr("test-event"),
		Active:     boolPtr(true),
		Closed:     boolPtr(false),
		Featured:   boolPtr(true),
		Volume24hr: float64Ptr(50000),
		Liquidity:  float64Ptr(100000),
		Live:       boolPtr(true),
		Category:   stringPtr("Politics"),
		Markets: []Market{
			{Active: boolPtr(true)},
			{Active: boolPtr(true)},
			{Active: boolPtr(false)},
		},
	}

	summary := event.ToSummary()

	if summary.ID != "event-123" {
		t.Errorf("Summary.ID = %v, want event-123", summary.ID)
	}
	if summary.Title != "Test Event" {
		t.Errorf("Summary.Title = %v, want 'Test Event'", summary.Title)
	}
	if summary.MarketCount != 3 {
		t.Errorf("Summary.MarketCount = %v, want 3", summary.MarketCount)
	}
	if summary.ActiveMarketCount != 2 {
		t.Errorf("Summary.ActiveMarketCount = %v, want 2", summary.ActiveMarketCount)
	}
	if !summary.Live {
		t.Error("Summary.Live = false, want true")
	}
}

// Helper functions for tests.
func boolPtr(b bool) *bool {
	return &b
}

func float64Ptr(f float64) *float64 {
	return &f
}

func stringPtr(s string) *string {
	return &s
}
