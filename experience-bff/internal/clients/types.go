package clients

type Movie struct {
	MovieId      string   `json:"movieId"`
	TmdbID       string   `json:"tmdbId"`
	Title        string   `json:"title"`
	Overview     string   `json:"overview,omitempty"`
	PosterPath   string   `json:"posterPath,omitempty"`
	BackdropPath string   `json:"backdropPath,omitempty"`
	Genre        string   `json:"genre,omitempty"`
	Runtime      int      `json:"runtime"`
	ReleaseDate  string   `json:"releaseDate,omitempty"`
	Language     string   `json:"language,omitempty"`
}

type TrackedMedia struct {
	TrackingId    string         `json:"trackingId"`
	UserId        string         `json:"userId"`
	MediaId       string         `json:"mediaId"`
	MediaType     string         `json:"mediaType"`
	Status        string         `json:"status"`
	Rating        *int           `json:"rating,omitempty"`
	Review        string         `json:"review,omitempty"`
	SeasonRatings []SeasonRating `json:"seasonRatings,omitempty"`
	SeriesInfo    *SeriesInfo    `json:"series,omitempty"`
	AddedAt       string         `json:"addedAt"`
	LastUpdated   string         `json:"lastUpdated"`
}

type StartTrackingRequest struct {
	MediaId   string `json:"mediaId"`
	MediaType string `json:"mediaType"`
	Status    string `json:"status"`
}

type UpdateProgressRequest struct {
	Status        *string         `json:"status,omitempty"`
	Rating        *int            `json:"rating,omitempty"`
	Review        *string         `json:"review,omitempty"`
	SeasonRatings []SeasonRating  `json:"seasonRatings,omitempty"`
}
