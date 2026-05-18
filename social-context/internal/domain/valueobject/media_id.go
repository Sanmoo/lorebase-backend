package valueobject

type MediaId struct {
	value string
}

func NewMediaId(value string) MediaId {
	return MediaId{value: value}
}

func (m MediaId) String() string {
	return m.value
}
