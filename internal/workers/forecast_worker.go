package workers

import (
	"context"
	"log"
	"math"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type ForecastWorker struct {
	redis        *redis.Client
	ctx          context.Context
	cancel       context.CancelFunc
	schedule     string
	windowSize   int
}

type ForecastConfig struct {
	Schedule   string
	WindowSize int
}

func NewForecastWorker(redisClient *redis.Client, cfg ForecastConfig) *ForecastWorker {
	ctx, cancel := context.WithCancel(context.Background())
	windowSize := cfg.WindowSize
	if windowSize <= 0 {
		windowSize = 7
	}

	schedule := cfg.Schedule
	if schedule == "" {
		schedule = "daily"
	}

	return &ForecastWorker{
		redis:      redisClient,
		ctx:        ctx,
		cancel:     cancel,
		schedule:   schedule,
		windowSize: windowSize,
	}
}

func (w *ForecastWorker) Start() {
	go w.run()
	log.Println("Forecast worker started")
}

func (w *ForecastWorker) Stop() {
	w.cancel()
	log.Println("Forecast worker stopped")
}

func (w *ForecastWorker) run() {
	ticker := w.newTicker()
	defer ticker.Stop()

	for {
		select {
		case <-w.ctx.Done():
			return
		case <-ticker.C:
			w.processForecasts()
		}
	}
}

func (w *ForecastWorker) newTicker() *time.Ticker {
	var interval time.Duration
	switch w.schedule {
	case "weekly":
		interval = 7 * 24 * time.Hour
	case "daily":
		interval = 24 * time.Hour
	default:
		interval = 24 * time.Hour
	}
	return time.NewTicker(interval)
}

func (w *ForecastWorker) processForecasts() {
	ctx, cancel := context.WithTimeout(w.ctx, 30*time.Minute)
	defer cancel()

	products := w.getProductsForForecast(ctx)
	for _, product := range products {
		forecast := w.calculateForecast(product)
		w.storeForecastSnapshot(ctx, product.ID, forecast)
	}
}

type Product struct {
	ID           string
	Name         string
	SalesHistory []float64
}

type ForecastResult struct {
	ProductID     string    `json:"product_id"`
	ForecastQty  float64   `json:"forecast_qty"`
	WindowSize   int       `json:"window_size"`
	CalculatedAt time.Time `json:"calculated_at"`
}

func (w *ForecastWorker) getProductsForForecast(ctx context.Context) []Product {
	return []Product{}
}

func (w *ForecastWorker) calculateForecast(product Product) float64 {
	if len(product.SalesHistory) == 0 {
		return 0
	}

	history := product.SalesHistory
	windowSize := w.windowSize

	if len(history) < windowSize {
		windowSize = len(history)
	}

	start := len(history) - windowSize
	subset := history[start:]
	sum := 0.0

	for _, val := range subset {
		sum += val
	}

	average := sum / float64(len(subset))
	return math.Round(average*100) / 100
}

func (w *ForecastWorker) storeForecastSnapshot(ctx context.Context, productID string, forecast float64) {
	key := "forecast:" + productID

	data := map[string]interface{}{
		"product_id":    productID,
		"forecast_qty": forecast,
		"window_size":  w.windowSize,
		"calculated_at": time.Now().UTC().Format(time.RFC3339),
	}

	if w.redis != nil {
		if err := w.redis.HSet(ctx, key, data).Err(); err != nil {
			log.Printf("Failed to store forecast: %v", err)
		}
	}
}

func (w *ForecastWorker) GetForecast(ctx context.Context, productID string) (*ForecastResult, error) {
	if w.redis == nil {
		return nil, nil
	}

	key := "forecast:" + productID
	data, err := w.redis.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return nil, nil
	}

	result := &ForecastResult{
		ProductID: productID,
	}

	if val, ok := data["forecast_qty"]; ok {
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			result.ForecastQty = f
		}
	}

	if val, ok := data["window_size"]; ok {
		if i, err := strconv.Atoi(val); err == nil {
			result.WindowSize = i
		}
	}

	if val, ok := data["calculated_at"]; ok {
		if t, err := time.Parse(time.RFC3339, val); err == nil {
			result.CalculatedAt = t
		}
	}

	return result, nil
}