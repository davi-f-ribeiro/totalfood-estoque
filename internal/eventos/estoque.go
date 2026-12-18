// Package eventos defines the transaction boundary with the canonical stock engine.
package eventos

import (
	"context"
	"database/sql"
	"time"
)

type EntradaReq struct {
	SKUID, WarehouseID, ActorID        int64
	Units, UnitCost, OperationID, Hash string
	ProducedAt, ExpiresOn              time.Time
}
type MovimentoReq struct {
	LotID, SKUID, WarehouseID, DestinationID, ActorID int64
	Units, OperationID, Hash, Reason                  string
	ProductionDate                                    time.Time
}
type Estoque interface {
	Entrada(context.Context, *sql.Tx, EntradaReq) (movimento, lote int64, err error)
	Transferir(context.Context, *sql.Tx, MovimentoReq) (movimento, novoLote int64, err error)
	SaidaNoLote(context.Context, *sql.Tx, MovimentoReq) (movimento int64, err error)
	BloquearLote(context.Context, *sql.Tx, int64) error
}
