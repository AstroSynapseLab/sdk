package socket

import "time"

type ServerOptions func(*Options)

type Options struct {
	AllowedOrigins  []string
	PingInterval    time.Duration
	PongWait        time.Duration
	WriteWait       time.Duration
	ReadLimit       int64
	SendBuffer      int
	ReadBufferSize  int
	WriteBufferSize int
}

func defaultOptions() *Options {
	return &Options{
		AllowedOrigins:  []string{"*"},
		PingInterval:    25 * time.Second,
		PongWait:        60 * time.Second,
		WriteWait:       10 * time.Second,
		ReadLimit:       1 << 20,
		SendBuffer:      256,
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
}

func WithAllowedOrigins(origins ...string) ServerOptions {
	return func(options *Options) {
		options.AllowedOrigins = origins
	}
}

func WithHeartbeat(pingInterval, pongWait time.Duration) ServerOptions {
	return func(options *Options) {
		options.PingInterval = pingInterval
		options.PongWait = pongWait
	}
}

func WithReadLimit(limit int64) ServerOptions {
	return func(options *Options) {
		options.ReadLimit = limit
	}
}

func WithSendBuffer(size int) ServerOptions {
	return func(options *Options) {
		options.SendBuffer = size
	}
}
