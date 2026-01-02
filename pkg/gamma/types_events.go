package gamma

import "time"

// Event represents a Polymarket event (group of markets).
// API Documentation: https://docs.polymarket.com/developers/gamma-markets-api/get-events
type Event struct {
	// Core identification
	ID     string  `json:"id"`
	Ticker *string `json:"ticker"`
	Slug   *string `json:"slug"`

	// Title and description
	Title       *string `json:"title"`
	Subtitle    *string `json:"subtitle"`
	Description *string `json:"description"`

	// Status flags
	Active     *bool `json:"active"`
	Closed     *bool `json:"closed"`
	Archived   *bool `json:"archived"`
	New        *bool `json:"new"`
	Featured   *bool `json:"featured"`
	Restricted *bool `json:"restricted"`
	Live       *bool `json:"live"`
	Ended      *bool `json:"ended"`

	// Metrics
	Liquidity     *float64 `json:"liquidity"`
	Volume        *float64 `json:"volume"`
	OpenInterest  *float64 `json:"openInterest"`
	Volume24hr    *float64 `json:"volume24hr"`
	Volume1wk     *float64 `json:"volume1wk"`
	Volume1mo     *float64 `json:"volume1mo"`
	Volume1yr     *float64 `json:"volume1yr"`
	LiquidityAmm  *float64 `json:"liquidityAmm"`
	LiquidityClob *float64 `json:"liquidityClob"`
	Competitive   *float64 `json:"competitive"`

	// Dates and timestamps
	StartDate         *time.Time `json:"startDate"`
	CreationDate      *time.Time `json:"creationDate"`
	EndDate           *time.Time `json:"endDate"`
	CreatedAt         *time.Time `json:"createdAt"`
	UpdatedAt         *time.Time `json:"updatedAt"`
	ClosedTime        *time.Time `json:"closedTime"`
	StartTime         *time.Time `json:"startTime"`
	FinishedTimestamp *time.Time `json:"finishedTimestamp"`

	// Classification
	Category    *string `json:"category"`
	Subcategory *string `json:"subcategory"`
	SortBy      *string `json:"sortBy"`

	// Images
	Image                  *string         `json:"image"`
	Icon                   *string         `json:"icon"`
	FeaturedImage          *string         `json:"featuredImage"`
	ImageOptimized         *ImageOptimized `json:"imageOptimized"`
	IconOptimized          *ImageOptimized `json:"iconOptimized"`
	FeaturedImageOptimized *ImageOptimized `json:"featuredImageOptimized"`

	// Resolution
	ResolutionSource      *string `json:"resolutionSource"`
	AutomaticallyResolved *bool   `json:"automaticallyResolved"`

	// Related entities
	SubEvents   []string     `json:"subEvents"`
	Markets     []Market     `json:"markets"`
	Tags        []Tag        `json:"tags"`
	Series      []Series     `json:"series"`
	Categories  []Category   `json:"categories"`
	Collections []Collection `json:"collections"`

	// Template
	IsTemplate        *bool      `json:"isTemplate"`
	TemplateVariables *string    `json:"templateVariables"`
	Templates         []Template `json:"templates"`

	// Publishing
	PublishedAt *string `json:"published_at"`
	CreatedBy   *string `json:"createdBy"`
	UpdatedBy   *string `json:"updatedBy"`

	// Comments and engagement
	CommentsEnabled *bool   `json:"commentsEnabled"`
	DisqusThread    *string `json:"disqusThread"`
	CommentCount    *int    `json:"commentCount"`
	TweetCount      *int    `json:"tweetCount"`

	// Parent/child relationships
	ParentEvent *string `json:"parentEvent"`

	// Order book
	EnableOrderBook *bool `json:"enableOrderBook"`

	// Negative risk
	NegRisk         *bool   `json:"negRisk"`
	NegRiskMarketID *string `json:"negRiskMarketID"`
	NegRiskFeeBips  *int    `json:"negRiskFeeBips"`
	EnableNegRisk   *bool   `json:"enableNegRisk"`

	// Display settings
	ShowAllOutcomes  *bool   `json:"showAllOutcomes"`
	ShowMarketImages *bool   `json:"showMarketImages"`
	GmpChartMode     *string `json:"gmpChartMode"`
	CarouselMap      *string `json:"carouselMap"`
	FeaturedOrder    *int    `json:"featuredOrder"`

	// CYOM (Create Your Own Market)
	Cyom *bool `json:"cyom"`

	// Flags
	AutomaticallyActive *bool `json:"automaticallyActive"`

	// Sports-specific
	EventDate       *string  `json:"eventDate"`
	EventWeek       *int     `json:"eventWeek"`
	SeriesSlug      *string  `json:"seriesSlug"`
	Score           *string  `json:"score"`
	Elapsed         *string  `json:"elapsed"`
	Period          *string  `json:"period"`
	SpreadsMainLine *float64 `json:"spreadsMainLine"`
	TotalsMainLine  *float64 `json:"totalsMainLine"`
	GameStatus      *string  `json:"gameStatus"`

	// Event creators and chats
	EventCreators []EventCreator `json:"eventCreators"`
	Chats         []Chat         `json:"chats"`

	// Estimation
	EstimateValue  *bool   `json:"estimateValue"`
	CantEstimate   *bool   `json:"cantEstimate"`
	EstimatedValue *string `json:"estimatedValue"`

	// Deployment
	PendingDeployment            *bool      `json:"pendingDeployment"`
	Deploying                    *bool      `json:"deploying"`
	DeployingTimestamp           *time.Time `json:"deployingTimestamp"`
	ScheduledDeploymentTimestamp *time.Time `json:"scheduledDeploymentTimestamp"`
}

