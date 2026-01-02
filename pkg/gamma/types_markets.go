package gamma

import "time"

// Market represents a Polymarket market from the Gamma API.
// API Documentation: https://docs.polymarket.com/developers/gamma-markets-api/get-markets
type Market struct {
	// Core identification
	ID          string  `json:"id"`
	ConditionID string  `json:"conditionId"`
	Slug        *string `json:"slug"`
	QuestionID  *string `json:"questionID"`

	// Question and description
	Question    *string `json:"question"`
	Description *string `json:"description"`

	// Status flags
	Active          *bool `json:"active"`
	Closed          *bool `json:"closed"`
	Archived        *bool `json:"archived"`
	New             *bool `json:"new"`
	Featured        *bool `json:"featured"`
	Restricted      *bool `json:"restricted"`
	EnableOrderBook *bool `json:"enableOrderBook"`
	AcceptingOrders *bool `json:"acceptingOrders"`
	Ready           *bool `json:"ready"`
	Funded          *bool `json:"funded"`

	// Trading configuration
	OrderPriceMinTickSize *float64 `json:"orderPriceMinTickSize"`
	OrderMinSize          *float64 `json:"orderMinSize"`
	MakerBaseFee          *int     `json:"makerBaseFee"`
	TakerBaseFee          *int     `json:"takerBaseFee"`

	// Volume metrics
	Volume         *string  `json:"volume"`
	VolumeNum      *float64 `json:"volumeNum"`
	Volume24hr     *float64 `json:"volume24hr"`
	Volume1wk      *float64 `json:"volume1wk"`
	Volume1mo      *float64 `json:"volume1mo"`
	Volume1yr      *float64 `json:"volume1yr"`
	Volume24hrAmm  *float64 `json:"volume24hrAmm"`
	Volume1wkAmm   *float64 `json:"volume1wkAmm"`
	Volume1moAmm   *float64 `json:"volume1moAmm"`
	Volume1yrAmm   *float64 `json:"volume1yrAmm"`
	Volume24hrClob *float64 `json:"volume24hrClob"`
	Volume1wkClob  *float64 `json:"volume1wkClob"`
	Volume1moClob  *float64 `json:"volume1moClob"`
	Volume1yrClob  *float64 `json:"volume1yrClob"`
	VolumeAmm      *float64 `json:"volumeAmm"`
	VolumeClob     *float64 `json:"volumeClob"`

	// Liquidity metrics
	Liquidity     *string  `json:"liquidity"`
	LiquidityNum  *float64 `json:"liquidityNum"`
	LiquidityAmm  *float64 `json:"liquidityAmm"`
	LiquidityClob *float64 `json:"liquidityClob"`

	// Pricing and spreads
	OutcomePrices       *string  `json:"outcomePrices"`
	BestBid             *float64 `json:"bestBid"`
	BestAsk             *float64 `json:"bestAsk"`
	LastTradePrice      *float64 `json:"lastTradePrice"`
	Spread              *float64 `json:"spread"`
	OneDayPriceChange   *float64 `json:"oneDayPriceChange"`
	OneHourPriceChange  *float64 `json:"oneHourPriceChange"`
	OneWeekPriceChange  *float64 `json:"oneWeekPriceChange"`
	OneMonthPriceChange *float64 `json:"oneMonthPriceChange"`
	OneYearPriceChange  *float64 `json:"oneYearPriceChange"`

	// Outcomes
	Outcomes      *string `json:"outcomes"`
	ShortOutcomes *string `json:"shortOutcomes"`

	// Market classification
	Category   *string `json:"category"`
	MarketType *string `json:"marketType"`
	FormatType *string `json:"formatType"`
	AmmType    *string `json:"ammType"`

	// Dates and timestamps
	StartDate                *time.Time `json:"startDate"`
	EndDate                  *time.Time `json:"endDate"`
	CreatedAt                *time.Time `json:"createdAt"`
	UpdatedAt                *time.Time `json:"updatedAt"`
	StartDateIso             *string    `json:"startDateIso"`
	EndDateIso               *string    `json:"endDateIso"`
	ClosedTime               *string    `json:"closedTime"`
	GameStartTime            *string    `json:"gameStartTime"`
	ReadyTimestamp           *time.Time `json:"readyTimestamp"`
	FundedTimestamp          *time.Time `json:"fundedTimestamp"`
	AcceptingOrdersTimestamp *time.Time `json:"acceptingOrdersTimestamp"`
	EventStartTime           *time.Time `json:"eventStartTime"`

	// Market maker and contract info
	MarketMakerAddress string  `json:"marketMakerAddress"`
	ClobTokenIDs       *string `json:"clobTokenIds"`
	DenominationToken  *string `json:"denominationToken"`
	Fee                *string `json:"fee"`

	// Images
	Image            *string         `json:"image"`
	Icon             *string         `json:"icon"`
	TwitterCardImage *string         `json:"twitterCardImage"`
	ImageOptimized   *ImageOptimized `json:"imageOptimized"`
	IconOptimized    *ImageOptimized `json:"iconOptimized"`

	// Related entities
	Events     []Event    `json:"events"`
	Categories []Category `json:"categories"`
	Tags       []Tag      `json:"tags"`

	// Group/threshold markets
	MarketGroup        *int    `json:"marketGroup"`
	GroupItemTitle     *string `json:"groupItemTitle"`
	GroupItemThreshold *string `json:"groupItemThreshold"`
	GroupItemRange     *string `json:"groupItemRange"`
	LowerBound         *string `json:"lowerBound"`
	UpperBound         *string `json:"upperBound"`
	LowerBoundDate     *string `json:"lowerBoundDate"`
	UpperBoundDate     *string `json:"upperBoundDate"`

	// Sports-specific
	GameID           *string  `json:"gameId"`
	SportsMarketType *string  `json:"sportsMarketType"`
	Line             *float64 `json:"line"`
	TeamAID          *string  `json:"teamAID"`
	TeamBID          *string  `json:"teamBID"`

	// Resolution and UMA
	ResolutionSource      *string `json:"resolutionSource"`
	ResolvedBy            *string `json:"resolvedBy"`
	UmaEndDate            *string `json:"umaEndDate"`
	UmaEndDateIso         *string `json:"umaEndDateIso"`
	UmaResolutionStatus   *string `json:"umaResolutionStatus"`
	UmaResolutionStatuses *string `json:"umaResolutionStatuses"`
	UmaBond               *string `json:"umaBond"`
	UmaReward             *string `json:"umaReward"`
	CustomLiveness        *int    `json:"customLiveness"`
	AutomaticallyResolved *bool   `json:"automaticallyResolved"`

	// Display and UI
	WideFormat     *bool   `json:"wideFormat"`
	XAxisValue     *string `json:"xAxisValue"`
	YAxisValue     *string `json:"yAxisValue"`
	ChartColor     *string `json:"chartColor"`
	SeriesColor    *string `json:"seriesColor"`
	ShowGmpSeries  *bool   `json:"showGmpSeries"`
	ShowGmpOutcome *bool   `json:"showGmpOutcome"`
	CurationOrder  *int    `json:"curationOrder"`
	Score          *int    `json:"score"`

	// Rewards
	RewardsMinSize   *float64 `json:"rewardsMinSize"`
	RewardsMaxSpread *float64 `json:"rewardsMaxSpread"`
	Competitive      *float64 `json:"competitive"`

	// Metadata
	Creator      *string `json:"creator"`
	CreatedBy    *int    `json:"createdBy"`
	UpdatedBy    *int    `json:"updatedBy"`
	SponsorName  *string `json:"sponsorName"`
	SponsorImage *string `json:"sponsorImage"`
	MailchimpTag *string `json:"mailchimpTag"`
	DisqusThread *string `json:"disqusThread"`
	PastSlugs    *string `json:"pastSlugs"`

	// Feature flags
	CommentsEnabled      *bool `json:"commentsEnabled"`
	NotificationsEnabled *bool `json:"notificationsEnabled"`
	HasReviewedDates     *bool `json:"hasReviewedDates"`
	ReadyForCron         *bool `json:"readyForCron"`
	FpmmLive             *bool `json:"fpmmLive"`
	AutomaticallyActive  *bool `json:"automaticallyActive"`
	ClearBookOnStart     *bool `json:"clearBookOnStart"`
	ManualActivation     *bool `json:"manualActivation"`
	NegRiskOther         *bool `json:"negRiskOther"`
	RfqEnabled           *bool `json:"rfqEnabled"`

	// Deployment
	PendingDeployment            *bool      `json:"pendingDeployment"`
	Deploying                    *bool      `json:"deploying"`
	DeployingTimestamp           *time.Time `json:"deployingTimestamp"`
	ScheduledDeploymentTimestamp *time.Time `json:"scheduledDeploymentTimestamp"`

	// Misc
	SecondsDelay *int `json:"secondsDelay"`
}

