package testdata

import "time"

type SeriesFixture struct {
	SeriesID     string
	Title        string
	Description  string
	Genre        string
	TmdbID       string
	TotalSeasons int
}

var TestSeries = []SeriesFixture{
	{
		SeriesID:     "tmdb-1399",
		Title:        "Game of Thrones",
		Description:  "Seven noble families fight for control of the mythical land of Westeros.",
		Genre:        "Drama",
		TmdbID:       "1399",
		TotalSeasons: 8,
	},
	{
		SeriesID:     "tmdb-66732",
		Title:        "Stranger Things",
		Description:  "When a young boy vanishes, a small town uncovers a mystery.",
		Genre:        "Drama",
		TmdbID:       "66732",
		TotalSeasons: 5,
	},
	{
		SeriesID:     "tmdb-1416",
		Title:        "Breaking Bad",
		Description:  "A chemistry teacher diagnosed with terminal lung cancer turns to making meth.",
		Genre:        "Drama",
		TmdbID:       "1416",
		TotalSeasons: 5,
	},
	{
		SeriesID:     "tmdb-46260",
		Title:        "O Ensaio",
		Description:  "Brazilian comedy sketch series.",
		Genre:        "Comedy",
		TmdbID:       "46260",
		TotalSeasons: 4,
	},
}

func FindSeries(title string) (SeriesFixture, bool) {
	for _, s := range TestSeries {
		if s.Title == title {
			return s, true
		}
	}
	return SeriesFixture{}, false
}

func Now() time.Time {
	return time.Now().UTC().Truncate(time.Second)
}
