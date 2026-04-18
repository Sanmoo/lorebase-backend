package domain

type SeriesId struct {
	value string
}

func NewSeriesId(id string) SeriesId {
	return SeriesId{value: id}
}

func (s SeriesId) String() string {
	return s.value
}

type Genre string

const (
	GenreDrama    Genre = "Drama"
	GenreComedy   Genre = "Comedy"
	GenreAction   Genre = "Action"
	GenreSciFi    Genre = "Sci-Fi"
	GenreHorror   Genre = "Horror"
	GenreThriller Genre = "Thriller"
	GenreRomance  Genre = "Romance"
	GenreOther    Genre = "Other"
)
