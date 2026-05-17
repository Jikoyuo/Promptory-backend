-- 024_create_demand_forecast_snapshots.sql
-- StockWise: Demand forecast data storage
-- Stores statistical forecast outputs and ML model predictions per product/warehouse/week.

CREATE TABLE demand_forecast_snapshots (
    id                UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id   UUID          NOT NULL,

    -- Forecast scope
    product_id        UUID          NOT NULL,
    variant_id        UUID,

    -- If no variant, forecast applies to all variants of this product
    forecast_agg_level VARCHAR(20)   NOT NULL DEFAULT 'variant'::VARCHAR,  -- 'product' | 'variant'

    -- Time bucket (weekly by default; can be daily for high-velocity products)
    bucket_start      DATE          NOT NULL,  -- Start of the forecast period
    bucket_end        DATE          NOT NULL,  -- End of the forecast period

    -- Forecasting method
    method            VARCHAR(50)   NOT NULL,  -- 'moving_average', 'exponential_smoothing', 'arima', 'ml_ensemble'
    model_version     VARCHAR(50),

    -- Forecast outputs
    predicted_demand  NUMERIC(12,3) NOT NULL,  -- Base predicted quantity
    lower_bound       NUMERIC(12,3),            -- 95% CI lower bound
    upper_bound       NUMERIC(12,3),            -- 95% CI upper bound

    -- Confidence score (0-1)
    confidence        NUMERIC(3,2),

    -- Seasonality factor (e.g., 1.5 = 50% above average due to seasonality)
    seasonality_factor NUMERIC(5,3),

    -- Historical window used to train this forecast
    training_data_start DATE,
    training_data_end   DATE,

    -- Warehouse context (NULL = aggregate forecast for all warehouses)
    warehouse_id      UUID,

    -- Reorder suggestion trigger
    suggested_reorder_qty NUMERIC(12,3),
    reorder_lead_time_days INT,

    -- Snapshot metadata
    snapshot_at       TIMESTAMPTZ   NOT NULL DEFAULT NOW(),

    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

-- Index for product forecast time series (forecasting dashboard)
CREATE INDEX idx_demand_forecast_product_bucket
    ON demand_forecast_snapshots(product_id, warehouse_id, bucket_start DESC)
    WHERE deleted_at IS NULL;

-- Index for variant-level forecast
CREATE INDEX idx_demand_forecast_variant_bucket
    ON demand_forecast_snapshots(variant_id, bucket_start DESC)
    WHERE variant_id IS NOT NULL;

-- Index for warehouse-level forecast
CREATE INDEX idx_demand_forecast_warehouse_bucket
    ON demand_forecast_snapshots(organization_id, warehouse_id, bucket_start DESC)
    WHERE warehouse_id IS NOT NULL;

-- Index for forecast method filtering (A/B testing different models)
CREATE INDEX idx_demand_forecast_method
    ON demand_forecast_snapshots(organization_id, method, bucket_start DESC);

-- Index for snapshot time range (retention management)
CREATE INDEX idx_demand_forecast_snapshot_at
    ON demand_forecast_snapshots(snapshot_at DESC);

-- Index for upcoming forecast period lookup (reorder suggestion job)
CREATE INDEX idx_demand_forecast_upcoming
    ON demand_forecast_snapshots(warehouse_id, bucket_start)
    WHERE predicted_demand > 0 AND deleted_at IS NULL;

COMMENT ON TABLE demand_forecast_snapshots IS 'Statistical and ML demand forecasts per product/warehouse/time bucket.';
COMMENT ON COLUMN demand_forecast_snapshots.forecast_agg_level IS 'variant=per-variant forecast, product=aggregate across all variants';
COMMENT ON COLUMN demand_forecast_snapshots.method             IS 'forecasting algorithm used: moving_average, exponential_smoothing, arima, ml_ensemble';
COMMENT ON COLUMN demand_forecast_snapshots.confidence          IS 'Model confidence score 0.00-1.00; low confidence forecasts are flagged';