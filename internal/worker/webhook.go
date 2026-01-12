package worker

import (
	"bytes"
	"context"

	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/StepanK17/geo-alerts-service/internal/domain"
	"github.com/StepanK17/geo-alerts-service/internal/queue"
	"github.com/StepanK17/geo-alerts-service/internal/repository"
)

type WebhookWorkerConfig struct {
	WebhookURL    string
	MaxAttempts   int
	RetryInterval time.Duration
	Timeout       time.Duration
	WorkerCount   int
	PollInterval  time.Duration
}

type WebhookWorker struct {
	config     WebhookWorkerConfig
	queue      queue.WebhookQueue
	repo       repository.WebhookRepository
	httpClient *http.Client
	stopCh     chan struct{}
	wg         sync.WaitGroup
}

func NewWebhookWorker(
	config WebhookWorkerConfig,
	queue queue.WebhookQueue,
	repo repository.WebhookRepository,
) *WebhookWorker {
	if config.WorkerCount <= 0 {
		config.WorkerCount = 2
	}
	if config.PollInterval <= 0 {
		config.PollInterval = time.Second
	}
	if config.MaxAttempts <= 0 {
		config.MaxAttempts = 5
	}
	if config.RetryInterval <= 0 {
		config.RetryInterval = 5 * time.Second
	}
	if config.Timeout <= 0 {
		config.Timeout = 10 * time.Second
	}

	return &WebhookWorker{
		config: config,
		queue:  queue,
		repo:   repo,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
		stopCh: make(chan struct{}),
	}
}

func (w *WebhookWorker) Start(ctx context.Context) {
	log.Printf("starting webhook worker with %d workers", w.config.WorkerCount)

	for i := 0; i < w.config.WorkerCount; i++ {
		w.wg.Add(1)
		go w.runWorker(ctx, i)
	}
}

func (w *WebhookWorker) Stop() {
	log.Println("stopping webhook worker...")
	close(w.stopCh)
	w.wg.Wait()
	log.Println("webhook worker stopped")
}

func (w *WebhookWorker) runWorker(ctx context.Context, workerID int) {
	defer w.wg.Done()

	ticker := time.NewTicker(w.config.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-w.stopCh:
			return
		case <-ticker.C:
			w.processTask(ctx, workerID)
		}
	}
}

func (w *WebhookWorker) processTask(ctx context.Context, workerID int) {
	task, err := w.queue.Pop(ctx)
	if err != nil {
		log.Printf("[worker-%d] failed to pop task: %v", workerID, err)
		return
	}

	if task == nil {
		return
	}

	log.Printf("[worker-%d] processing task %d for user %s", workerID, task.ID, task.UserID)

	if err := w.sendWebhook(ctx, task); err != nil {
		w.handleFailure(ctx, task, err, workerID)
		return
	}

	w.handleSuccess(ctx, task, workerID)
}

func (w *WebhookWorker) sendWebhook(ctx context.Context, task *domain.WebhookTask) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.config.WebhookURL, bytes.NewReader(task.Payload))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Webhook-ID", fmt.Sprintf("%d", task.ID))
	req.Header.Set("X-User-ID", task.UserID)

	resp, err := w.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	return fmt.Errorf("webhook returned status %d: %s", resp.StatusCode, string(body))
}

func (w *WebhookWorker) handleSuccess(ctx context.Context, task *domain.WebhookTask, workerID int) {
	if err := w.repo.UpdateStatus(ctx, task.ID, domain.WebhookStatusSent, ""); err != nil {
		log.Printf("[worker-%d] failed to update task status: %v", workerID, err)
	}

	if err := w.queue.Complete(ctx, task.ID); err != nil {
		log.Printf("[worker-%d] failed to complete task in queue: %v", workerID, err)
	}

	log.Printf("[worker-%d] task %d completed successfully", workerID, task.ID)
}

func (w *WebhookWorker) handleFailure(ctx context.Context, task *domain.WebhookTask, sendErr error, workerID int) {
	log.Printf("[worker-%d] task %d failed: %v", workerID, task.ID, sendErr)

	if err := w.repo.IncrementAttempts(ctx, task.ID); err != nil {
		log.Printf("[worker-%d] failed to increment attempts: %v", workerID, err)
	}

	newAttempts := task.Attempts + 1

	if newAttempts >= w.config.MaxAttempts {
		log.Printf("[worker-%d] task %d exceeded max attempts, marking as failed", workerID, task.ID)

		if err := w.repo.UpdateStatus(ctx, task.ID, domain.WebhookStatusFailed, sendErr.Error()); err != nil {
			log.Printf("[worker-%d] failed to update task status: %v", workerID, err)
		}

		if err := w.queue.Complete(ctx, task.ID); err != nil {
			log.Printf("[worker-%d] failed to complete task in queue: %v", workerID, err)
		}

		return
	}

	delay := w.calculateBackoff(newAttempts)
	task.Attempts = newAttempts

	if err := w.queue.Retry(ctx, *task, delay); err != nil {
		log.Printf("[worker-%d] failed to retry task: %v", workerID, err)
	}

	log.Printf("[worker-%d] task %d scheduled for retry in %s (attempt %d/%d)",
		workerID, task.ID, delay, newAttempts, w.config.MaxAttempts)
}

func (w *WebhookWorker) calculateBackoff(attempt int) time.Duration {

	backoff := w.config.RetryInterval
	for i := 1; i < attempt; i++ {
		backoff *= 2
	}

	maxBackoff := 5 * time.Minute
	if backoff > maxBackoff {
		backoff = maxBackoff
	}

	return backoff
}
