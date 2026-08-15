package clients

type Movie struct {
	MovieId       string   `json:"movieId"`
	TmdbID        int      `json:"tmdbId"`
	Title         string   `json:"title"`
	Overview      string   `json:"overview,omitempty"`
	PosterPath    string   `json:"posterPath,omitempty"`
	BackdropPath  string   `json:"backdropPath,omitempty"`
	Genre         string   `json:"genre,omitempty"`
	Runtime       int      `json:"runtime"`
	ReleaseDate   string   `json:"releaseDate,omitempty"`
	Language      string   `json:"language,omitempty"`
	VoteAverage   float64  `json:"voteAverage,omitempty"`
	VoteCount     int      `json:"voteCount,omitempty"`
	Popularity    float64  `json:"popularity,omitempty"`
	OriginCountry []string `json:"originCountry,omitempty"`
	Status        string   `json:"status,omitempty"`
}

// Game represents a single game record returned by the game catalog.
type Game struct {
	GameId      string   `json:"gameId"`
	Title       string   `json:"title"`
	Summary     string   `json:"summary,omitempty"`
	Genre       string   `json:"genre,omitempty"`
	CoverUrl    string   `json:"coverUrl,omitempty"`
	BackdropUrl string   `json:"backdropUrl,omitempty"`
	ReleaseDate string   `json:"releaseDate,omitempty"`
	Platforms   []string `json:"platforms,omitempty"`
	Developer   string   `json:"developer,omitempty"`
	Publisher   string   `json:"publisher,omitempty"`
	Franchise   string   `json:"franchise,omitempty"`
	GameModes   []string `json:"gameModes,omitempty"`
}

// GameSearchResponse is the response from the game catalog search endpoint.
type GameSearchResponse struct {
	Items []Game `json:"items"`
	Query string `json:"query"`
	Count int    `json:"count"`
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
}

// Book represents a single book record returned by the book catalog.
type Book struct {
	BookId        string   `json:"bookId"`
	Title         string   `json:"title"`
	Authors       []string `json:"authors,omitempty"`
	Isbn          string   `json:"isbn,omitempty"`
	PageCount     int      `json:"pageCount,omitempty"`
	CoverUrl      string   `json:"coverUrl,omitempty"`
	Publisher     string   `json:"publisher,omitempty"`
	PublishedDate string   `json:"publishedDate,omitempty"`
	Description   string   `json:"description,omitempty"`
	Genre         string   `json:"genre,omitempty"`
}

// BookSearchResponse is the response from the book catalog search endpoint.
type BookSearchResponse struct {
	Items []Book `json:"items"`
	Query string `json:"query"`
	Count int    `json:"count"`
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
}

type TrackedMedia struct {
	TrackingId       string         `json:"trackingId"`
	UserId           string         `json:"userId"`
	MediaId          string         `json:"mediaId"`
	MediaType        string         `json:"mediaType"`
	Status           string         `json:"status"`
	Rating           *int           `json:"rating,omitempty"`
	Review           string         `json:"review,omitempty"`
	SelectedPlatform string         `json:"selectedPlatform,omitempty"`
	HoursPlayed      *float64       `json:"hoursPlayed,omitempty"`
	SeasonRatings    []SeasonRating `json:"seasonRatings,omitempty"`
	MediaInfo        *MediaInfo     `json:"media,omitempty"`
	AddedAt          string         `json:"addedAt"`
	LastUpdated      string         `json:"lastUpdated"`
}

type StartTrackingRequest struct {
	MediaId          string   `json:"mediaId"`
	MediaType        string   `json:"mediaType"`
	Status           string   `json:"status"`
	SelectedPlatform *string  `json:"selectedPlatform,omitempty"`
	HoursPlayed      *float64 `json:"hoursPlayed,omitempty"`
	Rating           *int     `json:"rating,omitempty"`
	Review           *string  `json:"review,omitempty"`
	SeriesRating     *int     `json:"seriesRating,omitempty"`
	SeriesReview     *string  `json:"seriesReview,omitempty"`
}

// UpdateProgressRequest is sent to the user-tracking service.
// Rating (with `rating` JSON tag) is used for games; SeriesRating (with
// `seriesRating` tag) is preserved for existing series clients. Review
// and SeriesReview are similarly aliased.
type UpdateProgressRequest struct {
	MediaType        *string        `json:"mediaType,omitempty"`
	Status           *string        `json:"status,omitempty"`
	Rating           *int           `json:"rating,omitempty"`
	SeriesRating     *int           `json:"seriesRating,omitempty"`
	Review           *string        `json:"review,omitempty"`
	SeriesReview     *string        `json:"seriesReview,omitempty"`
	SelectedPlatform *string        `json:"selectedPlatform,omitempty"`
	HoursPlayed      *float64       `json:"hoursPlayed,omitempty"`
	SeasonRatings    []SeasonRating `json:"seasonRatings,omitempty"`
}
