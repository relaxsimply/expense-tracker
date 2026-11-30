package domain

type Category int

const (
	CategoryUnknown Category = iota
	CategoryFood
	CategoryTransport
	CategoryHousing
	CategoryHealth
	CategoryEntertainment
	CategoryOther
)

func (c Category) IsValid() bool {
	if c >= CategoryFood && c <= CategoryOther {
		return true
	}
	return false
}

func (c Category) String() string {
	switch c {
	case CategoryFood:
		return "Еда"
	case CategoryTransport:
		return "Транспорт"
	case CategoryHousing:
		return "Жильё"
	case CategoryHealth:
		return "Здоровье"
	case CategoryEntertainment:
		return "Развлечения"
	case CategoryOther:
		return "Прочее"
	default:
		return "Неизвестно"
	}
}
