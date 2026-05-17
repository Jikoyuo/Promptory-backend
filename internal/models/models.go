// Package models defines the StockWise domain entities. All primary and
// foreign keys are UUID strings (matching the migrations and Supabase
// conventions). UUIDs are generated in BeforeCreate hooks via
// gorm.io/google/uuid when the caller hasn't supplied one.
package models

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// NewID returns a new UUIDv4 string (8-4-4-4-12 lower-case hex).
// Used by the BeforeCreate hooks below and by services that need to mint
// an ID before persisting.
func NewID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	// Set version (4) and variant (RFC4122) bits.
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	h := hex.EncodeToString(b)
	return fmt.Sprintf("%s-%s-%s-%s-%s", h[0:8], h[8:12], h[12:16], h[16:20], h[20:32])
}

// SubscriptionInfo represents plan limits for an organization.
type SubscriptionInfo struct {
	MaxUsers      int `json:"max_users"`
	MaxWarehouses int `json:"max_warehouses"`
	MaxProducts   int `json:"max_products"`
}

// Subscription plans
type SubscriptionPlan string

const (
	PlanFree       SubscriptionPlan = "free"
	PlanStarter    SubscriptionPlan = "starter"
	PlanPro        SubscriptionPlan = "pro"
	PlanEnterprise SubscriptionPlan = "enterprise"
)

// User roles
type UserRole string

const (
	RoleOwner  UserRole = "owner"
	RoleAdmin  UserRole = "admin"
	RoleStaff  UserRole = "staff"
	RoleViewer UserRole = "viewer"
)

// PlanLimits maps each plan to its limits. Used by services to enforce
// subscription quotas before creating new resources.
var PlanLimits = map[SubscriptionPlan]SubscriptionInfo{
	PlanFree:       {MaxUsers: 2, MaxWarehouses: 1, MaxProducts: 100},
	PlanStarter:    {MaxUsers: 5, MaxWarehouses: 3, MaxProducts: 1000},
	PlanPro:        {MaxUsers: 20, MaxWarehouses: 10, MaxProducts: 100000},
	PlanEnterprise: {MaxUsers: 999999, MaxWarehouses: 999999, MaxProducts: 999999},
}

// --- Core ---

type Organization struct {
	ID               string           `gorm:"type:uuid;primaryKey" json:"id"`
	Name             string           `gorm:"size:255;not null" json:"name"`
	Slug             string           `gorm:"size:255;uniqueIndex" json:"slug,omitempty"`
	SubscriptionPlan SubscriptionPlan `gorm:"size:50;default:'free';column:plan" json:"plan"`
	Timezone         string           `gorm:"size:50;default:'UTC'" json:"timezone"`
	CurrencyCode     string           `gorm:"size:10;default:'USD'" json:"currency_code"`
	IsActive         bool             `gorm:"default:true" json:"is_active"`
	TrialEndsAt      *time.Time       `json:"trial_ends_at,omitempty"`
	APIKey           sql.NullString   `gorm:"type:varchar(255);uniqueIndex" json:"-"`
	StripeSubID      sql.NullString   `gorm:"type:varchar(255)" json:"-"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
	DeletedAt        gorm.DeletedAt   `gorm:"index" json:"-"`
}

func (o *Organization) BeforeCreate(tx *gorm.DB) error {
	if o.ID == "" {
		o.ID = NewID()
	}
	return nil
}

type User struct {
	ID           string         `gorm:"type:uuid;primaryKey" json:"id"`
	OrgID        string         `gorm:"type:uuid;index;not null" json:"org_id"`
	Email        string         `gorm:"size:255;uniqueIndex;not null" json:"email"`
	PasswordHash string         `gorm:"size:255;not null" json:"-"`
	Name         string         `gorm:"size:255" json:"name"`
	Role         UserRole       `gorm:"size:50;default:'staff'" json:"role"`
	IsActive     bool           `gorm:"default:true" json:"is_active"`
	LastLoginAt  *time.Time     `json:"last_login_at,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = NewID()
	}
	return nil
}

