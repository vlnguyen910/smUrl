package middlewares

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

type contextKey string 

const RequestIDKey contextKey = "requestID"

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := fmt.Sprintf("%d-%d", time.Now().UnixNano(), rand.Intn(999))
		ctx := context.WithValue(r.Context(), RequestIDKey, id)

		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetRequestID(ctx context.Context) string {
	id, ok := ctx.Value(RequestIDKey).(string)
	if !ok {
		return "unknow"
	}
	return id
}
