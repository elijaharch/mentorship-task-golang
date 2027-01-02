package handler_test

import (
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/elijaharch/mentorship-task-golang/internal/feature/calculation/handler"
	"github.com/elijaharch/mentorship-task-golang/internal/server"
)

func TestInvalidRequests(t *testing.T) {
	t.Parallel()
	log := slog.New(slog.DiscardHandler)
	router := server.NewRouter(server.Handlers{Calculation: handler.New(nil, log)}, log)

	for _, tt := range []struct {
		name, method, path, body, code string
	}{
		{"missing operand", "POST", "/calculations", `{"a":1,"operation":"+"}`, "invalid_body"},
		{"null operand", "PUT", "/calculations/1", `{"a":null,"b":1,"operation":"-"}`, "invalid_body"},
		{"unknown field", "POST", "/calculations", `{"a":1,"b":2,"operation":"+","result":9}`, "invalid_body"},
		{"multiple objects", "POST", "/calculations", `{"a":1,"b":2,"operation":"+"} {}`, "invalid_body"},
		{"limit too large", "GET", "/calculations?limit=101", "", "invalid_limit"},
		{"negative offset", "GET", "/calculations?offset=-1", "", "invalid_offset"},
		{"zero id", "GET", "/calculations/0", "", "invalid_id"},
		{"negative id", "PUT", "/calculations/-1", "", "invalid_id"},
		{"non-numeric id", "DELETE", "/calculations/abc", "", "invalid_id"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			var body struct{ Error struct{ Code string } }
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if rec.Code != 400 || body.Error.Code != tt.code {
				t.Errorf("got %d %s, want 400 %s", rec.Code, rec.Body, tt.code)
			}
		})
	}
}
