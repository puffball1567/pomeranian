package cycle

type Left struct {
	Right *Right
}

type Right struct {
	Left *Left
}
