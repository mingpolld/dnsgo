package whois

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"godns-backend/config"
)

// BrowserTask represents a task submitted to a headless browser queue
type BrowserTask struct {
	URL        string
	Ctx        context.Context
	ResultChan chan BrowserTaskResult
}

// BrowserTaskResult represents the outcome of a browser scraping task
type BrowserTaskResult struct {
	HTML       string
	StatusCode int
	Error      error
}

// FlareSolverr API request payload
type flareSolverrRequest struct {
	Cmd        string `json:"cmd"`
	URL        string `json:"url"`
	MaxTimeout int    `json:"maxTimeout"`
}

// FlareSolverr API response payload
type flareSolverrResponse struct {
	Status         string `json:"status"`
	Message        string `json:"message"`
	StartTimestamp int64  `json:"startTimestamp"`
	EndTimestamp   int64  `json:"endTimestamp"`
	Version        string `json:"version"`
	Solution       struct {
		URL        string            `json:"url"`
		Status     int               `json:"status"`
		Headers    map[string]string `json:"headers"`
		Response   string            `json:"response"`
		Cookies    []interface{}     `json:"cookies"`
		UserAgent  string            `json:"userAgent"`
	} `json:"solution"`
}

// BrowserQueue manages a queue and worker pool for headless browser scraping
type BrowserQueue struct {
	name       string
	tasks      chan *BrowserTask
	httpClient *http.Client
	workerNum  int
	stopChan   chan struct{}
	once       sync.Once
}

const (
	TaskTimeout = 30 * time.Second

	// Standard Queue (Background / Cron): 队列为 2
	StandardWorkers  = 2
	StandardQueueCap = 100

	// Temporary Queue (Frontend / Interactive): 临时队列响应前台即时客户查询
	InteractiveWorkers  = 2
	InteractiveQueueCap = 50
)

var (
	lastBrowserRequestTime time.Time
	browserRateMutex       sync.Mutex
)

// enforceBrowserRateLimit enforces a strict 5-second interval between outgoing browser requests
func enforceBrowserRateLimit() {
	browserRateMutex.Lock()
	defer browserRateMutex.Unlock()

	if !lastBrowserRequestTime.IsZero() {
		elapsed := time.Since(lastBrowserRequestTime)
		if elapsed < 5*time.Second {
			time.Sleep(5*time.Second - elapsed)
		}
	}
	lastBrowserRequestTime = time.Now()
}

// QueueManager manages both standard and temporary interactive queues
type QueueManager struct {
	standardQueue    *BrowserQueue // 标准队列 (队列为2，用于后台巡检和批量任务)
	interactiveQueue *BrowserQueue // 临时队列 (专用于前台客户即时查询请求)
}

var (
	globalManager *QueueManager
	managerOnce   sync.Once
)

// GetQueueManager returns the singleton manager for standard and temporary queues
func GetQueueManager() *QueueManager {
	managerOnce.Do(func() {
		globalManager = &QueueManager{
			standardQueue:    NewBrowserQueue("Standard-Queue (Worker=2)", StandardQueueCap, StandardWorkers),
			interactiveQueue: NewBrowserQueue("Temporary-Interactive-Queue", InteractiveQueueCap, InteractiveWorkers),
		}
		globalManager.standardQueue.Start()
		globalManager.interactiveQueue.Start()
	})
	return globalManager
}

// NewBrowserQueue creates a new task queue with the specified name, capacity and workers
func NewBrowserQueue(name string, capacity, workers int) *BrowserQueue {
	if capacity <= 0 {
		capacity = StandardQueueCap
	}
	if workers <= 0 {
		workers = StandardWorkers
	}

	return &BrowserQueue{
		name:  name,
		tasks: make(chan *BrowserTask, capacity),
		httpClient: &http.Client{
			Timeout: 35 * time.Second, // slightly higher than task 30s timeout
		},
		workerNum: workers,
		stopChan:  make(chan struct{}),
	}
}

// Start launches worker goroutines to process browser tasks
func (bq *BrowserQueue) Start() {
	bq.once.Do(func() {
		log.Printf("[BrowserQueue] Starting %s with %d workers (30s timeout, 5s rate limit per task)", bq.name, bq.workerNum)
		for i := 1; i <= bq.workerNum; i++ {
			go bq.worker(i)
		}
	})
}

// Stop shuts down the queue
func (bq *BrowserQueue) Stop() {
	close(bq.stopChan)
}

// worker processes incoming browser tasks
func (bq *BrowserQueue) worker(workerID int) {
	for {
		select {
		case <-bq.stopChan:
			return
		case task, ok := <-bq.tasks:
			if !ok {
				return
			}
			bq.processTask(workerID, task)
		}
	}
}

// getFlareSolverrCandidates returns candidate endpoints for FlareSolverr
func getFlareSolverrCandidates() []string {
	var candidates []string
	if config.GlobalConfig != nil && config.GlobalConfig.FlareSolverrURL != "" {
		candidates = append(candidates, strings.TrimRight(config.GlobalConfig.FlareSolverrURL, "/"))
	}
	if envURL := os.Getenv("FLARESOLVERR_URL"); envURL != "" {
		trimmed := strings.TrimRight(envURL, "/")
		if !containsStr(candidates, trimmed) {
			candidates = append(candidates, trimmed)
		}
	}

	defaults := []string{
		"http://flaresolverr:8191/v1",
		"http://172.25.0.40:8191/v1",
		"http://127.0.0.1:8191/v1",
		"http://localhost:8191/v1",
	}
	for _, d := range defaults {
		if !containsStr(candidates, d) {
			candidates = append(candidates, d)
		}
	}
	return candidates
}