type RefreshToken struct {
	ID        string    `gorm:"type:uuid;primaryKey" json:"id"`
	UserID    string    `gorm:"type:uuid;index;not null" json:"user_id"`
	TokenHash string    `gorm:"size:128;uniqueIndex;not null" json:"-"`
	ExpiresAt time.Time `gorm:"not null;index" json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

func (r *RefreshToken) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = NewID()
	}
	return nil
}

type Warehouse struct {
	ID        string         `gorm:"type:uuid;primaryKey" json:"id"`
	OrgID     string         `gorm:"type:uuid;index;not null" json:"org_id"`
	Name      string         `gorm:"size:255;not null" json:"name"`
	Code      string         `gorm:"size:50" json:"code,omitempty"`
	Address   string         `gorm:"size:500" json:"address"`
	IsActive  bool           `gorm:"default:true" json:"is_active"`
	IsDefault bool           `gorm:"default:false" json:"is_default"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (w *Warehouse) BeforeCreate(tx *gorm.DB) error {
	if w.ID == "" {
		w.ID = NewID()
	}
	return nil
}

type ZoneLevel string

const (
	ZoneLevelAisle ZoneLevel = "aisle"
	ZoneLevelRack  ZoneLevel = "rack"
	ZoneLevelBin   ZoneLevel = "bin"
)

type WarehouseZone struct {
	ID           string         `gorm:"type:uuid;primaryKey" json:"id"`
	WarehouseID  string         `gorm:"type:uuid;index;not null" json:"warehouse_id"`
	Name         string         `gorm:"size:100;not null" json:"name"`
	Level        ZoneLevel      `gorm:"size:50" json:"level"`
	ParentZoneID *string        `gorm:"type:uuid;index" json:"parent_zone_id,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (z *WarehouseZone) BeforeCreate(tx *gorm.DB) error {
	if z.ID == "" {
		z.ID = NewID()
	}
	return nil
}

type Category struct {
	ID         string         `gorm:"type:uuid;primaryKey" json:"id"`
	OrgID      string         `gorm:"type:uuid;index;not null" json:"org_id"`
	ParentID   *string        `gorm:"type:uuid;index" json:"parent_id,omitempty"`
	Name       string         `gorm:"size:255;not null" json:"name"`
	DepthLevel int            `gorm:"default:0" json:"depth_level"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

func (c *Category) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = NewID()
	}
	return nil
}

type CustomAttribute struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}

type Product struct {
	ID               string            `gorm:"type:uuid;primaryKey" json:"id"`
	OrgID            string            `gorm:"type:uuid;index;not null" json:"org_id"`
	CategoryID       *string           `gorm:"type:uuid;index" json:"category_id,omitempty"`
	SKU              string            `gorm:"size:100;index" json:"sku"`
	BarcodeEAN       string            `gorm:"size:50" json:"barcode_ean,omitempty"`
	BarcodeUPC       string            `gorm:"size:50" json:"barcode_upc,omitempty"`
	Name             string            `gorm:"size:255;not null" json:"name"`
	Description      string            `gorm:"type:text" json:"description,omitempty"`
	UnitOfMeasure   string            `gorm:"size:50;default:'pcs'" json:"unit_of_measure"`
	UnitCost         float64           `gorm:"type:decimal(15,4)" json:"unit_cost"`
	SellingPrice     float64           `gorm:"type:decimal(15,4)" json:"selling_price"`
	ReorderPoint     int               `gorm:"default:0" json:"reorder_point"`
	ReorderQuantity  int               `gorm:"default:0" json:"reorder_quantity"`
	MinStockLevel    int               `gorm:"default:0" json:"min_stock_level"`
	MaxStockLevel    int               `gorm:"default:0" json:"max_stock_level"`
	IsSerialized     bool              `gorm:"default:false" json:"is_serialized"`
	IsBundle         bool              `gorm:"default:false" json:"is_bundle"`
	IsActive         bool              `gorm:"default:true" json:"is_active"`
	ImageURL         string            `gorm:"size:500" json:"image_url,omitempty"`
	CustomAttributes []CustomAttribute `gorm:"type:jsonb;serializer:json" json:"custom_attributes,omitempty"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
	DeletedAt        gorm.DeletedAt    `gorm:"index" json:"-"`
}

func (p *Product) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		p.ID = NewID()
	}
	return nil
}

type ProductVariant struct {
	ID         string            `gorm:"type:uuid;primaryKey" json:"id"`
	ProductID  string            `gorm:"type:uuid;index;not null" json:"product_id"`
	SKUSuffix  string            `gorm:"size:100" json:"sku_suffix"`
	Name       string            `gorm:"size:255" json:"name"`
	Attributes []CustomAttribute `gorm:"type:jsonb;serializer:json" json:"attributes,omitempty"`
	Price      float64           `gorm:"type:decimal(15,4)" json:"price"`
	Cost       float64           `gorm:"type:decimal(15,4)" json:"cost"`
	IsActive   bool              `gorm:"default:true" json:"is_active"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
}

