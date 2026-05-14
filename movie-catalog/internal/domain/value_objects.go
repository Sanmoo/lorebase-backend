package domain

type MovieId struct {
	value string
}

func NewMovieId(id string) MovieId {
	return MovieId{value: id}
}

func (m MovieId) String() string {
	return m.value
}

type Genre string

const (
	GenreAction    Genre = "Action"
	GenreAdventure Genre = "Adventure"
	GenreComedy    Genre = "Comedy"
	GenreDrama     Genre = "Drama"
	GenreHorror    Genre = "Horror"
	GenreSciFi     Genre = "Sci-Fi"
	GenreThriller  Genre = "Thriller"
	GenreOther     Genre = "Other"
)
