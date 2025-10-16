package metrics

import (
	"fmt"
	"net/http"
	"time"

	"github.com/QuantumNous/new-api/internal/config"
	"github.com/QuantumNous/new-api/internal/infrastructure/logger"
	"github.com/prometheus/client_golang/prometheus"
	"go.uber.org/zap"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Metrics 监控指标接口
type Metrics interface {
	RegisterCounter(name, help string, labels []string) prometheus.CounterVec
	RegisterGauge(name, help string, labels []string) prometheus.GaugeVec
	RegisterHistogram(name, help string, labels []string) prometheus.HistogramVec
	RegisterSummary(name, help string, labels []string) prometheus.SummaryVec
	StartServer() error
	Stop()
}

// metrics 监控指标实现
type metrics struct {
	config     config.MetricsConfig
	logger     logger.Logger
	registry   *prometheus.Registry
	server     *http.Server
	counters   map[string]*prometheus.CounterVec
	gauges     map[string]*prometheus.GaugeVec
	histograms map[string]*prometheus.HistogramVec
	summaries  map[string]*prometheus.SummaryVec
}

// NewMetrics 创建监控指标实例
func NewMetrics(cfg config.MetricsConfig, log logger.Logger) Metrics {
	registry := prometheus.NewRegistry()
	
	// 注册默认指标
	registry.MustRegister(prometheus.NewGoCollector())
	registry.MustRegister(prometheus.NewProcessCollector(prometheus.ProcessCollectorOpts{}))

	return &metrics{
		config:     cfg,
		logger:     log,
		registry:   registry,
		counters:   make(map[string]*prometheus.CounterVec),
		gauges:     make(map[string]*prometheus.GaugeVec),
		histograms: make(map[string]*prometheus.HistogramVec),
		summaries:  make(map[string]*prometheus.SummaryVec),
	}
}

// RegisterCounter 注册计数器
func (m *metrics) RegisterCounter(name, help string, labels []string) prometheus.CounterVec {
	if counter, exists := m.counters[name]; exists {
		return *counter
	}

	counter := promauto.With(m.registry).NewCounterVec(
		prometheus.CounterOpts{
			Name: name,
			Help: help,
		},
		labels,
	)

	m.counters[name] = counter
	return *counter
}

// RegisterGauge 注册仪表盘
func (m *metrics) RegisterGauge(name, help string, labels []string) prometheus.GaugeVec {
	if gauge, exists := m.gauges[name]; exists {
		return *gauge
	}

	gauge := promauto.With(m.registry).NewGaugeVec(
		prometheus.GaugeOpts{
			Name: name,
			Help: help,
		},
		labels,
	)

	m.gauges[name] = gauge
	return *gauge
}

// RegisterHistogram 注册直方图
func (m *metrics) RegisterHistogram(name, help string, labels []string) prometheus.HistogramVec {
	if histogram, exists := m.histograms[name]; exists {
		return *histogram
	}

	histogram := promauto.With(m.registry).NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    name,
			Help:    help,
			Buckets: prometheus.DefBuckets,
		},
		labels,
	)

	m.histograms[name] = histogram
	return *histogram
}

// RegisterSummary 注册摘要
func (m *metrics) RegisterSummary(name, help string, labels []string) prometheus.SummaryVec {
	if summary, exists := m.summaries[name]; exists {
		return *summary
	}

	summary := promauto.With(m.registry).NewSummaryVec(
		prometheus.SummaryOpts{
			Name:       name,
			Help:       help,
			Objectives: map[float64]float64{0.5: 0.05, 0.9: 0.01, 0.99: 0.001},
		},
		labels,
	)

	m.summaries[name] = summary
	return *summary
}

// StartServer 启动监控服务器
func (m *metrics) StartServer() error {
	if !m.config.Enabled {
		return nil
	}

	mux := http.NewServeMux()
	mux.Handle(m.config.Path, promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{}))

	m.server = &http.Server{
		Addr:         fmt.Sprintf(":%d", m.config.Port),
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		m.logger.Info("Starting metrics server", 
			zap.String("addr", m.server.Addr),
			zap.String("path", m.config.Path))
		
		if err := m.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			m.logger.Error("Metrics server error", zap.Error(err))
		}
	}()

	return nil
}

// Stop 停止监控服务器
func (m *metrics) Stop() {
	if m.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		
		if err := m.server.Shutdown(ctx); err != nil {
			m.logger.Error("Failed to shutdown metrics server", zap.Error(err))
		}
	}
}

// 预定义的指标
var (
	// HTTP请求指标
	HTTPRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	HTTPRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	// 业务指标
	UserQuotaUsed = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "user_quota_used",
			Help: "User quota usage",
		},
		[]string{"user_id"},
	)

	ChannelRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "channel_requests_total",
			Help: "Total number of channel requests",
		},
		[]string{"channel_id", "model"},
	)

	ChannelRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "channel_request_duration_seconds",
			Help:    "Channel request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"channel_id", "model"},
	)

	// 系统指标
	DatabaseConnections = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "database_connections",
			Help: "Number of database connections",
		},
		[]string{"type"},
	)

	CacheHits = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_hits_total",
			Help: "Total number of cache hits",
		},
		[]string{"cache_type"},
	)

	CacheMisses = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_misses_total",
			Help: "Total number of cache misses",
		},
		[]string{"cache_type"},
	)
)

// RegisterDefaultMetrics 注册默认指标
func RegisterDefaultMetrics(registry *prometheus.Registry) {
	registry.MustRegister(
		HTTPRequestsTotal,
		HTTPRequestDuration,
		UserQuotaUsed,
		ChannelRequestsTotal,
		ChannelRequestDuration,
		DatabaseConnections,
		CacheHits,
		CacheMisses,
	)
}
