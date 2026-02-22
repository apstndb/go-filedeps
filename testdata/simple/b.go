package simple

// b.go depends on c.go (uses Cval)

func Bfunc() int {
	return Cval
}