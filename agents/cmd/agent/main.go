package main

import (
	"encoding/json"
	"io"
	"log"
	"os"
	"sync/atomic"

	"github.com/nats-io/nats.go"
	"github.com/nikitanovikov/lab13-agents/internal/models"
	"github.com/nikitanovikov/lab13-agents/internal/warehouse"
)

var processedCount int64

func main() {
	natsURL := getenv("NATS_URL", "nats://localhost:4222")
	queueGroup := getenv("QUEUE_GROUP", "warehouse-agents")
	agentID := getenv("AGENT_ID", "agent-1")
	logPath := getenv("LOG_FILE", "logs/agent.log")

	logger := setupLogger(logPath)
	logger.Printf("[INFO] Агент склада %s запускается, NATS=%s, queue=%s", agentID, natsURL, queueGroup)

	nc, err := nats.Connect(natsURL)
	if err != nil {
		logger.Fatalf("[ERROR] Не удалось подключиться к NATS: %v", err)
	}
	defer nc.Close()

	_, err = nc.QueueSubscribe("tasks.process", queueGroup, func(m *nats.Msg) {
		var task models.Task
		if err := json.Unmarshal(m.Data, &task); err != nil {
			logger.Printf("[ERROR] Невалидная задача: %v", err)
			return
		}

		logger.Printf("[INFO] Агент %s получил задачу %s типа %s", agentID, task.ID, task.Type)

		output, err := warehouse.ProcessTask(task.Type, task.Payload)
		result := models.Result{TaskID: task.ID, Success: err == nil, Output: output}
		if err != nil {
			result.Success = false
			result.Error = err.Error()
			logger.Printf("[ERROR] Ошибка обработки %s: %v", task.ID, err)
		} else {
			atomic.AddInt64(&processedCount, 1)
			logger.Printf("[INFO] Задача %s выполнена, обработано всего: %d", task.ID, atomic.LoadInt64(&processedCount))
		}

		response, _ := json.Marshal(result)
		if pubErr := nc.Publish("tasks.completed", response); pubErr != nil {
			logger.Printf("[ERROR] Не удалось опубликовать результат: %v", pubErr)
		}
	})
	if err != nil {
		logger.Fatalf("[ERROR] Ошибка подписки: %v", err)
	}

	logger.Printf("[INFO] Агент %s слушает tasks.process (queue: %s)", agentID, queueGroup)
	select {}
}

func setupLogger(logPath string) *log.Logger {
	_ = os.MkdirAll("logs", 0755)
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return log.New(os.Stdout, "", log.LstdFlags)
	}
	return log.New(io.MultiWriter(os.Stdout, f), "", log.LstdFlags)
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
