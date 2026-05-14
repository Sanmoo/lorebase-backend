package dto

type DashboardResponse struct {
	Watching    ListSection    `json:"watching"`
	WantToWatch ListSection    `json:"wantToWatch"`
	Completed   ListSection    `json:"completed"`
	Dropped     ListSection    `json:"dropped"`
	Stats       DashboardStats `json:"stats"`
}

type ListSection struct {
	Items   []MediaSummary `json:"items"`
	Total   int            `json:"total"`
	HasMore bool           `json:"hasMore"`
}

type MediaSummary struct {
	MediaId        string `json:"mediaId"`
	MediaType      string `json:"mediaType"`
	Title          string `json:"title"`
	Overview       string `json:"overview,omitempty"`
	PosterPath     string `json:"posterPath,omitempty"`
	Status         string `json:"status"`
	TrackingRating *int   `json:"trackingRating,omitempty"`
	SeasonCount    int    `json:"seasonCount,omitempty"`
	Runtime        int    `json:"runtime,omitempty"`
	AddedAt        string `json:"addedAt"`
}

type DashboardStats struct {
	WatchingCount    int `json:"watchingCount"`
	WantToWatchCount int `json:"wantToWatchCount"`
	CompletedCount   int `json:"completedCount"`
	DroppedCount     int `json:"droppedCount"`
	TotalTracked     int `json:"totalTracked"`
}