func (v *ProductVariant) BeforeCreate(tx *gorm.DB) error {
	if v.ID == "" {
		v.ID = NewID()
	}
	return nil
}

type BundleComponent struct {
	ID             string `gorm:"type:uuid;primaryKey" json:"id"`
	BundleID       string `gorm:"type:uuid;index;not null" json:"bundle_id"`
	ComponentID    string `gorm:"type:uuid;index;not null" json:"component_id"`
	Quantity       int    `gorm:"not null" json:"quantity"`
	AutoDeduct     bool   `gorm:"default:true" json:"auto_deduct"`
}

func (b *BundleComponent) BeforeCreate(tx *gorm.DB) error {
	if b.ID == "" {
		b.ID = NewID()
	}
	return nil
}

type Supplier struct {
	ID               string         `gorm:"type:uuid;primaryKey" json:"id"`
	OrgID            string         `gorm:"type:uuid;index;not null" json:"org_id"`
	Name             string         `gorm:"size:255;not null" json:"name"`
	ContactPerson    string         `gorm:"size:255" json:"contact_person,omitempty"`
	Email            string         `gorm:"size:255" json:"email,omitempty"`
	Phone            string         `gorm:"size:50" json:"phone,omitempty"`
	Address          string         `gorm:"size:500" json:"address,omitempty"`
	Country          string         `gorm:"size:50" json:"country,omitempty"`
	LeadTimeDays     int            `gorm:"default:0" json:"lead_time_days"`
	ReliabilityScore float64        `gorm:"type:decimal(3,2);default:1.0" json:"reliability_score"`
	IsActive         bool           `gorm:"default:true" json:"is_active"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
}

func (s *Supplier) BeforeCreate(tx *gorm.DB) error {
	if s.ID == "" {
		s.ID = NewID()
	}
	return nil
}

// --- Inventory engine ---

type Inventory struct {
	ID              string    `gorm:"type:uuid;primaryKey" json:"id"`
	OrgID           string    `gorm:"type:uuid;index;not null" json:"org_id"`
	ProductID       string    `gorm:"type:uuid;index;not null" json:"product_id"`
	VariantID       *string   `gorm:"type:uuid;index" json:"variant_id,omitempty"`
	WarehouseID     string    `gorm:"type:uuid;index;not null" json:"warehouse_id"`
	ZoneID          *string   `gorm:"type:uuid;index" json:"zone_id,omitempty"`
	QuantityOnHand  int       `gorm:"default:0;not null" json:"quantity_on_hand"`
	Reserved        int       `gorm:"default:0;not null" json:"reserved"`
	InTransit       int       `gorm:"default:0;not null" json:"in_transit"`
	Damaged         int       `gorm:"default:0;not null" json:"damaged"`
	AvgUnitCost     float64   `gorm:"type:decimal(15,4);default:0" json:"avg_unit_cost"`
	LastCountedAt   *time.Time `json:"last_counted_at,omitempty"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (i *Inventory) BeforeCreate(tx *gorm.DB) error {
	if i.ID == "" {
		i.ID = NewID()
	}
	return nil
}

type MovementType string

const (
	MovementIn              MovementType = "in"
	MovementOut             MovementType = "out"
	MovementTransferOut     MovementType = "transfer_out"
	MovementTransferIn      MovementType = "transfer_in"
	MovementAdjustment      MovementType = "adjustment"
	MovementCountCorrection MovementType = "count_correction"
	MovementReserved        MovementType = "reserved"
	MovementUnreserved      MovementType = "unreserved"
)

type StockMovement struct {
	ID             string       `gorm:"type:uuid;primaryKey" json:"id"`
	OrgID          string       `gorm:"type:uuid;index;not null" json:"org_id"`
	ProductID      string       `gorm:"type:uuid;index;not null" json:"product_id"`
	VariantID      *string      `gorm:"type:uuid;index" json:"variant_id,omitempty"`
	WarehouseID    string       `gorm:"type:uuid;index;not null" json:"warehouse_id"`
	ZoneID         *string      `gorm:"type:uuid;index" json:"zone_id,omitempty"`
	UserID         string       `gorm:"type:uuid;index" json:"user_id"`
	ReferenceID    *string      `gorm:"type:uuid;index" json:"reference_id,omitempty"`
	ReferenceType  string       `gorm:"size:50" json:"reference_type,omitempty"`
	Type           MovementType `gorm:"size:50;not null" json:"type"`
	Quantity       int          `gorm:"not null" json:"quantity"`
	UnitCostAtTime float64      `gorm:"type:decimal(15,4)" json:"unit_cost_at_time"`
	BatchNumber    string       `gorm:"size:100" json:"batch_number,omitempty"`
	LotNumber      string       `gorm:"size:100" json:"lot_number,omitempty"`
	ExpiryDate     *time.Time   `json:"expiry_date,omitempty"`
	Notes          string       `gorm:"type:text" json:"notes,omitempty"`
	Metadata       map[string]any `gorm:"type:jsonb;serializer:json" json:"metadata,omitempty"`
	CreatedAt      time.Time    `json:"created_at"`
}

func (m *StockMovement) BeforeCreate(tx *gorm.DB) error {
	if m.ID == "" {
		m.ID = NewID()
	}
	return nil
}

type SerialStatus string

const (
	SerialInStock  SerialStatus = "in_stock"
	SerialReserved SerialStatus = "reserved"
	SerialSold     SerialStatus = "sold"
	SerialDamaged  SerialStatus = "damaged"
	SerialReturned SerialStatus = "returned"
)

type SerialNumber struct {
	ID             string         `gorm:"type:uuid;primaryKey" json:"id"`
	ProductID      string         `gorm:"type:uuid;index;not null" json:"product_id"`
	WarehouseID    string         `gorm:"type:uuid;index;not null" json:"warehouse_id"`
	MovementID     *string        `gorm:"type:uuid;index" json:"movement_id,omitempty"`
	SerialNumber   string         `gorm:"size:255;uniqueIndex;not null;column:serial_number" json:"serial_number"`
	Status         SerialStatus   `gorm:"size:50;default:'in_stock'" json:"status"`
	ConditionNotes map[string]any `gorm:"type:jsonb;serializer:json" json:"condition_notes,omitempty"`
	ReceivedAt     time.Time      `json:"received_at"`
	SoldAt         *time.Time     `json:"sold_at,omitempty"`
}

func (s *SerialNumber) BeforeCreate(tx *gorm.DB) error {
	if s.ID == "" {
		s.ID = NewID()
	}
	return nil
}

type POStatus string

const (
	POStatusDraft     POStatus = "draft"
	POStatusSent      POStatus = "sent"
	POStatusPartial   POStatus = "partial"
	POStatusReceived  POStatus = "received"
	POStatusCancelled POStatus = "cancelled"
)

type PurchaseOrder struct {
	ID            string         `gorm:"type:uuid;primaryKey" json:"id"`
	OrgID         string         `gorm:"type:uuid;index;not null" json:"org_id"`
	PONumber      string         `gorm:"size:50;uniqueIndex" json:"po_number"`
	SupplierID    string         `gorm:"type:uuid;index;not null" json:"supplier_id"`
	WarehouseID   string         `gorm:"type:uuid;index;not null" json:"warehouse_id"`
	CreatedBy     string         `gorm:"type:uuid;index" json:"created_by"`
	Status        POStatus       `gorm:"size:50;default:'draft'" json:"status"`
	ExpectedDate  *time.Time     `json:"expected_date,omitempty"`
	ReceivedDate  *time.Time     `json:"received_date,omitempty"`
	TotalAmount   float64        `gorm:"type:decimal(15,2);default:0" json:"total_amount"`
	TotalItems    int            `gorm:"default:0" json:"total_items"`
	ReceivedItems int            `gorm:"default:0" json:"received_items"`
	IdempotencyKey *string       `gorm:"size:64;uniqueIndex" json:"-"`
	Notes         string         `gorm:"type:text" json:"notes,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
	Items         []POItem       `gorm:"foreignKey:POID" json:"items,omitempty"`
}

func (p *PurchaseOrder) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		p.ID = NewID()
	}
	return nil
}

type POItem struct {
	ID          string    `gorm:"type:uuid;primaryKey" json:"id"`
	POID        string    `gorm:"type:uuid;index;not null" json:"po_id"`
	ProductID   string    `gorm:"type:uuid;index;not null" json:"product_id"`
	VariantID   *string   `gorm:"type:uuid;index" json:"variant_id,omitempty"`
	Quantity    int       `gorm:"not null" json:"quantity"`
	ReceivedQty int       `gorm:"default:0" json:"received_qty"`
	UnitCost    float64   `gorm:"type:decimal(15,4)" json:"unit_cost"`
	BatchNumber string    `gorm:"size:100" json:"batch_number,omitempty"`
	ExpiryDate  *time.Time `json:"expiry_date,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (i *POItem) BeforeCreate(tx *gorm.DB) error {
	if i.ID == "" {
		i.ID = NewID()
	}
	return nil
}

type TransferStatus string

const (
	TransferStatusDraft     TransferStatus = "draft"
	TransferStatusInTransit TransferStatus = "in_transit"
	TransferStatusPartial   TransferStatus = "partial"
	TransferStatusCompleted TransferStatus = "completed"
	TransferStatusCancelled TransferStatus = "cancelled"
)

type StockTransfer struct {
	ID              string         `gorm:"type:uuid;primaryKey" json:"id"`
	OrgID           string         `gorm:"type:uuid;index;not null" json:"org_id"`
	TransferNumber  string         `gorm:"size:50;uniqueIndex" json:"transfer_number"`
	FromWarehouseID string         `gorm:"type:uuid;index;not null" json:"from_warehouse_id"`
	ToWarehouseID   string         `gorm:"type:uuid;index;not null" json:"to_warehouse_id"`
	InitiatedBy     string         `gorm:"type:uuid;index" json:"initiated_by"`
	Status          TransferStatus `gorm:"size:50;default:'draft'" json:"status"`
	ShippedAt       *time.Time     `json:"shipped_at,omitempty"`
	ReceivedAt      *time.Time     `json:"received_at,omitempty"`
	IdempotencyKey  *string        `gorm:"size:64;uniqueIndex" json:"-"`
	Notes           string         `gorm:"type:text" json:"notes,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
	Items           []TransferItem `gorm:"foreignKey:TransferID" json:"items,omitempty"`
}

func (t *StockTransfer) BeforeCreate(tx *gorm.DB) error {
	if t.ID == "" {
		t.ID = NewID()
	}
	return nil
}

type TransferItem struct {
	ID           string    `gorm:"type:uuid;primaryKey" json:"id"`
	TransferID   string    `gorm:"type:uuid;index;not null" json:"transfer_id"`
	ProductID    string    `gorm:"type:uuid;index;not null" json:"product_id"`
	VariantID    *string   `gorm:"type:uuid;index" json:"variant_id,omitempty"`
	QtyRequested int       `gorm:"not null" json:"qty_requested"`
	QtyShipped   int       `gorm:"default:0" json:"qty_shipped"`
	QtyReceived  int       `gorm:"default:0" json:"qty_received"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (i *TransferItem) BeforeCreate(tx *gorm.DB) error {
	if i.ID == "" {
		i.ID = NewID()
	}
	return nil
}

type AdjustmentStatus string

const (
	AdjustmentStatusPending  AdjustmentStatus = "pending"
	AdjustmentStatusApproved AdjustmentStatus = "approved"
	AdjustmentStatusRejected AdjustmentStatus = "rejected"
)

type StockAdjustment struct {
	ID            string           `gorm:"type:uuid;primaryKey" json:"id"`
	OrgID         string           `gorm:"type:uuid;index;not null" json:"org_id"`
	ProductID     string           `gorm:"type:uuid;index;not null" json:"product_id"`
	VariantID     *string          `gorm:"type:uuid;index" json:"variant_id,omitempty"`
	WarehouseID   string           `gorm:"type:uuid;index;not null" json:"warehouse_id"`
	ZoneID        *string          `gorm:"type:uuid;index" json:"zone_id,omitempty"`
	Reason        string           `gorm:"size:50;not null" json:"reason"`
	OldQuantity   int              `json:"old_quantity"`
	NewQuantity   int              `gorm:"not null" json:"new_quantity"`
	QuantityDelta int              `json:"quantity_delta"`
	Status        AdjustmentStatus `gorm:"size:50;default:'pending'" json:"status"`
	RequestedBy   string           `gorm:"type:uuid;index" json:"requested_by"`
	ReviewedBy    *string          `gorm:"type:uuid;index" json:"reviewed_by,omitempty"`
	ReviewedAt    *time.Time       `json:"reviewed_at,omitempty"`
	Notes         string           `gorm:"type:text" json:"notes,omitempty"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`
	DeletedAt     gorm.DeletedAt   `gorm:"index" json:"-"`
}

func (a *StockAdjustment) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = NewID()
	}
	return nil
}

