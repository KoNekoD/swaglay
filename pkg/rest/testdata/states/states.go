package states

type Phase string

const (
	Pending Phase = "pending"
	Ready   Phase = "ready"
)

type Number int

const (
	Low  Number = 1
	High Number = 2
)
