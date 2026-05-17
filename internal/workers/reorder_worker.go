package workers

import (
	"context"
	"log"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type ReorderWorker struct {
	redis  *redis.Client
	ctx    context.Context
	cancel context.CancelFunc
}

type ReorderSuggestion struct {
	ID           string    `json:"id"`
	OrgID        string    `json:"org_id"`
	ProductID    string    `json:"product_id"`
	ProductName  string    `json:"product_name"`
	WarehouseID  string    `json:"warehouse_id"`
	SuggestedQty float64   `json:"suggested_qty"`
	CurrentQty   float64   `json:"current_qty"`
	ReorderPoint float64   `json:"reorder_point"`
	ForecastQty  float64   `json:"forecast_qty"`
	CreatedAt    time.Time `json:"created_at"`
	Status       string    `json:"status"`
}

func NewReorderWorker(redisClient *redis.Client) *ReorderWorker {
	ctx, cancel := context.WithCancel(context.Background())
	return &ReorderWorker{
		redis:  redisClient,
		ctx:    ctx,
		cancel: cancel,
	}
}

func (w *ReorderWorker) Start() {
	go w.run()
	log.Println("Reorder worker started")
}

func (w *ReorderWorker) Stop() {
	w.cancel()
	log.Println("Reorder worker stopped")
}

func (w *ReorderWorker) run() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-w.ctx.Done():
			return
		case <-ticker.C:
			w.processReorderSuggestions()
		}
	}
}

func (w *ReorderWorker) processReorderSuggestions() {
	ctx, cancel := context.WithTimeout(w.ctx, 15*time.Minute)
	defer cancel()

	suggestions := w.generateSuggestions(ctx)
	for _, suggestion := range suggestions {
		w.storeSuggestion(ctx, suggestion)
	}

	log.Printf("Generated %d reorder suggestions", len(suggestions))
}

func (w *ReorderWorker) generateSuggestions(ctx context.Context) []ReorderSuggestion {
	return []ReorderSuggestion{}
}

func (w *ReorderWorker) storeSuggestion(ctx context.Context, suggestion ReorderSuggestion) {
	if w.redis == nil {
		return
	}

	key := "reorder:" + suggestion.OrgID + ":" + suggestion.ProductID
	data := map[string]interface{}{
		"id":             suggestion.ID,
		"org_id":         suggestion.OrgID,
		"product_id":     suggestion.ProductID,
		"product_name":   suggestion.ProductName,
		"warehouse_id":   suggestion.WarehouseID,
		"suggested_qty":  suggestion.SuggestedQty,
		"current_qty":    suggestion.CurrentQty,
		"reorder_point":  suggestion.ReorderPoint,
		"forecast_qty":   suggestion.ForecastQty,
		"created_at":     suggestion.CreatedAt.UTC().Format(time.RFC3339),
		"status":         suggestion.Status,
	}

	if err := w.redis.HSet(ctx, key, data).Err(); err != nil {
		log.Printf("Failed to store reorder suggestion: %v", err)
	}
}

func (w *ReorderWorker) GetSuggestions(ctx context.Context, orgID string) ([]ReorderSuggestion, error) {
	if w.redis == nil {
		return nil, nil
	}

	pattern := "reorder:" + orgID + ":*"
	keys, err := w.redis.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, err
	}

	var suggestions []ReorderSuggestion
	for _, key := range keys {
		data, err := w.redis.HGetAll(ctx, key).Result()
		if err != nil {
			continue
		}

		suggestion := ReorderSuggestion{OrgID: orgID}
		if val, ok := data["product_id"]; ok {
			suggestion.ProductID = val
		}
		if val, ok := data["suggested_qty"]; ok {
			if f, err := strconv.ParseFloat(val, 64); err == nil {
				suggestion.SuggestedQty = f
			}
		}
		if val, ok := data["status"]; ok {
			suggestion.Status = val
		}

		suggestions = append(suggestions, suggestion)
	}

	return suggestions, nil
}