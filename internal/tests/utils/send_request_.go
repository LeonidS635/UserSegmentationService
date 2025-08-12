package utils

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
)

func SendRequest(ctx context.Context, server *http.ServeMux, method, endpoint string, body any) (
	*http.Response, error,
) {
	w := httptest.NewRecorder()

	if body != nil {
		marshalledBody, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}

		req := httptest.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(marshalledBody))
		req.Header.Set("Content-Type", "application/json")
		server.ServeHTTP(w, req)
	} else {
		req := httptest.NewRequestWithContext(ctx, method, endpoint, nil)
		server.ServeHTTP(w, req)
	}

	return w.Result(), nil
}
