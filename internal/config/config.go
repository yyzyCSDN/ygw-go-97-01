package config

import "time"

type Config struct {
	Addr           string
	DataDir        string
	StartTimeout   time.Duration
	ConfirmTimeout time.Duration
	RecordLimit    int
	EventCapacity  int
}

func Load(addr string, dir string) Config {
	return Config{
		Addr:           addr,
		DataDir:        dir,
		StartTimeout:   10 * time.Second,
		ConfirmTimeout: 5 * time.Second,
		RecordLimit:    500,
		EventCapacity:  128,
	}
}
