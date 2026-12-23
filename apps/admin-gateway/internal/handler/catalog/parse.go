package catalog

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

const catalogMaxBodyBytes = 1 << 20

// decodeCatalogBody uses encoding/json so protojson-style numeric strings and
// enum names in catalog payloads can be decoded into the flexible request types.
func decodeCatalogBody(r *http.Request, v any) error {
	if r.Body == nil {
		return errors.New("request body is required")
	}
	return json.NewDecoder(io.LimitReader(r.Body, catalogMaxBodyBytes)).Decode(v)
}

func parseCatalogPathAndBody(r *http.Request, v any) error {
	if err := decodeCatalogBody(r, v); err != nil {
		return err
	}
	return httpx.ParsePath(r, v)
}
