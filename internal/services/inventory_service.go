//go:build wip
// +build wip

package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"promptory-backend/internal/errors"
	"promptory-backend/internal/models"
	"promptory-backend/internal/repository"
)

// InventoryService handles core business logic for inventory movements
type InventoryService struct {
	db                *sql.DB
	inventoryRepo     *repository.InventoryRepository
	stockMovementRepo *repository.StockMovementRepository
	productRepo       *repository.ProductRepository
	serialNumberRepo  *repository.SerialNumberRepository
	auditLogRepo      *repository.AuditLogRepository
	alertService      *AlertService
	redisClient       RedisClient
}

// RedisClient interface for cache operations
type RedisClient interface {
	Del(ctx context.Context, keys ...string) error
	Publish(ctx context.Context, channel string, message interface{}) error
}

// NewInventoryService creates a new inventory service
func NewInventoryService(
	db *sql.DB,
	inventoryRepo *repository.InventoryRepository,
	stockMovementRepo *repository.StockMovementRepository,
	productRepo *repository.ProductRepository,
	serialNumberRepo *repository.SerialNumberRepository,
	auditLogRepo *repository.AuditLogRepository,
	alertService *AlertService,
	redisClient RedisClient,
) *InventoryService {
	return &InventoryService{
		db:                db,
		inventoryRepo:     inventoryRepo,
		stockMovementRepo: stockMovementRepo,
		productRepo:       productRepo,
		serialNumberRepo:  serialNumberRepo,
		auditLogRepo:      auditLogRepo,
		alertService:      alertService,
		redisClient:       redisClient,
	}
}

// StockMovementInput represents input for a stock movement
type StockMovementInput struct {
	OrgID         uint
	ProductID     uint
	WarehouseID   uint
	ZoneID        *uint
	Type          models.MovementType
	Quantity      int
	ReferenceType string
	ReferenceID   *uint
	Notes         string
	UserID        uint
	SerialNumbers []string
}

// TransferInput represents input for a transfer
type TransferInput struct {
	OrgID             uint
	ProductID         uint
	TransferID        uint
	SourceWarehouseID uint
	DestWarehouseID   uint
	Quantity          int
	UserID            uint
}

// ProcessStockIn handles purchase order receipt
func (s *InventoryService) ProcessStockIn(ctx context.Context, input StockMovementInput) error {
	inv, err := s.inventoryRepo.GetByProductAndWarehouse(ctx, input.OrgID, input.ProductID, input.WarehouseID)
	if err != nil {
		if repository.IsNotFound(err) {
			inv, err = s.inventoryRepo.CreateOrGetInventory(ctx, input.OrgID, input.ProductID, input.WarehouseID)
			if err != nil {
				return fmt.Errorf("failed to create inventory: %w", err)
			}
		} else {
			return fmt.Errorf("failed to get inventory: %w", err)
		}
	}

	oldQty := inv.QuantityOnHand

	if _, err := s.inventoryRepo.UpdateQuantity(ctx, input.OrgID, input.ProductID, input.WarehouseID, input.Quantity); err != nil {
		return fmt.Errorf("failed to update inventory: %w", err)
	}

	movement := &models.StockMovement{
		OrgID:         input.OrgID,
		ProductID:     input.ProductID,
		WarehouseID:   input.WarehouseID,
		ZoneID:        input.ZoneID,
		Type:          input.Type,
		Quantity:      input.Quantity,
		ReferenceType: input.ReferenceType,
		ReferenceID:   input.ReferenceID,
		Notes:         input.Notes,
		UserID:        input.UserID,
	}

	if err := s.stockMovementRepo.Create(ctx, movement); err != nil {
		return fmt.Errorf("failed to create stock movement: %w", err)
	}

	s.writeAuditLog(ctx, input.OrgID, input.ProductID, input.WarehouseID, input.UserID, oldQty, oldQty+input.Quantity, input.Type)
	s.invalidateCache(ctx, input.OrgID, input.ProductID, input.WarehouseID)
	s.alertService.CheckAlertRules(ctx, input.OrgID, input.ProductID, input.WarehouseID)

	return nil
}

