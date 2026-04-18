package valueobject

type UserId struct {
    value string
}

func NewUserId(id string) UserId {
    return UserId{value: id}
}

func (u UserId) String() string {
    return u.value
}
