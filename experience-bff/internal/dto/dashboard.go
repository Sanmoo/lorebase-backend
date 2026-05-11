package dto

// DashboardResponse represents the aggregated dashboard data for a user
type DashboardResponse struct {
	Watching    ListSection    `json:"watching"`
	WantToWatch ListSection    `json:"wantToWatch"`
	Completed   ListSection    `json:"completed"`
	Dropped     ListSection    `json:"dropped"`
	Stats       DashboardStats `json:"stats"`
}

// ListSection represents a section of series in a specific status
type ListSection struct {
	Items   []SeriesSummary `json:"items"`
	Total   int             `json:"total"`
	HasMore bool            `json:"hasMore"`
}

// SeriesSummary represents a condensed view of a series for dashboard display
type SeriesSummary struct {
	SeriesID       string         `json:"seriesId"`
	Title          string         `json:"title"`
	Overview       string         `json:"overview,omitempty"`
	PosterPath     string         `json:"posterPath,omitempty"`
	Status         string         `json:"status"`
	TrackingRating *int           `json:"trackingRating,omitempty"`
	SeasonCount    int            `json:"seasonCount"`
	AddedAt        string         `json:"addedAt"`
}

// DashboardStats represents summary statistics for a user's tracking
type DashboardStats struct {
	WatchingCount    int `json:"watchingCount"`
	WantToWatchCount int `json:"wantToWatchCount"`
	CompletedCount   int `json:"completedCount"`
	DroppedCount     int `json:"droppedCount"`
	TotalTracked     int `json:"totalTracked"`
}
