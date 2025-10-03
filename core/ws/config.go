package ws

import "time"

type Config struct {
	ReadLimit  int64
	WriteWait  time.Duration
	PongWait   time.Duration
	PingPeriod time.Duration
}

func DefaultConfig() Config {
	return Config{
		ReadLimit:  1 << 20, // 1MB
		WriteWait:  10 * time.Second,
		PongWait:   60 * time.Second,
		PingPeriod: 25 * time.Second,
	}
}
