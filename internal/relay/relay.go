package relay

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/davidnlopes/notifications-relay/internal/event"
	"github.com/davidnlopes/notifications-relay/internal/route"
)

const deliveryTimeout = 8 * time.Second

type Source interface {
	Parse(header http.Header, body []byte) ([]event.Event, error)
}

type Sink interface {
	Send(ctx context.Context, e event.Event) error
}

type Options struct {
	Sources     map[string]Source
	Sinks       map[string]Sink
	Routes      []route.Route
	MaxBodySize int64
	MaxInFlight int
	Logger      *slog.Logger
}

func NewHandler(options Options) http.Handler {
	h := &handler{options: options, inFlight: make(chan struct{}, options.MaxInFlight)}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /hooks/{source}", h.receive)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	return mux
}

type handler struct {
	options  Options
	inFlight chan struct{}
}

func (h *handler) receive(w http.ResponseWriter, r *http.Request) {
	select {
	case h.inFlight <- struct{}{}:
		defer func() { <-h.inFlight }()
	default:
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}

	sourceName := r.PathValue("source")
	source, known := h.options.Sources[sourceName]
	if !known {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	logger := h.options.Logger.With("source", sourceName)

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, h.options.MaxBodySize))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	events, err := source.Parse(r.Header, body)
	if err != nil {
		logger.Warn("rejected delivery", "error", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), deliveryTimeout)
	defer cancel()

	if !h.dispatch(ctx, logger, events) {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) dispatch(ctx context.Context, logger *slog.Logger, events []event.Event) bool {
	var (
		group     sync.WaitGroup
		mutex     sync.Mutex
		succeeded = true
	)
	for _, e := range events {
		sinks := route.Sinks(h.options.Routes, e)
		logger.Info("received event", "type", e.Type, "sinks", sinks)
		for _, name := range sinks {
			sink := h.options.Sinks[name]
			group.Add(1)
			go func() {
				defer group.Done()
				if err := sink.Send(ctx, e); err != nil {
					logger.Error("delivery failed", "type", e.Type, "sink", name, "error", err)
					mutex.Lock()
					succeeded = false
					mutex.Unlock()
				}
			}()
		}
	}
	group.Wait()
	return succeeded
}
