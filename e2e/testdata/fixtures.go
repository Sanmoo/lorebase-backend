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

type MovieFixture struct {
	MovieID     string
	Title       string
	Description string
	Genre       string
	TmdbID      string
	Runtime     int
	ReleaseDate string
	Language    string
	PosterUrl   string
	BackdropUrl string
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

// QA fixtures must match real TMDB identities for any scenario that reaches
// TMDB-backed search or detail flows.
var TestMovies = []MovieFixture{
	{
		MovieID:     "27205",
		Title:       "Inception",
		Description: "Cobb, a skilled thief who commits corporate espionage by infiltrating the subconscious of his targets is offered a chance to regain his old life as payment for a task considered to be impossible: inception.",
		Genre:       "Action, Science Fiction, Adventure",
		TmdbID:      "27205",
		Runtime:     148,
		ReleaseDate: "2010-07-15",
		Language:    "en",
		PosterUrl:   "https://image.tmdb.org/t/p/w500/edv5CZvWj09upOsy2Y6IwDhK8bt.jpg",
		BackdropUrl: "https://image.tmdb.org/t/p/w500/8ZTVqvKDQ8emSGUEMjsS4yHAwrp.jpg",
	},
	{
		MovieID:     "603",
		Title:       "The Matrix",
		Description: "Set in the 22nd century, The Matrix tells the story of a computer hacker who joins a group of underground insurgents fighting the vast and powerful computers who now rule the earth.",
		Genre:       "Action, Science Fiction",
		TmdbID:      "603",
		Runtime:     136,
		ReleaseDate: "1999-03-30",
		Language:    "en",
		PosterUrl:   "https://image.tmdb.org/t/p/w500/f89U3ADr1oiB1s9GkdPOEpXUk5H.jpg",
		BackdropUrl: "https://image.tmdb.org/t/p/w500/fNG7i7RqMKeSZV8VwSJ6Tk4sJMt.jpg",
	},
}

func FindMovie(title string) (MovieFixture, bool) {
	for _, m := range TestMovies {
		if m.Title == title {
			return m, true
		}
	}
	return MovieFixture{}, false
}

func Now() time.Time {
	return time.Now().UTC().Truncate(time.Second)
}

type GameFixture struct {
	GameID      string
	Title       string
	Summary     string
	Genre       string
	CoverURL    string
	ReleaseDate string
	Platforms   []string
	Developer   string
	Publisher   string
	Franchise   string
	GameModes   []string
	IgdbID      string
}

var TestGames = []GameFixture{
	{
		GameID:      "1234",
		Title:       "The Legend of Zelda: Breath of the Wild",
		Summary:     "Uma aventura em mundo aberto pela vasta regiao de Hyrule, com dungeons, shrines e combate em tempo real.",
		Genre:       "Action",
		CoverURL:    "https://images.igdb.com/igdb/image/upload/t_cover_big/co234.jpg",
		ReleaseDate: "2017-03-03",
		Platforms:   []string{"Switch", "Wii U"},
		Developer:   "Nintendo EPD",
		Publisher:   "Nintendo",
		Franchise:   "The Legend of Zelda",
		GameModes:   []string{"Single player"},
		IgdbID:      "1234",
	},
	{
		GameID:      "5678",
		Title:       "Hades",
		Summary:     "Um roguelike de acao com combate rapido e uma narrativa mitologica grega envolvente.",
		Genre:       "Action",
		CoverURL:    "https://images.igdb.com/igdb/image/upload/t_cover_big/co5678.jpg",
		ReleaseDate: "2020-09-17",
		Platforms:   []string{"PC", "Switch", "PS5"},
		Developer:   "Supergiant Games",
		Publisher:   "Supergiant Games",
		Franchise:   "Hades",
		GameModes:   []string{"Single player"},
		IgdbID:      "5678",
	},
	{
		GameID:      "9012",
		Title:       "Stardew Valley",
		Summary:     "Um RPG de simulacao de vida no campo, com fazenda, pesca, mineracao e relacionamentos.",
		Genre:       "Simulation",
		CoverURL:    "https://images.igdb.com/igdb/image/upload/t_cover_big/co9012.jpg",
		ReleaseDate: "2016-02-27",
		Platforms:   []string{"PC", "Switch", "PS4", "Xbox One"},
		Developer:   "ConcernedApe",
		Publisher:   "ConcernedApe",
		Franchise:   "Stardew Valley",
		GameModes:   []string{"Single player", "Multiplayer"},
		IgdbID:      "9012",
	},
}

func FindGame(title string) (GameFixture, bool) {
	for _, g := range TestGames {
		if g.Title == title {
			return g, true
		}
	}
	return GameFixture{}, false
}