// ImageOptimized represents optimized image data.
type ImageOptimized struct {
	ID                        string `json:"id"`
	ImageURLSource            string `json:"imageUrlSource"`
	ImageURLOptimized         string `json:"imageUrlOptimized"`
	ImageSizeKbSource         int    `json:"imageSizeKbSource"`
	ImageSizeKbOptimized      int    `json:"imageSizeKbOptimized"`
	ImageOptimizedComplete    bool   `json:"imageOptimizedComplete"`
	ImageOptimizedLastUpdated string `json:"imageOptimizedLastUpdated"`
	RelID                     int    `json:"relID"`
	Field                     string `json:"field"`
	Relname                   string `json:"relname"`
}

// Category represents a market category.
type Category struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Slug      string     `json:"slug"`
	CreatedAt *time.Time `json:"createdAt"`
	UpdatedAt *time.Time `json:"updatedAt"`
}

// Tag represents a market tag.
type Tag struct {
	ID          string     `json:"id"`
	Label       string     `json:"label"`
	Slug        string     `json:"slug"`
	ForceShow   bool       `json:"forceShow"`
	ForceHide   bool       `json:"forceHide"`
	IsCarousel  bool       `json:"isCarousel"`
	PublishedAt *string    `json:"publishedAt"`
	CreatedBy   *int       `json:"createdBy"`
	UpdatedBy   *int       `json:"updatedBy"`
	CreatedAt   *time.Time `json:"createdAt"`
	UpdatedAt   *time.Time `json:"updatedAt"`
}

