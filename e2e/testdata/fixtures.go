package testdata

import "time"

type SeriesFixture struct {
	SeriesID     string
	Title        string
	Description  string
	Genre        string
	TmdbID       string
	TotalSeasons int
	Status       string
}

var TestSeries = []SeriesFixture{
	{
		SeriesID:     "1399",
		Title:        "Game of Thrones",
		Description:  "Seven noble families fight for control of the mythical land of Westeros.",
		Genre:        "Drama",
		TmdbID:       "1399",
		TotalSeasons: 8,
		Status:       "Ended",
	},
	{
		SeriesID:     "66732",
		Title:        "Stranger Things",
		Description:  "When a young boy vanishes, a small town uncovers a mystery.",
		Genre:        "Drama",
		TmdbID:       "66732",
		TotalSeasons: 5,
		Status:       "Returning Series",
	},
	{
		SeriesID:     "1416",
		Title:        "Breaking Bad",
		Description:  "A chemistry teacher diagnosed with terminal lung cancer turns to making meth.",
		Genre:        "Drama",
		TmdbID:       "1416",
		TotalSeasons: 5,
		Status:       "Ended",
	},
	{
		SeriesID:     "46260",
		Title:        "O Ensaio",
		Description:  "Brazilian comedy sketch series.",
		Genre:        "Comedy",
		TmdbID:       "46260",
		TotalSeasons: 4,
		Status:       "Ended",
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
