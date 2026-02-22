package circular

// x.go uses Yval from y.go

func Xfunc() int {
	return Yval + 1
}

var Xval = 10