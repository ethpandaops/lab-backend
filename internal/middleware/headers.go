package middleware

import (
	"net/http"
	"strings"

	"github.com/ethpandaops/lab-backend/internal/headers"
	"github.com/sirupsen/logrus"
)

const (
	cacheControl = "Cache-Control"
	notStored    = "private, no-store"
)

// noStoreWriter sends a no-store Cache-Control alone. The proxy adds a backend's headers to those already set, so a
// response that must not be stored would otherwise also carry the policy's Cache-Control.
type noStoreWriter struct {
	http.ResponseWriter
}

func (w *noStoreWriter) WriteHeader(code int) {
	for _, value := range w.Header().Values(cacheControl) {
		if strings.Contains(strings.ToLower(value), "no-store") {
			w.Header().Set(cacheControl, value)

			break
		}
	}

	w.ResponseWriter.WriteHeader(code)
}

// Headers returns an HTTP middleware that applies headers based on configured policies.
// The middleware matches the request path against configured patterns and sets
// all headers from the first matching policy. The response to a request with a token is never stored, and neither is
// one that a handler or backend marks as no-store.
func Headers(manager *headers.Manager, log logrus.FieldLogger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Match path to policy and get headers
			matchedHeaders := manager.Match(r.URL.Path)

			if len(matchedHeaders) > 0 {
				// Set all headers from policy
				for key, value := range matchedHeaders {
					w.Header().Set(key, value)
				}

				log.WithFields(logrus.Fields{
					"path":    r.URL.Path,
					"headers": matchedHeaders,
				}).Debug("applied header policy")
			}

			if r.Header.Get("Authorization") != "" {
				w.Header().Set(cacheControl, notStored)
			}

			next.ServeHTTP(&noStoreWriter{w}, r)
		})
	}
}
