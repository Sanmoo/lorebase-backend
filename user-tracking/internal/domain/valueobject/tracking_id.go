package valueobject

type TrackingId struct {
    value string
}

func NewTrackingId(id string) TrackingId {
    return TrackingId{value: id}
}

func (t TrackingId) String() string {
    return t.value
}
