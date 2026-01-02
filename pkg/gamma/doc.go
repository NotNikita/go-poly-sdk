// Package gamma provides a client for the Polymarket Gamma API.
//
// The Gamma API provides market discovery and metadata, including events,
// markets, tags, and search functionality. All endpoints are public and
// do not require authentication.
//
// # API Documentation
//
// Official Polymarket Gamma API documentation:
//   - Markets: https://docs.polymarket.com/developers/gamma-markets-api/get-markets
//   - Events: https://docs.polymarket.com/developers/gamma-markets-api/get-events
//   - Overview: https://docs.polymarket.com/developers/gamma-markets-api
//
// # Rate Limits
//
// The Gamma API has the following rate limits:
//   - /events endpoint: 100 requests per 10 seconds
//   - /markets endpoint: 125 requests per 10 seconds
//   - Other endpoints: 100 requests per 10 seconds
//
// # Basic Usage
//
// Create a client and fetch markets:
//
//	import "github.com/NotNikita/go-poly-sdk/pkg/gamma"
//
//	client, err := gamma.New()
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	ctx := context.Background()
//	markets, err := client.GetMarkets(ctx, &gamma.MarketsQueryParams{
//	    Limit:  intPtr(10),
//	    Active: boolPtr(true),
//	})
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	for _, market := range markets {
//	    fmt.Printf("%s: %s\n", market.ID, market.GetQuestion())
//	}
//
// # Filtering and Pagination
//
// Use query parameters to filter results:
//
//	// Get active markets with high liquidity
//	markets, err := client.GetMarkets(ctx, &gamma.MarketsQueryParams{
//	    Limit:           intPtr(50),
//	    Active:          boolPtr(true),
//	    LiquidityNumMin: float64Ptr(10000),
//	    Order:           stringPtr("volume_num"),
//	    Ascending:       boolPtr(false),
//	})
//
//	// Get closed events
//	events, err := client.GetEvents(ctx, &gamma.EventsQueryParams{
//	    Closed: boolPtr(true),
//	    Limit:  intPtr(20),
//	})
//
// # Market Summaries
//
// For efficient listings, use the ToSummary() method:
//
//	markets, _ := client.GetMarkets(ctx, nil)
//	for _, market := range markets {
//	    summary := market.ToSummary()
//	    if summary.CanTrade {
//	        fmt.Printf("%s: Bid %.2f / Ask %.2f\n",
//	            summary.Question, summary.BestBid, summary.BestAsk)
//	    }
//	}
//
// # Event Relationships
//
// Events contain arrays of markets:
//
//	event, err := client.GetEvent(ctx, "event-id")
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	fmt.Printf("Event: %s\n", event.GetTitle())
//	fmt.Printf("Markets: %d active, %d total\n",
//	    event.ActiveMarketCount(), event.MarketCount())
//
//	for _, market := range event.Markets {
//	    if market.CanTrade() {
//	        fmt.Printf("  - %s\n", market.GetQuestion())
//	    }
//	}
//
// # Configuration
//
// Customize the client with options:
//
//	client, err := gamma.New(
//	    gamma.WithTimeout(60*time.Second),
//	    gamma.WithMaxRetries(5),
//	    gamma.WithLogger(myLogger),
//	)
//
// # Helper Methods
//
// Both Market and Event types provide helper methods for common operations:
//
//	// Market helpers
//	market.IsActive()       // Check if market is active
//	market.CanTrade()       // Check if market can be traded
//	market.GetMidPrice()    // Calculate mid price from bid/ask
//	market.HasLiquidity()   // Check if market has liquidity
//
//	// Event helpers
//	event.IsActive()        // Check if event is active
//	event.IsLive()          // Check if event is currently live
//	event.MarketCount()     // Get number of markets
//	event.ActiveMarketCount() // Get number of active markets
//
// # Error Handling
//
// The client returns standard Go errors that can be checked:
//
//	markets, err := client.GetMarkets(ctx, params)
//	if err != nil {
//	    // Handle error (network, rate limit, parsing, etc.)
//	    log.Printf("Error fetching markets: %v", err)
//	    return
//	}
package gamma
