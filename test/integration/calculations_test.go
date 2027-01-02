//go:build integration

package integration

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

type calculation struct {
	ID           int64
	A, B, Result float64
	Operation    string
	CreatedAt    time.Time `json:"created_at"`
}

func TestCalculationCRUD(t *testing.T) {
	var created calculation
	request(t, "POST", "/calculations", `{"a":0,"b":-2,"operation":"+"}`, 201, &created)
	if created.ID <= 0 || created.CreatedAt.IsZero() || created.A != 0 || created.B != -2 || created.Operation != "+" || created.Result != -2 {
		t.Fatalf("unexpected created calculation: %+v", created)
	}
	path := fmt.Sprintf("/calculations/%d", created.ID)
	var fetched calculation
	request(t, "GET", path, "", 200, &fetched)
	if fetched != created {
		t.Fatalf("GET returned %+v, want %+v", fetched, created)
	}

	var updated calculation
	request(t, "PUT", path, `{"a":7,"b":2,"operation":"/"}`, 200, &updated)
	want := calculation{ID: created.ID, CreatedAt: created.CreatedAt, A: 7, B: 2, Operation: "/", Result: 3.5}
	if updated != want {
		t.Fatalf("PUT returned %+v, want %+v", updated, want)
	}
	request(t, "PUT", path, `{"a":3,"b":0,"operation":"/"}`, 422, nil)
	fetched = calculation{}
	request(t, "GET", path, "", 200, &fetched)
	if fetched != want {
		t.Fatalf("GET after rejected update returned %+v, want %+v", fetched, want)
	}

	request(t, "DELETE", path, "", 204, nil)
	request(t, "GET", path, "", 404, nil)
	request(t, "PUT", path, `{"a":3,"b":2,"operation":"*"}`, 404, nil)
	request(t, "DELETE", path, "", 404, nil)
}

func TestCalculationList(t *testing.T) {
	var first, second calculation
	request(t, "POST", "/calculations", `{"a":3,"b":2,"operation":"*"}`, 201, &first)
	request(t, "POST", "/calculations", `{"a":3,"b":2,"operation":"-"}`, 201, &second)

	for offset, want := range []calculation{second, first} {
		var page struct {
			Items         []calculation
			Limit, Offset int
		}
		path := fmt.Sprintf("/calculations?limit=1&offset=%d", offset)
		request(t, "GET", path, "", 200, &page)
		if page.Limit != 1 || page.Offset != offset || len(page.Items) != 1 || page.Items[0] != want {
			t.Errorf("GET %s returned %+v, want one item %+v", path, page, want)
		}
	}
	request(t, "DELETE", fmt.Sprintf("/calculations/%d", first.ID), "", 204, nil)
	request(t, "DELETE", fmt.Sprintf("/calculations/%d", second.ID), "", 204, nil)
}

func TestCalculationErrors(t *testing.T) {
	for _, tt := range []struct {
		name, method, path, body string
		status                   int
		code                     string
	}{
		{"division by zero", "POST", "/calculations", `{"a":7,"b":0,"operation":"/"}`, 422, "division_by_zero"},
		{"invalid operation", "POST", "/calculations", `{"a":7,"b":0,"operation":"^"}`, 422, "invalid_operation"},
		{"overflow", "POST", "/calculations", `{"a":1e308,"b":10,"operation":"*"}`, 422, "invalid_number"},
		{"large id", "GET", "/calculations/9999999999", "", 404, "not_found"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var res struct{ Error struct{ Code string } }
			request(t, tt.method, tt.path, tt.body, tt.status, &res)
			if res.Error.Code != tt.code {
				t.Fatalf("got %q, want %q", res.Error.Code, tt.code)
			}
		})
	}
}

func request(t *testing.T, method, path, body string, status int, out any) {
	t.Helper()
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	req, err := http.NewRequestWithContext(t.Context(), method, "http://127.0.0.1:"+port+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Error(err)
		}
	}()
	if resp.StatusCode != status {
		data, _ := io.ReadAll(resp.Body)
		t.Fatalf("%s %s: got %d %s, want %d", method, path, resp.StatusCode, data, status)
	}
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			t.Fatal(err)
		}
	}
}
