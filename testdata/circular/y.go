package circular

// y.go uses Xval from x.go — mutual dependency

func Yfunc() int {
	return Xval + 1
}

var Yval = 20