// ProcessStockOut handles sales/usage
func (s *InventoryService) ProcessStockOut(ctx context.Context, input StockMovementInput) error {
	inv, err := s.inventoryRepo.GetByProductAndWarehouse(ctx, input.OrgID, input.ProductID, input.WarehouseID)
	if err != nil {
		return errors.NewNotFoundError("inventory")
	}

	oldQty := inv.QuantityOnHand

	newQty, err := s.inventoryRepo.UpdateQuantity(ctx, input.OrgID, input.ProductID, input.WarehouseID, -input.Quantity)
	if err != nil {
		return errors.NewDomainError("INSUFFICIENT_STOCK", fmt.Sprintf(
			"insufficient stock: available=%d, requested=%d", inv.QuantityOnHand, input.Quantity,
		))
	}

	movement := &models.StockMovement{
		OrgID:         input.OrgID,
		ProductID:     input.ProductID,
		WarehouseID:   input.WarehouseID,
		ZoneID:        input.ZoneID,
		Type:          input.Type,
		Quantity:      input.Quantity,
		ReferenceType: input.ReferenceType,
		ReferenceID:   input.ReferenceID,
		Notes:         input.Notes,
		UserID:        input.UserID,
	}

	if err := s.stockMovementRepo.Create(ctx, movement); err != nil {
		return fmt.Errorf("failed to create stock movement: %w", err)
	}

	s.writeAuditLog(ctx, input.OrgID, input.ProductID, input.WarehouseID, input.UserID, oldQty, newQty.QuantityOnHand, input.Type)
	s.invalidateCache(ctx, input.OrgID, input.ProductID, input.WarehouseID)
	s.alertService.CheckAlertRules(ctx, input.OrgID, input.ProductID, input.WarehouseID)

	return nil
}

// ProcessTransfer handles inter-warehouse transfer
func (s *InventoryService) ProcessTransfer(ctx context.Context, transfer TransferInput) error {
	if _, err := s.inventoryRepo.UpdateQuantity(ctx, transfer.OrgID, transfer.ProductID, transfer.SourceWarehouseID, -transfer.Quantity); err != nil {
		return fmt.Errorf("failed to deduct source inventory: %w", err)
	}

	sourceMovement := &models.StockMovement{
		OrgID:         transfer.OrgID,
		ProductID:     transfer.ProductID,
		WarehouseID:   transfer.SourceWarehouseID,
		Type:          models.MovementTransferOut,
		Quantity:      transfer.Quantity,
		ReferenceType: "transfer",
		ReferenceID:   &transfer.TransferID,
		UserID:        transfer.UserID,
	}
	if err := s.stockMovementRepo.Create(ctx, sourceMovement); err != nil {
		return fmt.Errorf("failed to create transfer_out movement: %w", err)
	}

	_, err := s.inventoryRepo.CreateOrGetInventory(ctx, transfer.OrgID, transfer.ProductID, transfer.DestWarehouseID)
	if err != nil {
		return fmt.Errorf("failed to get/create dest inventory: %w", err)
	}

	if _, err := s.inventoryRepo.UpdateQuantity(ctx, transfer.OrgID, transfer.ProductID, transfer.DestWarehouseID, transfer.Quantity); err != nil {
		return fmt.Errorf("failed to add dest inventory: %w", err)
	}

	destMovement := &models.StockMovement{
		OrgID:         transfer.OrgID,
		ProductID:     transfer.ProductID,
		WarehouseID:   transfer.DestWarehouseID,
		Type:          models.MovementTransferIn,
		Quantity:      transfer.Quantity,
		ReferenceType: "transfer",
		ReferenceID:   &transfer.TransferID,
		UserID:        transfer.UserID,
	}
	if err := s.stockMovementRepo.Create(ctx, destMovement); err != nil {
		return fmt.Errorf("failed to create transfer_in movement: %w", err)
	}

	s.invalidateCache(ctx, transfer.OrgID, transfer.ProductID, transfer.SourceWarehouseID)
	s.invalidateCache(ctx, transfer.OrgID, transfer.ProductID, transfer.DestWarehouseID)

	return nil
}

