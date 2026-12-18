package main

import (
	"context"
	"database/sql"
	"errors"

	"estoque/internal/eventos"
	"estoque/internal/eventos/dominio"
)

var errPortionTrackedStock = errors.New("stock is tracked by packed portions")

type eventosStockAdapter struct{}

var _ eventos.Estoque = eventosStockAdapter{}

func (eventosStockAdapter) Entrada(ctx context.Context, tx *sql.Tx, r eventos.EntradaReq) (int64, int64, error) {
	if r.ProducedAt.IsZero() || r.ExpiresOn.IsZero() || r.ExpiresOn.Before(dominio.Data(r.ProducedAt)) {
		return 0, 0, errValidation
	}
	req := movementRequest{SKUID: r.SKUID, WarehouseID: r.WarehouseID, UserID: r.ActorID, Quantity: r.Units, UnitCost: r.UnitCost, OperationID: r.OperationID, Notes: "Produção Eventos VR"}
	res, err := createEntryTx(ctx, tx, req, r.Hash)
	if err != nil {
		return 0, 0, err
	}
	var lot int64
	err = tx.QueryRowContext(ctx, `UPDATE stock_lots SET manufactured_at=$2::date,expires_at=$3::date
 WHERE id=(SELECT l.id FROM stock_lots l JOIN movement_lines ml ON ml.id=l.source_movement_line_id WHERE ml.movement_id=$1 AND ml.direction='IN')
 RETURNING id`, res.MovementID, dominio.Data(r.ProducedAt).Format("2006-01-02"), r.ExpiresOn.Format("2006-01-02")).Scan(&lot)
	return res.MovementID, lot, err
}
func (eventosStockAdapter) Transferir(ctx context.Context, tx *sql.Tx, r eventos.MovimentoReq) (int64, int64, error) {
	if r.LotID <= 0 {
		return 0, 0, errValidation
	}
	req := movementRequest{SKUID: r.SKUID, FromWarehouseID: r.WarehouseID, ToWarehouseID: r.DestinationID, UserID: r.ActorID, Quantity: r.Units, OperationID: r.OperationID, Notes: r.Reason, TargetLotID: r.LotID}
	res, err := createTransferTx(ctx, tx, req, r.Hash)
	if err != nil {
		return 0, 0, err
	}
	var lot int64
	err = tx.QueryRowContext(ctx, `SELECT l.id FROM stock_lots l JOIN movement_lines ml ON ml.id=l.source_movement_line_id WHERE ml.movement_id=$1 AND ml.direction='IN' AND l.source_lot_id=$2`, res.MovementID, r.LotID).Scan(&lot)
	return res.MovementID, lot, err
}
func (eventosStockAdapter) SaidaNoLote(ctx context.Context, tx *sql.Tx, r eventos.MovimentoReq) (int64, error) {
	if r.LotID <= 0 || r.ProductionDate.IsZero() {
		return 0, errValidation
	}
	req := movementRequest{SKUID: r.SKUID, WarehouseID: r.WarehouseID, UserID: r.ActorID, Quantity: r.Units, OperationID: r.OperationID, Notes: r.Reason, TargetLotID: r.LotID, ProductionDate: dominio.Data(r.ProductionDate).Format("2006-01-02")}
	res, err := createExitTx(ctx, tx, req, r.Hash)
	return res.MovementID, err
}
func (eventosStockAdapter) BloquearLote(ctx context.Context, tx *sql.Tx, lot int64) error {
	var id int64
	return tx.QueryRowContext(ctx, `SELECT id FROM stock_lots WHERE id=$1 FOR UPDATE`, lot).Scan(&id)
}
