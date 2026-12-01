package socket

import (
	"context"
	"encoding/json"
)

const (
	// Inbound events.
	EventPrompt = "prompt"
	EventCancel = "cancel"

	// Outbound events.
	EventChunk = "chunk"
	EventDone  = "done"
	EventError = "error"
)

type Message struct {
	ID    string          `json:"id"`
	Event string          `json:"event"`
	Data  json.RawMessage `json:"data"`
}

func NewMessage(id string, event string, data any) (Message, error) {
	payload, err := json.Marshal(data)
	if err != nil {
		return Message{}, err
	}

	return Message{ID: id, Event: event, Data: payload}, nil
}

// Session is one prompt on a connection: the inbound message plus helpers
// for replying to it. It holds no context; every reply takes one.
type Session struct {
	Message
	Connection *Connection
}

func NewSession(connection *Connection, message Message) *Session {
	return &Session{
		Message:    message,
		Connection: connection,
	}
}

func (session *Session) JsonDecode(value any) error {
	return json.Unmarshal(session.Data, value)
}

// JsonResponse sends any event with a JSON payload, tagged with this session's ID.
func (session *Session) JsonResponse(ctx context.Context, event string, data any) error {
	message, err := NewMessage(session.ID, event, data)
	if err != nil {
		return err
	}

	return session.Connection.Send(ctx, message)
}

// Stream is a StreamFunc: the server hands it to the agent for every prompt.
func (session *Session) Stream(ctx context.Context, chunk []byte) error {
	return session.JsonResponse(ctx, EventChunk, string(chunk))
}

func (session *Session) Done(ctx context.Context, data any) error {
	return session.JsonResponse(ctx, EventDone, data)
}

func (session *Session) Error(ctx context.Context, err error) error {
	return session.Connection.Error(ctx, session.ID, err)
}