// Helper methods for Market

// IsActive returns true if the market is active.
func (m *Market) IsActive() bool {
	return m.Active != nil && *m.Active
}

// IsClosed returns true if the market is closed.
func (m *Market) IsClosed() bool {
	return m.Closed != nil && *m.Closed
}

// IsArchived returns true if the market is archived.
func (m *Market) IsArchived() bool {
	return m.Archived != nil && *m.Archived
}

// CanTrade returns true if the market can be traded on the CLOB.
func (m *Market) CanTrade() bool {
	return m.IsActive() &&
		!m.IsClosed() &&
		m.EnableOrderBook != nil && *m.EnableOrderBook &&
		m.AcceptingOrders != nil && *m.AcceptingOrders
}

// GetQuestion returns the question or empty string if nil.
func (m *Market) GetQuestion() string {
	if m.Question != nil {
		return *m.Question
	}
	return ""
}

// GetVolume24h returns the 24-hour volume or 0 if nil.
func (m *Market) GetVolume24h() float64 {
	if m.Volume24hr != nil {
		return *m.Volume24hr
	}
	return 0
}

// GetLiquidity returns the liquidity as float64 or 0 if nil.
func (m *Market) GetLiquidity() float64 {
	if m.LiquidityNum != nil {
		return *m.LiquidityNum
	}
	return 0
}

// GetBestBid returns the best bid price or 0 if nil.
func (m *Market) GetBestBid() float64 {
	if m.BestBid != nil {
		return *m.BestBid
	}
	return 0
}

// GetBestAsk returns the best ask price or 0 if nil.
func (m *Market) GetBestAsk() float64 {
	if m.BestAsk != nil {
		return *m.BestAsk
	}
	return 0
}

// GetMidPrice returns the mid price (average of bid and ask).
func (m *Market) GetMidPrice() float64 {
	bid := m.GetBestBid()
	ask := m.GetBestAsk()
	if bid > 0 && ask > 0 {
		return (bid + ask) / 2
	}
	return 0
}

