package valueobject

type SeriesId struct {
    value string
}

func NewSeriesId(id string) SeriesId {
    return SeriesId{value: id}
}

func (s SeriesId) String() string {
    return s.value
}
