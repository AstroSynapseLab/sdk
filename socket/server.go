package socket

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"sync"

	"encoding/json"
	"github.com/gorilla/websocket"
)

var (
	// ErrServerClosed is returned when a connection is attempted after Shutdown.
	ErrServerClosed = errors.New("socket server closed")

	// ErrUnknownEvent is sent to the client for an event other than prompt or cancel.
	ErrUnknownEvent = errors.New("unknown event")

	// ErrInvalidMessage is sent to the client when a frame can't be decoded.
	ErrInvalidMessage = errors.New("invalid message")

	// ErrDuplicateID is sent when a request ID is already running on the connection.
	ErrDuplicateID = errors.New("request id already running")
)

type StreamFunc func(ctx context.Context, chunk []byte) error

type Agent interface {
	Run(ctx context.Context, input json.RawMessage, stream StreamFunc) error
}

type SocketAgent func() Agent

type Server struct {
	agent       SocketAgent
	options     Options
	upgrader    websocket.Upgrader
	mutex       sync.Mutex
	connections map[*Connection]struct{}
	closed      bool
	waitGrp     sync.WaitGroup
}

func NewServer(agent SocketAgent, opts ...ServerOptions) *Server {

	options := *defaultOptions()

	for _, option := range opts {
		option(&options)
	}

	server := &Server{
		agent:       agent,
		options:     options,
		connections: make(map[*Connection]struct{}),
	}

	server.upgrader = websocket.Upgrader{
		ReadBufferSize:  options.ReadBufferSize,
		WriteBufferSize: options.WriteBufferSize,
		CheckOrigin: func(request *http.Request) bool {
			origin := request.Header.Get("Origin")
			if origin == "" {
				return true
			}

			if slices.Contains(options.AllowedOrigins, "*") {
				return true
			}

			return slices.Contains(options.AllowedOrigins, origin)
		},
	}

	return server
}

func (server *Server) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	socket, err := server.upgrader.Upgrade(response, request, nil)
	if err != nil {
		return
	}

	ctx, cancel := context.WithCancel(request.Context())
	defer cancel()

	conn := NewConnection(server, socket, cancel)
	if err := server.Track(conn); err != nil {
		conn.Reject()
		return
	}

	defer server.Untrack(conn)

	conn.Init(ctx)
}

func (server *Server) Shutdown(ctx context.Context) error {
	server.mutex.Lock()
	server.closed = true

	for conn := range server.connections {
		conn.cancel()
	}

	server.mutex.Unlock()

	done := make(chan struct{})
	go func() {
		server.waitGrp.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Count returns the number of open connections.
func (server *Server) Count() int {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	return len(server.connections)
}

func (server *Server) Track(conn *Connection) error {
	server.mutex.Lock()
	defer server.mutex.Unlock()

	if server.closed {
		return ErrServerClosed

	}

	server.connections[conn] = struct{}{}
	server.waitGrp.Add(1)

	return nil
}

func (server *Server) Untrack(conn *Connection) {

	server.mutex.Lock()
	defer server.mutex.Unlock()

	delete(server.connections, conn)
	server.waitGrp.Done()
}