// ProcessAdjustment handles manual adjustments
func (s *InventoryService) ProcessAdjustment(ctx context.Context, input StockMovementInput) error {
	inv, err := s.inventoryRepo.GetByProductAndWarehouse(ctx, input.OrgID, input.ProductID, input.WarehouseID)
	if err != nil {
		if repository.IsNotFound(err) {
			inv, err = s.inventoryRepo.CreateOrGetInventory(ctx, input.OrgID, input.ProductID, input.WarehouseID)
			if err != nil {
				return fmt.Errorf("failed to create inventory: %w", err)
			}
		} else {
			return fmt.Errorf("failed to get inventory: %w", err)
		}
	}

	oldQty := inv.QuantityOnHand

	newInv, err := s.inventoryRepo.UpdateQuantity(ctx, input.OrgID, input.ProductID, input.WarehouseID, input.Quantity)
	if err != nil {
		return fmt.Errorf("failed to update inventory: %w", err)
	}

	movement := &models.StockMovement{
		OrgID:         input.OrgID,
		ProductID:     input.ProductID,
		WarehouseID:   input.WarehouseID,
		ZoneID:        input.ZoneID,
		Type:          models.MovementAdjustment,
		Quantity:      input.Quantity,
		ReferenceType: input.ReferenceType,
		ReferenceID:   input.ReferenceID,
		Notes:         input.Notes,
		UserID:        input.UserID,
	}

	if err := s.stockMovementRepo.Create(ctx, movement); err != nil {
		return fmt.Errorf("failed to create stock movement: %w", err)
	}

	s.writeAuditLog(ctx, input.OrgID, input.ProductID, input.WarehouseID, input.UserID, oldQty, newInv.QuantityOnHand, models.MovementAdjustment)
	s.invalidateCache(ctx, input.OrgID, input.ProductID, input.WarehouseID)
	s.alertService.CheckAlertRules(ctx, input.OrgID, input.ProductID, input.WarehouseID)

	return nil
}

// writeAuditLog creates an immutable audit log entry
func (s *InventoryService) writeAuditLog(ctx context.Context, orgID, productID, warehouseID, userID uint, oldQty, newQty int, movementType models.MovementType) {
	auditLog := &models.AuditLog{
		OrgID:      orgID,
		EntityType: "inventory",
		EntityID:   productID,
		Action:     "update",
		UserID:     userID,
		OldValues: map[string]interface{}{
			"quantity_on_hand": oldQty,
		},
		NewValues: map[string]interface{}{
			"quantity_on_hand": newQty,
		},
		Diff: map[string]interface{}{
			"quantity_on_hand": map[string]interface{}{
				"old": oldQty,
				"new": newQty,
			},
		},
	}

	s.auditLogRepo.Create(ctx, auditLog)
}

// invalidateCache removes inventory cache from Redis
func (s *InventoryService) invalidateCache(ctx context.Context, orgID, productID, warehouseID uint) {
	if s.redisClient == nil {
		return
	}
	cacheKey := fmt.Sprintf("inventory:%d:%d:%d", orgID, productID, warehouseID)
	s.redisClient.Del(ctx, cacheKey)
}

// ReserveStock reserves inventory for an order
func (s *InventoryService) ReserveStock(ctx context.Context, orgID, productID, warehouseID, userID uint, qty int) error {
	if err := s.inventoryRepo.ReserveQuantity(ctx, orgID, productID, warehouseID, qty); err != nil {
		return err
	}

	movement := &models.StockMovement{
		OrgID:         orgID,
		ProductID:     productID,
		WarehouseID:   warehouseID,
		Type:          models.MovementReserved,
		Quantity:      qty,
		ReferenceType: "order",
		UserID:        userID,
	}

	return s.stockMovementRepo.Create(ctx, movement)
}

// UnreserveStock releases reserved inventory
func (s *InventoryService) UnreserveStock(ctx context.Context, orgID, productID, warehouseID, userID uint, qty int) error {
	if err := s.inventoryRepo.UnreserveQuantity(ctx, orgID, productID, warehouseID, qty); err != nil {
		return err
	}

	movement := &models.StockMovement{
		OrgID:         orgID,
		ProductID:     productID,
		WarehouseID:   warehouseID,
		Type:          models.MovementUnreserved,
		Quantity:      qty,
		ReferenceType: "order",
		UserID:        userID,
	}

	return s.stockMovementRepo.Create(ctx, movement)
}

func mustMarshal(v interface{}) []byte {
	b, _ := json.Marshal(v)
	return b
}