// --- Advanced features ---

type AuditLog struct {
	ID         string         `gorm:"type:uuid;primaryKey" json:"id"`
	OrgID      string         `gorm:"type:uuid;index;not null" json:"org_id"`
	UserID     string         `gorm:"type:uuid;index" json:"user_id"`
	EntityType string         `gorm:"size:100;not null" json:"entity_type"`
	EntityID   string         `gorm:"type:uuid;index" json:"entity_id"`
	Action     string         `gorm:"size:50;not null" json:"action"`
	OldValues  map[string]any `gorm:"type:jsonb;serializer:json" json:"old_values,omitempty"`
	NewValues  map[string]any `gorm:"type:jsonb;serializer:json" json:"new_values,omitempty"`
	Diff       map[string]any `gorm:"type:jsonb;serializer:json" json:"diff,omitempty"`
	IPAddress  string         `gorm:"size:50" json:"ip_address,omitempty"`
	UserAgent  string         `gorm:"size:500" json:"user_agent,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
}

func (a *AuditLog) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = NewID()
	}
	return nil
}

type AlertRule struct {
	ID              string    `gorm:"type:uuid;primaryKey" json:"id"`
	OrgID           string    `gorm:"type:uuid;index;not null" json:"org_id"`
	ProductID       *string   `gorm:"type:uuid;index" json:"product_id,omitempty"`
	WarehouseID     *string   `gorm:"type:uuid;index" json:"warehouse_id,omitempty"`
	AlertType       string    `gorm:"size:50;not null" json:"alert_type"`
	Threshold       int       `json:"threshold"`
	IsActive        bool      `gorm:"default:true" json:"is_active"`
	NotifyEmail     bool      `gorm:"default:false" json:"notify_email"`
	NotifyWebhook   bool      `gorm:"default:false" json:"notify_webhook"`
	NotifyUserIDs   []string  `gorm:"type:jsonb;serializer:json" json:"notify_user_ids,omitempty"`
	LastTriggeredAt *time.Time `json:"last_triggered_at,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (r *AlertRule) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = NewID()
	}
	return nil
}

