package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"estoque/internal/eventos"
)

func TestEventosStockAdapter(t *testing.T) {
	a, _, wh1, wh2 := newStockTestApp(t)
	ctx := context.Background()
	db := a.db
	actor := crateTestUser(t, db)
	var item, sku, event int64
	if err := db.QueryRow("INSERT INTO inventory_items(name,unit_code) VALUES('Pizza VR teste','UN') RETURNING id").Scan(&item); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("INSERT INTO product_skus(item_id,brand_id,content_quantity,active) VALUES($1,0,1,true) RETURNING id", item).Scan(&sku); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("INSERT INTO events(name,venue,service_starts_at) VALUES('Teste VR','Local',now()) RETURNING id").Scan(&event); err != nil {
		t.Fatal(err)
	}
	adapter := eventosStockAdapter{}
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	expiry := now.AddDate(0, 0, 3)
	run := func(fn func(*sql.Tx) error) {
		t.Helper()
		tx, e := db.BeginTx(ctx, nil)
		if e != nil {
			t.Fatal(e)
		}
		defer tx.Rollback()
		if e = fn(tx); e != nil {
			t.Fatal(e)
		}
		if e = tx.Commit(); e != nil {
			t.Fatal(e)
		}
	}
	var movement, lot, portion, newLot int64
	run(func(tx *sql.Tx) error {
		var e error
		movement, lot, e = adapter.Entrada(ctx, tx, eventos.EntradaReq{SKUID: sku, WarehouseID: wh1, ActorID: actor, Units: "10", UnitCost: "2", OperationID: "vr-entry", Hash: "vr-entry", ProducedAt: now, ExpiresOn: expiry})
		if e != nil {
			return e
		}
		return tx.QueryRowContext(ctx, `INSERT INTO packed_portions(event_id,stock_lot_id,origin_lot_id,entry_movement_id,sku_id,warehouse_id,position,position_total,units,weight_mode,storage,produced_at,shelf_life_days_used,expires_on) VALUES($1,$2,$2,$3,$4,$5,1,1,10,'SEM_PESO','REFRIGERADO',$6,3,$7::date) RETURNING id`, event, lot, movement, sku, wh1, now, expiry.Format("2006-01-02")).Scan(&portion)
	})
	invariant := func() {
		t.Helper()
		var good bool
		e := db.QueryRow(`SELECT NOT EXISTS(SELECT 1 FROM stock_lots l WHERE l.id IN ($1,$2) AND l.initial_quantity-COALESCE((SELECT sum(quantity) FROM stock_lot_allocations WHERE stock_lot_id=l.id),0)<>COALESCE((SELECT sum(units) FROM packed_portions WHERE stock_lot_id=l.id AND status IN ('NA_CAMARA','EM_EVENTO')),0))`, lot, newLot).Scan(&good)
		if e != nil || !good {
			t.Fatal("invariante", e, good)
		}
	}
	invariant()
	if _, e := a.createExit(ctx, movementRequest{OperationID: "vr-generic-out", SKUID: sku, WarehouseID: wh1, Quantity: "1"}, "vr-generic-out"); !errors.Is(e, errPortionTrackedStock) {
		t.Fatal(e)
	}
	if _, e := a.createTransfer(ctx, movementRequest{OperationID: "vr-generic-transfer", SKUID: sku, FromWarehouseID: wh1, ToWarehouseID: wh2, Quantity: "1"}, "vr-generic-transfer"); !errors.Is(e, errPortionTrackedStock) {
		t.Fatal(e)
	}
	invariant()
	run(func(tx *sql.Tx) error {
		var e error
		_, newLot, e = adapter.Transferir(ctx, tx, eventos.MovimentoReq{LotID: lot, SKUID: sku, WarehouseID: wh1, DestinationID: wh2, ActorID: actor, Units: "10", OperationID: "vr-transfer", Hash: "vr-transfer"})
		if e != nil {
			return e
		}
		_, e = tx.ExecContext(ctx, "UPDATE packed_portions SET stock_lot_id=$2,warehouse_id=$3,status='EM_EVENTO' WHERE id=$1", portion, newLot, wh2)
		return e
	})
	invariant()
	run(func(tx *sql.Tx) error {
		_, e := adapter.SaidaNoLote(ctx, tx, eventos.MovimentoReq{LotID: newLot, SKUID: sku, WarehouseID: wh2, ActorID: actor, Units: "10", OperationID: "vr-serve", Hash: "vr-serve", ProductionDate: now})
		if e != nil {
			return e
		}
		_, e = tx.ExecContext(ctx, "UPDATE packed_portions SET status='SERVIDA' WHERE id=$1", portion)
		return e
	})
	invariant()
}
