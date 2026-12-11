// Package correlation makes the identifiers that a request and its operations are told by, and carries the request's in its context.
//
// Both are random and in the form that W3C Trace Context gives them, so that a program can hand them to a tracer or send them on in a traceparent header: a request's is a trace-id (16 bytes, as
// 32 lowercase hexadecimal digits) and an operation's is as long as a parent-id (8 bytes, as 16), and neither is all zeros, which the specification forbids.
package correlation

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
)

type key struct{}

// New is the identifier of a request: 16 random bytes that are not all zero, as 32 lowercase hexadecimal digits, the form of a W3C trace-id.
func New() string { return random(16) }

// NewOperation is the identifier of an operation: 8 random bytes that are not all zero, as 16 lowercase hexadecimal digits, the form of a W3C parent-id.
func NewOperation() string { return random(8) }

func random(n int) string {
	b := make([]byte, n)
	for {
		if _, err := rand.Read(b); err != nil {
			panic(err) // the system's source of randomness failing is not a thing that a request can recover from
		}
		for _, c := range b {
			if c != 0 {
				return hex.EncodeToString(b)
			}
		}
	}
}

// With is the context that carries id.
func With(ctx context.Context, id string) context.Context { return context.WithValue(ctx, key{}, id) }

// From is the id that the context carries, "" for none.
func From(ctx context.Context) string {
	id, _ := ctx.Value(key{}).(string)
	return id
}

// Handler is h, and a record that is logged with a context that carries an id gets it as the attribute "correlation_id". A record that is logged without a context, or with one that has no id, is h's as it is.
func Handler(h slog.Handler) slog.Handler { return handler{h} }

type handler struct{ slog.Handler }

func (h handler) Handle(ctx context.Context, r slog.Record) error {
	if id := From(ctx); id != "" {
		r.AddAttrs(slog.String("correlation_id", id))
	}
	return h.Handler.Handle(ctx, r)
}
func (h handler) WithAttrs(as []slog.Attr) slog.Handler { return handler{h.Handler.WithAttrs(as)} }
func (h handler) WithGroup(name string) slog.Handler    { return handler{h.Handler.WithGroup(name)} }
