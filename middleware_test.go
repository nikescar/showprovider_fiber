package showprovider

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func newApp(cfg Config) *fiber.App {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Get("/", New(cfg), func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})
	return app
}

func TestMiddleware_setsHeader(t *testing.T) {
	app := newApp(Config{Resolver: stubResolver{ip: "14.128.128.1"}})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("want 200, got %d", resp.StatusCode)
	}
	if resp.Header.Get("X-Provider") == "" {
		t.Error("X-Provider header missing")
	}
}

func TestMiddleware_customHeader(t *testing.T) {
	app := newApp(Config{Resolver: stubResolver{ip: "14.128.128.1"}, Header: "X-ISP"})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Header.Get("X-ISP") == "" {
		t.Error("X-ISP header missing")
	}
	if resp.Header.Get("X-Provider") != "" {
		t.Error("X-Provider should be absent when custom header set")
	}
}

func TestMiddleware_nextSkip(t *testing.T) {
	app := newApp(Config{
		Resolver: stubResolver{ip: "14.128.128.1"},
		Next:     func(*fiber.Ctx) bool { return true },
	})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("want 200, got %d", resp.StatusCode)
	}
	if resp.Header.Get("X-Provider") != "" {
		t.Error("X-Provider should be absent when Next skips")
	}
}

func TestMiddleware_resolverError_500(t *testing.T) {
	app := newApp(Config{Resolver: stubResolver{err: errors.New("network failure")}})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", resp.StatusCode)
	}
}

func TestMiddleware_concurrent_noRace(t *testing.T) {
	app := newApp(Config{Resolver: stubResolver{ip: "14.128.128.1"}})
	const n = 50
	errs := make([]error, n)
	codes := make([]int, n)
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		i := i
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			resp, err := app.Test(req)
			errs[i] = err
			if err == nil {
				codes[i] = resp.StatusCode
			}
		}()
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Errorf("goroutine %d: %v", i, err)
		} else if codes[i] != http.StatusOK {
			t.Errorf("goroutine %d: want 200, got %d", i, codes[i])
		}
	}
}

func TestMiddleware_unknownIP_stillSetsHeader(t *testing.T) {
	app := newApp(Config{Resolver: stubResolver{ip: "8.8.8.8"}})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("want 200, got %d", resp.StatusCode)
	}
	if got := resp.Header.Get("X-Provider"); got != "Unknown" {
		t.Errorf("want X-Provider: Unknown, got %q", got)
	}
}
