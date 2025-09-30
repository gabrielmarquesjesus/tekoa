package post

type Category int16

const (
	DEFAULT = iota
	GRATITUDE
)

func (c Category) String() string {
	switch c {
	case GRATITUDE:
		return "gratitude"
	default:
		return "default"
	}
}
