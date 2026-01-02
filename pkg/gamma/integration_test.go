//go:build integration

package gamma

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"
)

const (
	gammaAPIBaseURL = "https://gamma-api.polymarket.com"
	testTimeout     = 30 * time.Second
)

// TestMarkets_FetchAndParse tests fetching markets from the real API and parsing them.
func TestMarkets_FetchAndParse(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	// Fetch a small set of markets
	url := fmt.Sprintf("%s/markets?limit=2", gammaAPIBaseURL)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	client := &http.Client{Timeout: testTimeout}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to fetch markets: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read response body: %v", err)
	}

	var markets []Market
	if err := json.Unmarshal(body, &markets); err != nil {
		t.Fatalf("Failed to parse markets: %v", err)
	}

	if len(markets) == 0 {
		t.Fatal("Expected at least one market, got none")
	}

	t.Logf("✓ Successfully fetched and parsed %d markets", len(markets))

	// Validate first market has basic fields
	market := markets[0]
	if market.ID == "" {
		t.Error("Market ID is empty")
	}
	if market.ConditionID == "" {
		t.Error("Market ConditionID is empty")
	}

	t.Logf("✓ Sample market ID: %s", market.ID)
	t.Logf("✓ Sample market condition: %s", market.ConditionID)

	// Test helper methods work with real data
	t.Run("HelperMethods", func(t *testing.T) {
		for i, m := range markets {
			// These should not panic
			_ = m.IsActive()
			_ = m.IsClosed()
			_ = m.IsArchived()
			_ = m.CanTrade()
			_ = m.GetQuestion()
			_ = m.GetVolume24h()
			_ = m.GetLiquidity()
			_ = m.GetBestBid()
			_ = m.GetBestAsk()
			_ = m.GetMidPrice()
			_ = m.GetSpread()
			_ = m.HasLiquidity()

			summary := m.ToSummary()
			if summary.ID == "" {
				t.Errorf("Market %d: ToSummary() returned empty ID", i)
			}
		}
		t.Logf("✓ All helper methods work correctly on %d markets", len(markets))
	})
}

// TestMarkets_FetchWithFilters tests various query parameters.
func TestMarkets_FetchWithFilters(t *testing.T) {
	tests := []struct {
		name   string
		params string
	}{
		{
			name:   "active markets",
			params: "?active=true&limit=5",
		},
		{
			name:   "closed markets",
			params: "?closed=true&limit=5",
		},
		{
			name:   "with minimum liquidity",
			params: "?liquidity_num_min=1000&limit=5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
			defer cancel()

			url := fmt.Sprintf("%s/markets%s", gammaAPIBaseURL, tt.params)

			req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}

			client := &http.Client{Timeout: testTimeout}
			resp, err := client.Do(req)
			if err != nil {
				t.Fatalf("Failed to fetch markets: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				body, _ := io.ReadAll(resp.Body)
				t.Fatalf("API returned status %d: %s", resp.StatusCode, string(body))
			}

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatalf("Failed to read response body: %v", err)
			}

			var markets []Market
			if err := json.Unmarshal(body, &markets); err != nil {
				t.Fatalf("Failed to parse markets: %v", err)
			}

			t.Logf("✓ Successfully fetched %d markets with filter: %s", len(markets), tt.params)
		})
	}
}

// TestMarkets_FieldCoverage analyzes which fields are actually populated by the API.
func TestMarkets_FieldCoverage(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	url := fmt.Sprintf("%s/markets?limit=50", gammaAPIBaseURL)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	client := &http.Client{Timeout: testTimeout}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to fetch markets: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Skipf("API unavailable, status: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read response body: %v", err)
	}

	var markets []Market
	if err := json.Unmarshal(body, &markets); err != nil {
		t.Fatalf("Failed to parse markets: %v", err)
	}

	if len(markets) == 0 {
		t.Skip("No markets returned")
	}

	// Parse as raw JSON to detect fields
	var rawMarkets []map[string]interface{}
	if err := json.Unmarshal(body, &rawMarkets); err != nil {
		t.Fatalf("Failed to parse raw markets: %v", err)
	}

	// Count unique fields across all markets
	fieldCount := make(map[string]int)
	for _, raw := range rawMarkets {
		for field := range raw {
			fieldCount[field]++
		}
	}

	t.Logf("API returned %d unique fields across %d markets", len(fieldCount), len(markets))
	t.Logf("Most common fields:")

	// Show top 10 most common fields
	type fieldStat struct {
		name  string
		count int
	}
	var stats []fieldStat
	for field, count := range fieldCount {
		stats = append(stats, fieldStat{field, count})
	}

	// Sort by count (simple bubble sort for small data)
	for i := 0; i < len(stats); i++ {
		for j := i + 1; j < len(stats); j++ {
			if stats[j].count > stats[i].count {
				stats[i], stats[j] = stats[j], stats[i]
			}
		}
	}

	for i := 0; i < 10 && i < len(stats); i++ {
		percentage := float64(stats[i].count) / float64(len(markets)) * 100
		t.Logf("  - %s: %.1f%% (%d/%d markets)",
			stats[i].name, percentage, stats[i].count, len(markets))
	}
}

// TestMarkets_NilSafety ensures helper methods handle nil pointers correctly.
func TestMarkets_NilSafety(t *testing.T) {
	// Create market with all nil optional fields
	market := Market{
		ID:          "test-id",
		ConditionID: "test-condition",
	}

	// These should not panic with nil fields
	if market.IsActive() {
		t.Error("Expected IsActive() to return false for nil Active field")
	}
	if market.IsClosed() {
		t.Error("Expected IsClosed() to return false for nil Closed field")
	}
	if market.CanTrade() {
		t.Error("Expected CanTrade() to return false for nil fields")
	}
	if market.GetQuestion() != "" {
		t.Error("Expected GetQuestion() to return empty string for nil Question")
	}
	if market.GetVolume24h() != 0 {
		t.Error("Expected GetVolume24h() to return 0 for nil Volume24hr")
	}
	if market.GetMidPrice() != 0 {
		t.Error("Expected GetMidPrice() to return 0 for nil bid/ask")
	}
	if market.HasLiquidity() {
		t.Error("Expected HasLiquidity() to return false for nil LiquidityNum")
	}

	// ToSummary should work without panic
	summary := market.ToSummary()
	if summary.ID != "test-id" {
		t.Error("ToSummary() should preserve ID")
	}

	t.Log("✓ All helper methods handle nil fields correctly")
}