// Series represents an event series.
type Series struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Slug      string     `json:"slug"`
	CreatedAt *time.Time `json:"createdAt"`
	UpdatedAt *time.Time `json:"updatedAt"`
}

// Collection represents an event collection.
type Collection struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Slug      string     `json:"slug"`
	CreatedAt *time.Time `json:"createdAt"`
	UpdatedAt *time.Time `json:"updatedAt"`
}

// EventCreator represents a creator of an event.
type EventCreator struct {
	ID            string     `json:"id"`
	CreatorName   string     `json:"creatorName"`
	CreatorHandle string     `json:"creatorHandle"`
	CreatorURL    string     `json:"creatorUrl"`
	CreatorImage  string     `json:"creatorImage"`
	CreatedAt     *time.Time `json:"createdAt"`
	UpdatedAt     *time.Time `json:"updatedAt"`
}

// Chat represents a live chat associated with an event.
type Chat struct {
	ID           string     `json:"id"`
	ChannelID    string     `json:"channelId"`
	ChannelName  string     `json:"channelName"`
	ChannelImage string     `json:"channelImage"`
	Live         bool       `json:"live"`
	StartTime    *time.Time `json:"startTime"`
	EndTime      *time.Time `json:"endTime"`
}

// Template represents an event template.
type Template struct {
	ID               string `json:"id"`
	EventTitle       string `json:"eventTitle"`
	EventSlug        string `json:"eventSlug"`
	EventImage       string `json:"eventImage"`
	MarketTitle      string `json:"marketTitle"`
	Description      string `json:"description"`
	ResolutionSource string `json:"resolutionSource"`
	NegRisk          bool   `json:"negRisk"`
	SortBy           string `json:"sortBy"`
	ShowMarketImages bool   `json:"showMarketImages"`
	SeriesSlug       string `json:"seriesSlug"`
	Outcomes         string `json:"outcomes"`
}

// Helper methods for Event

// IsActive returns true if the event is active.
func (e *Event) IsActive() bool {
	return e.Active != nil && *e.Active
}

// IsClosed returns true if the event is closed.
func (e *Event) IsClosed() bool {
	return e.Closed != nil && *e.Closed
}

// IsArchived returns true if the event is archived.
func (e *Event) IsArchived() bool {
	return e.Archived != nil && *e.Archived
}

// IsFeatured returns true if the event is featured.
func (e *Event) IsFeatured() bool {
	return e.Featured != nil && *e.Featured
}

// IsLive returns true if the event is currently live.
func (e *Event) IsLive() bool {
	return e.Live != nil && *e.Live
}

// HasEnded returns true if the event has ended.
func (e *Event) HasEnded() bool {
	return e.Ended != nil && *e.Ended
}

// GetTitle returns the title or empty string if nil.
func (e *Event) GetTitle() string {
	if e.Title != nil {
		return *e.Title
	}
	return ""
}

