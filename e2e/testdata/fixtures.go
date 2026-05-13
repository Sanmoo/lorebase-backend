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

// QA fixtures must match real TMDB identities for any scenario that reaches
// TMDB-backed search, detail, or locale enrichment.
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
		Title:        "Naruto",
		Description:  "Momentos antes do nascimento de Naruto Uzumaki, um enorme demônio conhecido como o Kyuubi, a Raposa de Nove Caudas, atacou o vilarejo da folha oculta Konoha, causando destruição. Para pôr fim à devastação de Kyuubi, o líder da aldeia, o quarto Hokage, sacrificou sua vida e selou o monstruoso animal dentro do recém-nascido Naruto. Agora, Naruto é um ninja hiperativo e cabeça dura que ainda vivem em Konoha. Evitado pelos demais habitantes por causa da Kyuubi dentro dele, Naruto se esforça para encontrar seu lugar na aldeia, enquanto o seu ardente desejo de se tornar o Hokage de Konoha o leva a conhecer alguns grandes novos amigos, e também alguns inimigos mortais.",
		Genre:        "Other",
		TmdbID:       "46260",
		TotalSeasons: 4,
		Status:       "Ended",
		PosterUrl:    "https://image.tmdb.org/t/p/w500/xppeysfvDKVx775MFuH8Z9BlpMk.jpg",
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
