package valueobject

type UserId struct {
	value string
}

func NewUserId(value string) UserId {
	return UserId{value: value}
}

func (u UserId) String() string {
	return u.value
}
