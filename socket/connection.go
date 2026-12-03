package socket

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type Connection struct {
	server *Server
	socket *websocket.Conn
	send   chan Message
	cancel context.CancelFunc
	agents *agents
}

func NewConnection(server *Server, socket *websocket.Conn, cancel context.CancelFunc) *Connection {
	return &Connection{
		server: server,
		socket: socket,
		send:   make(chan Message, server.options.SendBuffer),
		cancel: cancel,
		agents: newAgents(),
	}
}

func (conn *Connection) Init(ctx context.Context) {
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		conn.write(ctx)
	}()

	conn.read(ctx)

	conn.cancel()
	conn.agents.wait()

	<-writerDone
}

func (conn *Connection) read(ctx context.Context) {
	options := conn.server.options

	conn.socket.SetReadLimit(options.ReadLimit)
	conn.socket.SetReadDeadline(time.Now().Add(options.PongWait))
	conn.socket.SetPongHandler(func(string) error {
		conn.socket.SetReadDeadline(time.Now().Add(options.PongWait))
		return nil
	})

	for {
		_, payload, err := conn.socket.ReadMessage()
		if err != nil {
			return
		}

		var message Message
		if err := json.Unmarshal(payload, &message); err != nil || message.Event == "" {
			conn.Error(ctx, message.ID, ErrInvalidMessage)
			continue
		}

		switch message.Event {
		case EventCancel:
			conn.agents.cancel(message.ID)
		case EventPrompt:
			runCtx, cancel := context.WithCancel(ctx)
			if !conn.agents.start(message.ID, cancel) {
				cancel()
				conn.Error(ctx, message.ID, ErrDuplicateID)
				continue
			}

			session := NewSession(conn, message)

			go func() {
				defer conn.agents.finish(message.ID)
				defer func() {
					if recovered := recover(); recovered != nil {
						session.Error(ctx, fmt.Errorf("agent panic: %v", recovered))
					}
				}()

				agent := conn.server.agent()

				if err := agent.Run(runCtx, session.Data, session.Stream); err != nil {
					session.Error(ctx, err)
					return
				}

				session.Done(ctx, nil)
			}()
		default:
			conn.Error(ctx, message.ID, fmt.Errorf("%w: %s", ErrUnknownEvent, message.Event))
		}
	}
}

func (conn *Connection) write(ctx context.Context) {
	options := conn.server.options
	ticker := time.NewTicker(options.PingInterval)

	defer func() {
		ticker.Stop()
		conn.cancel()
		conn.socket.Close()
	}()

	for {
		select {
		case <-ctx.Done():
			conn.Close(websocket.CloseGoingAway)
			return
		case message := <-conn.send:
			conn.socket.SetWriteDeadline(time.Now().Add(options.WriteWait))
			if err := conn.socket.WriteJSON(message); err != nil {
				return
			}
		case <-ticker.C:
			deadline := time.Now().Add(options.WriteWait)
			if err := conn.socket.WriteControl(websocket.PingMessage, nil, deadline); err != nil {
				return
			}
		}
	}
}

func (connection *Connection) Send(ctx context.Context, message Message) error {
	select {
	case connection.send <- message:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func (connection *Connection) Error(ctx context.Context, id string, err error) error {
	msg, _ := NewMessage(id, EventError, map[string]string{"message": err.Error()})
	return connection.Send(ctx, msg)
}

func (connection *Connection) Close(code int) {
	frame := websocket.FormatCloseMessage(code, "")
	deadline := time.Now().Add(connection.server.options.WriteWait)
	connection.socket.WriteControl(websocket.CloseMessage, frame, deadline)
}

func (conn *Connection) Reject() {
	conn.Close(websocket.CloseTryAgainLater)
	conn.socket.Close()
	conn.cancel()
}

// agents tracks the prompts in flight on one connection: their cancel funcs
// by request ID, and a WaitGroup so the connection can wait for them.

// MAYBE AGENTS SHOULD BE RENAMED TO PROMPTS
type agents struct {
	mutex   sync.Mutex
	cancels map[string]context.CancelFunc
	group   sync.WaitGroup
}

func newAgents() *agents {
	return &agents{cancels: make(map[string]context.CancelFunc)}
}

// start registers a run. It returns false if the ID is already running.
func (agents *agents) start(id string, cancel context.CancelFunc) bool {
	agents.mutex.Lock()
	defer agents.mutex.Unlock()

	if _, exists := agents.cancels[id]; exists {
		return false
	}

	agents.cancels[id] = cancel
	agents.group.Add(1)
	return true
}

// cancel stops a run but leaves it registered; finish removes it.
func (agents *agents) cancel(id string) {
	agents.mutex.Lock()
	defer agents.mutex.Unlock()

	if cancel, exists := agents.cancels[id]; exists {
		cancel()
	}
}

func (agents *agents) finish(id string) {
	agents.mutex.Lock()
	defer agents.mutex.Unlock()

	if cancel, exists := agents.cancels[id]; exists {
		cancel()
		delete(agents.cancels, id)
		agents.group.Done()
	}
}

func (agents *agents) wait() {
	agents.group.Wait()
}
