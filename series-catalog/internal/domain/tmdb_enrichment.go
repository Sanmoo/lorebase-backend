package domain

type EpisodeAirInfo struct {
	AirDate       string
	EpisodeNumber int
	SeasonNumber  int
	Name          string
	Overview      string
}

type TmdbEnrichment struct {
	VoteAverage      float64
	VoteCount        int
	Popularity       float64
	OriginCountry    []string
	EpisodeRunTime   []int
	NumberOfEpisodes int
	CreatedBy        []string
	Type             string
	LastEpisodeToAir *EpisodeAirInfo
	NextEpisodeToAir *EpisodeAirInfo
}