// GetVolume24h returns the 24-hour volume or 0 if nil.
func (e *Event) GetVolume24h() float64 {
	if e.Volume24hr != nil {
		return *e.Volume24hr
	}
	return 0
}

// GetLiquidity returns the liquidity or 0 if nil.
func (e *Event) GetLiquidity() float64 {
	if e.Liquidity != nil {
		return *e.Liquidity
	}
	return 0
}

// GetVolume returns the total volume or 0 if nil.
func (e *Event) GetVolume() float64 {
	if e.Volume != nil {
		return *e.Volume
	}
	return 0
}

// GetOpenInterest returns the open interest or 0 if nil.
func (e *Event) GetOpenInterest() float64 {
	if e.OpenInterest != nil {
		return *e.OpenInterest
	}
	return 0
}

// MarketCount returns the number of markets in this event.
func (e *Event) MarketCount() int {
	return len(e.Markets)
}

// HasMarkets returns true if the event has any markets.
func (e *Event) HasMarkets() bool {
	return len(e.Markets) > 0
}

// ActiveMarketCount returns the number of active markets.
func (e *Event) ActiveMarketCount() int {
	count := 0
	for _, m := range e.Markets {
		if m.IsActive() {
			count++
		}
	}
	return count
}

// GetCategory returns the category or empty string if nil.
func (e *Event) GetCategory() string {
	if e.Category != nil {
		return *e.Category
	}
	return ""
}

// EventSummary provides a lightweight view of event data for listings.
type EventSummary struct {
	ID                string
	Title             string
	Slug              string
	Active            bool
	Closed            bool
	Featured          bool
	Volume24hr        float64
	Liquidity         float64
	MarketCount       int
	ActiveMarketCount int
	Category          string
	Live              bool
}

// ToSummary converts an Event to an EventSummary.
func (e *Event) ToSummary() EventSummary {
	slug := ""
	if e.Slug != nil {
		slug = *e.Slug
	}

	return EventSummary{
		ID:                e.ID,
		Title:             e.GetTitle(),
		Slug:              slug,
		Active:            e.IsActive(),
		Closed:            e.IsClosed(),
		Featured:          e.IsFeatured(),
		Volume24hr:        e.GetVolume24h(),
		Liquidity:         e.GetLiquidity(),
		MarketCount:       e.MarketCount(),
		ActiveMarketCount: e.ActiveMarketCount(),
		Category:          e.GetCategory(),
		Live:              e.IsLive(),
	}
}

// EventsQueryParams represents query parameters for the /events endpoint.
// API Documentation: https://docs.polymarket.com/developers/gamma-markets-api/get-events
type EventsQueryParams struct {
	Limit           *int       `url:"limit,omitempty"`            // >= 0
	Offset          *int       `url:"offset,omitempty"`           // >= 0
	Order           *string    `url:"order,omitempty"`            // Comma-separated list of fields to order by
	Ascending       *bool      `url:"ascending,omitempty"`        // Sort direction
	ID              []int      `url:"id,omitempty"`               // Filter by event IDs
	Slug            []string   `url:"slug,omitempty"`             // Filter by slugs
	TagID           *int       `url:"tag_id,omitempty"`           // Filter by tag ID
	ExcludeTagID    []int      `url:"exclude_tag_id,omitempty"`   // Exclude events with these tag IDs
	RelatedTags     *bool      `url:"related_tags,omitempty"`     // Include related tags
	Featured        *bool      `url:"featured,omitempty"`         // Filter by featured status
	Cyom            *bool      `url:"cyom,omitempty"`             // Create Your Own Market
	IncludeChat     *bool      `url:"include_chat,omitempty"`     // Include chat data
	IncludeTemplate *bool      `url:"include_template,omitempty"` // Include template data
	Recurrence      *string    `url:"recurrence,omitempty"`       // Recurrence pattern
	Closed          *bool      `url:"closed,omitempty"`           // Filter by closed status
	StartDateMin    *time.Time `url:"start_date_min,omitempty"`   // Min start date
	StartDateMax    *time.Time `url:"start_date_max,omitempty"`   // Max start date
	EndDateMin      *time.Time `url:"end_date_min,omitempty"`     // Min end date
	EndDateMax      *time.Time `url:"end_date_max,omitempty"`     // Max end date
}
