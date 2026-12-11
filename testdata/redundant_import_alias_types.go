package fixtures

import (
	rand "math/rand/v2" // MATCH /Import alias "rand" is redundant/
	v2 "math/rand/v2"
)

var (
	_ = rand.Int
	_ = v2.Int
)
