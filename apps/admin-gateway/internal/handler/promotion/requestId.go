package promotion

import (
	"net/http"

	"github.com/google/uuid"
)

func requestIdFrom(r *http.Request) string {
	if value := r.Header.Get("X-Request-Id"); value != "" {
		return value
	}
	return uuid.NewString()
}
