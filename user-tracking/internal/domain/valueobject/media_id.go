package valueobject

type MediaId struct {
    value string
}

func NewMediaId(id string) MediaId {
    return MediaId{value: id}
}

func (m MediaId) String() string {
    return m.value
}
