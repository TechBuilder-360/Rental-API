package types

type Provider string

func (p Provider) String() string {
	return string(p)
}

type ToMinor struct {
	Amount    float64
	Precision uint
}

type ToMajor struct {
	Amount    int64
	Precision uint
}
