package domain

type Kind int

const (
	KindUnknown Kind = iota
	KindExpense
	KindIncome
	KindCashback
)

func (k Kind) IsValid() bool {
	if k <= KindUnknown || k >= KindCashback {
		return false
	}
	return true
}

func (k Kind) String() string {
	switch k {
	case KindUnknown:
		return "Неизвестный тип операции"
	case KindExpense:
		return "трата"
	case KindIncome:
		return "зачисление"
	case KindCashback:
		return "кэшбэк"
	default:
		return "Неизвестно"
	}

}
