package whois

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"godns-backend/config"
)

func TestParseDotPHHtml(t *testing.T) {
	sampleHTML := `
<!DOCTYPE html>
<html>
<head><title>WHOIS Results</title></head>
<body>
  <div>Registrar: NameCheap, Inc.<br></div>
  <div>Status: Client Transfer Prohibited, OK<br></div>
  <div>Name Server: ns1.example.ph<br></div>
  <div>Name Server: ns2.example.ph<br></div>
  <script>
    var createDate = moment('2020-05-10T08:00:00Z').format('YYYY-MM-DD');
    var expiryDate = moment('2027-05-10T08:00:00Z').format('YYYY-MM-DD');
    var updateDate = moment('2026-05-10T08:00:00Z').format('YYYY-MM-DD');
  </script>
</body>
</html>
`
	res := &WhoisResult{}
	success := parseDotPHHtml(sampleHTML, res)

	if !success {
		t.Fatalf("expected parseDotPHHtml to succeed")
	}
	if res.ExpirationDate == nil {
		t.Fatalf("expected ExpirationDate to not be nil")
	}
	expectedExpiry := "2027-05-10"
	if res.ExpirationDate.Format("2006-01-02") != expectedExpiry {
		t.Errorf("expected expiry %s, got %s", expectedExpiry, res.ExpirationDate.Format("2006-01-02"))
	}
	if res.Registrar != "NameCheap, Inc." {
		t.Errorf("expected registrar 'NameCheap, Inc.', got '%s'", res.Registrar)
	}
	if len(res.NameServers) != 2 {
		t.Errorf("expected 2 nameservers, got %d", len(res.NameServers))
	}
}

func TestBrowserQueueWithMockFlareSolverr(t *testing.T) {
	// Setup mock FlareSolverr server
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req flareSolverrRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if req.MaxTimeout != 30000 {
			t.Errorf("expected MaxTimeout to be 30000ms, got %d", req.MaxTimeout)
		}

		resp := flareSolverrResponse{
			Status:  "ok",
			Message: "Challenge solved",
			Solution: struct {
				URL        string            `json:"url"`
				Status     int               `json:"status"`
				Headers    map[string]string `json:"headers"`
				Response   string            `json:"response"`
				Cookies    []interface{}     `json:"cookies"`
				UserAgent  string            `json:"userAgent"`
			}{
				URL:      req.URL,
				Status:   200,
				Response: "<html><body><script>var expiryDate = moment('2028-01-01T00:00:00Z');</script></body></html>",
			},
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer mockServer.Close()

	config.GlobalConfig = &config.Config{
		FlareSolverrURL: mockServer.URL,
	}

	// 1. Test background queue (isInteractive = false, worker = 2)
	html, err := FetchWithHeadlessBrowser("https://whois.dot.ph/whois?search=test-bg.ph", false)
	if err != nil {
		t.Fatalf("unexpected error in background queue: %v", err)
	}
	if html == "" {
		t.Fatalf("expected non-empty HTML from background queue")
	}

	// 2. Test temporary interactive queue (isInteractive = true, customer front-end query)
	htmlInteractive, err := FetchWithHeadlessBrowser("https://whois.dot.ph/whois?search=test-interactive.ph", true)
	if err != nil {
		t.Fatalf("unexpected error in temporary interactive queue: %v", err)
	}
	if htmlInteractive == "" {
		t.Fatalf("expected non-empty HTML from temporary interactive queue")
	}

	res := &WhoisResult{}
	if !parseDotPHHtml(htmlInteractive, res) {
		t.Fatalf("expected parseDotPHHtml to parse mock output")
	}
	if res.ExpirationDate == nil || res.ExpirationDate.Format("2006-01-02") != "2028-01-01" {
		t.Errorf("expiration date mismatch, got %v", res.ExpirationDate)
	}
}

func TestBrowserQueueTimeout(t *testing.T) {
	// Reset rate limit timer so test isn't delayed by previous tests
	browserRateMutex.Lock()
	lastBrowserRequestTime = time.Time{}
	browserRateMutex.Unlock()

	// Setup mock server that sleeps longer than task timeout
	slowServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer slowServer.Close()

	// Create a short-timeout queue for testing timeout behavior
	testQueue := NewBrowserQueue("TestTimeoutQueue", 10, 1)
	testQueue.httpClient.Timeout = 100 * time.Millisecond
	testQueue.Start()
	defer testQueue.Stop()

	// Override URL to point to slow server
	config.GlobalConfig = &config.Config{
		FlareSolverrURL: slowServer.URL,
	}

	// Submit task directly with a 50ms context
	task := &BrowserTask{
		URL:        "https://example.ph",
		Ctx:        timeContext(50 * time.Millisecond),
		ResultChan: make(chan BrowserTaskResult, 1),
	}

	testQueue.tasks <- task
	select {
	case res := <-task.ResultChan:
		if res.Error == nil {
			t.Errorf("expected timeout error, got nil")
		}
	case <-time.After(500 * time.Millisecond):
		t.Errorf("timed out waiting for task result")
	}
}

func timeContext(d time.Duration) testingContext {
	ctx, _ := testingContextWithTimeout(d)
	return ctx
}

type testingContext interface {
	Deadline() (deadline time.Time, ok bool)
	Done() <-chan struct{}
	Err() error
	Value(key any) any
}

func testingContextWithTimeout(d time.Duration) (testingContext, func()) {
	ctx := time.Now().Add(d)
	ch := make(chan struct{})
	go func() {
		time.Sleep(d)
		close(ch)
	}()
	return &testCtx{deadline: ctx, done: ch}, func() {}
}

type testCtx struct {
	deadline time.Time
	done     chan struct{}
}

func (c *testCtx) Deadline() (time.Time, bool) { return c.deadline, true }
func (c *testCtx) Done() <-chan struct{}       { return c.done }
func (c *testCtx) Err() error {
	select {
	case <-c.done:
		return contextDeadlineExceeded{}
	default:
		return nil
	}
}
func (c *testCtx) Value(key any) any { return nil }

type contextDeadlineExceeded struct{}

func (contextDeadlineExceeded) Error() string   { return "context deadline exceeded" }
func (contextDeadlineExceeded) Timeout() bool   { return true }
func (contextDeadlineExceeded) Temporary() bool { return true }
