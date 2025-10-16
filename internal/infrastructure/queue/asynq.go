package queue

import (
	"context"
	"fmt"
	"time"

	"github.com/QuantumNous/new-api/internal/config"
	"github.com/QuantumNous/new-api/internal/infrastructure/logger"
	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

// Queue 任务队列接口
type Queue interface {
	Enqueue(task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error)
	EnqueueIn(duration time.Duration, task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error)
	EnqueueAt(t time.Time, task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error)
	Start() error
	Stop()
	RegisterHandler(pattern string, handler asynq.Handler)
	GetServer() *asynq.Server
	GetClient() *asynq.Client
}

// queue 任务队列实现
type queue struct {
	config   config.QueueConfig
	logger   logger.Logger
	server   *asynq.Server
	client   *asynq.Client
	handlers map[string]asynq.Handler
}

// NewQueue 创建任务队列实例
func NewQueue(cfg config.QueueConfig, log logger.Logger) (Queue, error) {
	if !cfg.Enabled {
		return &noopQueue{}, nil
	}

	// 创建Redis连接配置
	redisOpt := asynq.RedisClientOpt{
		Addr: cfg.Redis,
	}

	// 创建服务器
	server := asynq.NewServer(redisOpt, asynq.Config{
		Concurrency: cfg.Concurrency,
		Queues: map[string]int{
			"critical": 6,
			"default":  3,
			"low":      1,
		},
		ErrorHandler: asynq.ErrorHandlerFunc(func(ctx context.Context, task *asynq.Task, err error) {
			log.Error("Task failed",
				zap.String("type", task.Type()),
				zap.String("payload", string(task.Payload())),
				zap.Error(err))
		}),
		Logger: &queueLogger{logger: log},
	})

	// 创建客户端
	client := asynq.NewClient(redisOpt)

	return &queue{
		config:   cfg,
		logger:   log,
		server:   server,
		client:   client,
		handlers: make(map[string]asynq.Handler),
	}, nil
}

// Enqueue 立即入队任务
func (q *queue) Enqueue(task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
	return q.client.Enqueue(task, opts...)
}

// EnqueueIn 延迟入队任务
func (q *queue) EnqueueIn(duration time.Duration, task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
	return q.client.EnqueueIn(duration, task, opts...)
}

// EnqueueAt 定时入队任务
func (q *queue) EnqueueAt(t time.Time, task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
	return q.client.EnqueueAt(t, task, opts...)
}

// Start 启动队列服务器
func (q *queue) Start() error {
	if q.server == nil {
		return fmt.Errorf("queue server not initialized")
	}

	// 注册处理器
	for pattern, handler := range q.handlers {
		if err := q.server.Start(asynq.HandlerFunc(handler.ServeTask)); err != nil {
			return fmt.Errorf("failed to register handler for pattern %s: %w", pattern, err)
		}
	}

	// 启动服务器
	go func() {
		q.logger.Info("Starting queue server")
		if err := q.server.Run(asynq.HandlerFunc(func(ctx context.Context, t *asynq.Task) error {
			handler, exists := q.handlers[t.Type()]
			if !exists {
				return fmt.Errorf("no handler found for task type: %s", t.Type())
			}
			return handler.ServeTask(ctx, t)
		})); err != nil {
			q.logger.Error("Queue server error", zap.Error(err))
		}
	}()

	return nil
}

// Stop 停止队列服务器
func (q *queue) Stop() {
	if q.server != nil {
		q.server.Shutdown()
	}
	if q.client != nil {
		q.client.Close()
	}
}

// RegisterHandler 注册任务处理器
func (q *queue) RegisterHandler(pattern string, handler asynq.Handler) {
	q.handlers[pattern] = handler
}

// GetServer 获取服务器实例
func (q *queue) GetServer() *asynq.Server {
	return q.server
}

// GetClient 获取客户端实例
func (q *queue) GetClient() *asynq.Client {
	return q.client
}

// noopQueue 空操作队列（用于队列未启用时）
type noopQueue struct{}

func (n *noopQueue) Enqueue(task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
	return &asynq.TaskInfo{}, nil
}

func (n *noopQueue) EnqueueIn(duration time.Duration, task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
	return &asynq.TaskInfo{}, nil
}

func (n *noopQueue) EnqueueAt(t time.Time, task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
	return &asynq.TaskInfo{}, nil
}

func (n *noopQueue) Start() error {
	return nil
}

func (n *noopQueue) Stop() {}

func (n *noopQueue) RegisterHandler(pattern string, handler asynq.Handler) {}

func (n *noopQueue) GetServer() *asynq.Server {
	return nil
}

func (n *noopQueue) GetClient() *asynq.Client {
	return nil
}

// queueLogger 队列日志适配器
type queueLogger struct {
	logger logger.Logger
}

func (l *queueLogger) Debug(args ...interface{}) {
	l.logger.Debug(fmt.Sprint(args...))
}

func (l *queueLogger) Info(args ...interface{}) {
	l.logger.Info(fmt.Sprint(args...))
}

func (l *queueLogger) Warn(args ...interface{}) {
	l.logger.Warn(fmt.Sprint(args...))
}

func (l *queueLogger) Error(args ...interface{}) {
	l.logger.Error(fmt.Sprint(args...))
}

func (l *queueLogger) Fatal(args ...interface{}) {
	l.logger.Fatal(fmt.Sprint(args...))
}

// 预定义任务类型
const (
	TaskTypeEmailNotification = "email:notification"
	TaskTypeChannelTest       = "channel:test"
	TaskTypeDataSync          = "data:sync"
	TaskTypeCleanup           = "cleanup"
)

// 任务处理器示例
type EmailNotificationHandler struct {
	logger logger.Logger
}

func (h *EmailNotificationHandler) ServeTask(ctx context.Context, t *asynq.Task) error {
	h.logger.Info("Processing email notification task",
		zap.String("type", t.Type()),
		zap.String("payload", string(t.Payload())))
	
	// 实现邮件发送逻辑
	return nil
}

type ChannelTestHandler struct {
	logger logger.Logger
}

func (h *ChannelTestHandler) ServeTask(ctx context.Context, t *asynq.Task) error {
	h.logger.Info("Processing channel test task",
		zap.String("type", t.Type()),
		zap.String("payload", string(t.Payload())))
	
	// 实现通道测试逻辑
	return nil
}
