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
		PongWait:   40 * time.Second, //60
		PingPeriod: 20 * time.Second, // 25
	}
}
