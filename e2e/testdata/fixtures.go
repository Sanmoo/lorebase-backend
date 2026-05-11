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
	PosterUrl    string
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
		PosterUrl:    "https://image.tmdb.org/t/p/w500/1XS1oqL8op9tv2cusWj5G3n2Fb.jpg",
	},
	{
		SeriesID:     "66732",
		Title:        "Stranger Things",
		Description:  "When a young boy vanishes, a small town uncovers a mystery.",
		Genre:        "Drama",
		TmdbID:       "66732",
		TotalSeasons: 5,
		Status:       "Returning Series",
		PosterUrl:    "https://image.tmdb.org/t/p/w500/49WJNfFA0L5V6jB3qMZ5P1M1Zz.jpg",
	},
	{
		SeriesID:     "1396",
		Title:        "Breaking Bad",
		Description:  "A chemistry teacher diagnosed with terminal lung cancer turns to making meth.",
		Genre:        "Drama",
		TmdbID:       "1396",
		TotalSeasons: 5,
		Status:       "Ended",
		PosterUrl:    "https://image.tmdb.org/t/p/w500/ggFHVNu6YYI5Lxw48r0Q6NkMAJ.jpg",
	},
	{
		SeriesID:     "46260",
		Title:        "O Ensaio",
		Description:  "Brazilian comedy sketch series.",
		Genre:        "Comedy",
		TmdbID:       "46260",
		TotalSeasons: 4,
		Status:       "Ended",
		PosterUrl:    "https://image.tmdb.org/t/p/w500/8gP1g7fGysWfQqHZFQjBg8F6ys.jpg",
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
