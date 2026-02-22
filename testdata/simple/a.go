package simple

// a.go depends on b.go (uses Bfunc)

func Afunc() int {
	return Bfunc() + 1
}