func containsStr(slice []string, val string) bool {
	for _, s := range slice {
		if s == val {
			return true
		}
	}
	return false
}

// processTask handles a single scraping task with FlareSolverr under 30s timeout and 5s rate limit
func (bq *BrowserQueue) processTask(workerID int, task *BrowserTask) {
	// 1. Check if task context was already cancelled/timed out while queued
	if task.Ctx.Err() != nil {
		task.ResultChan <- BrowserTaskResult{
			Error: fmt.Errorf("[%s] task context canceled before execution: %w", bq.name, task.Ctx.Err()),
		}
		return
	}

	// 2. Enforce strict 5s rate limit between outgoing browser requests
	enforceBrowserRateLimit()

	reqPayload := flareSolverrRequest{
		Cmd:        "request.get",
		URL:        task.URL,
		MaxTimeout: int(TaskTimeout / time.Millisecond), // 30000ms
	}

	payloadBytes, err := json.Marshal(reqPayload)
	if err != nil {
		task.ResultChan <- BrowserTaskResult{Error: fmt.Errorf("marshal flaresolverr request: %w", err)}
		return
	}

	candidates := getFlareSolverrCandidates()
	var lastErr error

	for _, endpoint := range candidates {
		log.Printf("[%s-Worker-%d] Trying FlareSolverr endpoint: %s for %s", bq.name, workerID, endpoint, task.URL)

		httpReq, err := http.NewRequestWithContext(task.Ctx, http.MethodPost, endpoint, bytes.NewReader(payloadBytes))
		if err != nil {
			lastErr = fmt.Errorf("create flaresolverr request (%s): %w", endpoint, err)
			continue
		}
		httpReq.Header.Set("Content-Type", "application/json")

		resp, err := bq.httpClient.Do(httpReq)
		if err != nil {
			lastErr = fmt.Errorf("flaresolverr request failed (%s): %w", endpoint, err)
			continue
		}

		bodyBytes, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("read flaresolverr response (%s): %w", endpoint, err)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("flaresolverr (%s) returned HTTP %d: %s", endpoint, resp.StatusCode, string(bodyBytes))
			continue
		}

		var fsResp flareSolverrResponse
		if err := json.Unmarshal(bodyBytes, &fsResp); err != nil {
			lastErr = fmt.Errorf("parse flaresolverr json (%s): %w", endpoint, err)
			continue
		}

		if fsResp.Status != "ok" {
			lastErr = fmt.Errorf("flaresolverr challenge resolution failed: %s", fsResp.Message)
			break // Server answered but challenge failed, no need to retry other endpoints
		}

		if fsResp.Solution.Status != http.StatusOK {
			task.ResultChan <- BrowserTaskResult{
				StatusCode: fsResp.Solution.Status,
				HTML:       fsResp.Solution.Response,
				Error:      fmt.Errorf("headless browser received HTTP %d for %s", fsResp.Solution.Status, task.URL),
			}
			return
		}

		log.Printf("[%s-Worker-%d] Successfully resolved %s (%d bytes HTML)", bq.name, workerID, task.URL, len(fsResp.Solution.Response))
		task.ResultChan <- BrowserTaskResult{
			StatusCode: fsResp.Solution.Status,
			HTML:       fsResp.Solution.Response,
			Error:      nil,
		}
		return
	}

	task.ResultChan <- BrowserTaskResult{
		Error: fmt.Errorf("all FlareSolverr endpoints failed; please ensure flaresolverr container is running. Last error: %w", lastErr),
	}
}

// FetchWithHeadlessBrowser queues a URL for headless browser resolution with strict 30s timeout.
// isInteractive = false: routes to the standard background queue (worker concurrency = 2)
// isInteractive = true: routes to the temporary queue dedicated to responsive customer frontend queries
func FetchWithHeadlessBrowser(targetURL string, isInteractive bool) (string, error) {
	mgr := GetQueueManager()
	var queue *BrowserQueue
	if isInteractive {
		queue = mgr.interactiveQueue
	} else {
		queue = mgr.standardQueue
	}

	ctx, cancel := context.WithTimeout(context.Background(), TaskTimeout)
	defer cancel()

	task := &BrowserTask{
		URL:        targetURL,
		Ctx:        ctx,
		ResultChan: make(chan BrowserTaskResult, 1),
	}

	// Try enqueuing task
	select {
	case queue.tasks <- task:
		// Enqueued successfully
	case <-ctx.Done():
		return "", fmt.Errorf("[%s] task timed out before enqueueing (30s limit): %w", queue.name, ctx.Err())
	default:
		return "", fmt.Errorf("[%s] task queue is full (capacity %d)", queue.name, cap(queue.tasks))
	}

	// Wait for worker result or timeout (30 seconds)
	select {
	case result := <-task.ResultChan:
		if result.Error != nil {
			return result.HTML, result.Error
		}
		return result.HTML, nil
	case <-ctx.Done():
		return "", fmt.Errorf("[%s] headless browser task timed out after 30s for %s", queue.name, targetURL)
	}
}