// GetSpread returns the bid-ask spread or 0 if nil.
func (m *Market) GetSpread() float64 {
	if m.Spread != nil {
		return *m.Spread
	}
	return 0
}

// HasLiquidity returns true if the market has non-zero liquidity.
func (m *Market) HasLiquidity() bool {
	return m.GetLiquidity() > 0
}

// MarketSummary provides a lightweight view of market data for listings.
type MarketSummary struct {
	ID          string
	ConditionID string
	Question    string
	Active      bool
	Closed      bool
	Volume24hr  float64
	Liquidity   float64
	BestBid     float64
	BestAsk     float64
	MidPrice    float64
	Spread      float64
	CanTrade    bool
}

// ToSummary converts a Market to a MarketSummary.
func (m *Market) ToSummary() MarketSummary {
	return MarketSummary{
		ID:          m.ID,
		ConditionID: m.ConditionID,
		Question:    m.GetQuestion(),
		Active:      m.IsActive(),
		Closed:      m.IsClosed(),
		Volume24hr:  m.GetVolume24h(),
		Liquidity:   m.GetLiquidity(),
		BestBid:     m.GetBestBid(),
		BestAsk:     m.GetBestAsk(),
		MidPrice:    m.GetMidPrice(),
		Spread:      m.GetSpread(),
		CanTrade:    m.CanTrade(),
	}
}

// MarketsQueryParams represents query parameters for the /markets endpoint.
// API Documentation: https://docs.polymarket.com/developers/gamma-markets-api/get-markets
type MarketsQueryParams struct {
	Limit               *int       `url:"limit,omitempty"`                 // >= 0
	Offset              *int       `url:"offset,omitempty"`                // >= 0
	Order               *string    `url:"order,omitempty"`                 // Comma-separated list of fields to order by
	Ascending           *bool      `url:"ascending,omitempty"`             // Sort direction
	ID                  []int      `url:"id,omitempty"`                    // Filter by market IDs
	Slug                []string   `url:"slug,omitempty"`                  // Filter by slugs
	ClobTokenIDs        []string   `url:"clob_token_ids,omitempty"`        // Filter by CLOB token IDs
	ConditionIDs        []string   `url:"condition_ids,omitempty"`         // Filter by condition IDs
	MarketMakerAddress  []string   `url:"market_maker_address,omitempty"`  // Filter by market maker address
	LiquidityNumMin     *float64   `url:"liquidity_num_min,omitempty"`     // Min liquidity
	LiquidityNumMax     *float64   `url:"liquidity_num_max,omitempty"`     // Max liquidity
	VolumeNumMin        *float64   `url:"volume_num_min,omitempty"`        // Min volume
	VolumeNumMax        *float64   `url:"volume_num_max,omitempty"`        // Max volume
	StartDateMin        *time.Time `url:"start_date_min,omitempty"`        // Min start date
	StartDateMax        *time.Time `url:"start_date_max,omitempty"`        // Max start date
	EndDateMin          *time.Time `url:"end_date_min,omitempty"`          // Min end date
	EndDateMax          *time.Time `url:"end_date_max,omitempty"`          // Max end date
	TagID               *int       `url:"tag_id,omitempty"`                // Filter by tag ID
	RelatedTags         *bool      `url:"related_tags,omitempty"`          // Include related tags
	Cyom                *bool      `url:"cyom,omitempty"`                  // Create Your Own Market
	UmaResolutionStatus *string    `url:"uma_resolution_status,omitempty"` // UMA resolution status
	GameID              *string    `url:"game_id,omitempty"`               // Filter by game ID (sports)
	SportsMarketTypes   []string   `url:"sports_market_types,omitempty"`   // Filter by sports market types
	RewardsMinSize      *float64   `url:"rewards_min_size,omitempty"`      // Min rewards size
	QuestionIDs         []string   `url:"question_ids,omitempty"`          // Filter by question IDs
	IncludeTag          *bool      `url:"include_tag,omitempty"`           // Include tag data
	Closed              *bool      `url:"closed,omitempty"`                // Filter by closed status
}