type Notification struct {
	ID         string    `gorm:"type:uuid;primaryKey" json:"id"`
	OrgID      string    `gorm:"type:uuid;index;not null" json:"org_id"`
	UserID     string    `gorm:"type:uuid;index;not null" json:"user_id"`
	Type       string    `gorm:"size:50;not null" json:"type"`
	Channel    string    `gorm:"size:50;default:'in_app'" json:"channel"`
	Title      string    `gorm:"size:255;not null" json:"title"`
	Message    string    `gorm:"type:text" json:"message"`
	Payload    map[string]any `gorm:"type:jsonb;serializer:json" json:"payload,omitempty"`
	EntityType string    `gorm:"size:100" json:"entity_type,omitempty"`
	EntityID   *string   `gorm:"type:uuid;index" json:"entity_id,omitempty"`
	IsRead     bool      `gorm:"default:false;index" json:"is_read"`
	SentAt     time.Time `json:"sent_at"`
	ReadAt     *time.Time `json:"read_at,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

func (n *Notification) BeforeCreate(tx *gorm.DB) error {
	if n.ID == "" {
		n.ID = NewID()
	}
	if n.SentAt.IsZero() {
		n.SentAt = time.Now()
	}
	return nil
}

type IntegrationPlatform string

const (
	PlatformShopify     IntegrationPlatform = "shopify"
	PlatformTokopedia   IntegrationPlatform = "tokopedia"
	PlatformLazada      IntegrationPlatform = "lazada"
	PlatformWooCommerce IntegrationPlatform = "woocommerce"
)

type IntegrationStatus string

const (
	IntegrationActive       IntegrationStatus = "active"
	IntegrationPaused       IntegrationStatus = "paused"
	IntegrationError        IntegrationStatus = "error"
	IntegrationDisconnected IntegrationStatus = "disconnected"
)

type Integration struct {
	ID            string              `gorm:"type:uuid;primaryKey" json:"id"`
	OrgID         string              `gorm:"type:uuid;index;not null" json:"org_id"`
	Platform      IntegrationPlatform `gorm:"size:50;not null" json:"platform"`
	Status        IntegrationStatus   `gorm:"size:50;default:'disconnected'" json:"status"`
	Credentials   map[string]any      `gorm:"type:jsonb;serializer:json" json:"-"`
	FieldMappings map[string]any      `gorm:"type:jsonb;serializer:json" json:"field_mappings,omitempty"`
	LastSyncedAt  *time.Time          `json:"last_synced_at,omitempty"`
	CreatedAt     time.Time           `json:"created_at"`
	UpdatedAt     time.Time           `json:"updated_at"`
	DeletedAt     gorm.DeletedAt      `gorm:"index" json:"-"`
}

func (i *Integration) BeforeCreate(tx *gorm.DB) error {
	if i.ID == "" {
		i.ID = NewID()
	}
	return nil
}

// AllTables lists every model type for use by AutoMigrate.
// Order matters where foreign-key constraints exist; we let GORM resolve.
func AllTables() []any {
	return []any{
		&Organization{},
		&User{},
		&RefreshToken{},
		&Warehouse{},
		&WarehouseZone{},
		&Category{},
		&Product{},
		&ProductVariant{},
		&BundleComponent{},
		&Supplier{},
		&Inventory{},
		&StockMovement{},
		&SerialNumber{},
		&PurchaseOrder{},
		&POItem{},
		&StockTransfer{},
		&TransferItem{},
		&StockAdjustment{},
		&AuditLog{},
		&AlertRule{},
		&Notification{},
		&Integration{},
	}
}

// Compile-time check that we don't accidentally use fmt without an import.
var _ = fmt.Sprintf
