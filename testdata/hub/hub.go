package hub

// hub.go defines shared types/values used by many files.

type Config struct {
	Name string
}

var DefaultConfig = Config{Name: "default"}

func Helper() int { return 1 }