package eventos

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"estoque/internal/eventos/dados"
	"estoque/internal/eventos/dominio"
)

type OperacaoReq struct {
	EventID         int64    `json:"event_id,omitempty"`
	OperationID     string   `json:"operation_id"`
	Codes           []string `json:"codes"`
	SealedNotHeated bool     `json:"sealed_not_heated"`
	Reason          string   `json:"reason"`
}
type ResultadoLeitura struct {
	Code    string `json:"code"`
	OK      bool   `json:"ok"`
	Message string `json:"message,omitempty"`
}
type recusa string

func (e recusa) Error() string { return string(e) }
func Operar(ctx context.Context, tx *sql.Tx, stock Estoque, label LabelFunc, r OperacaoReq, action dominio.Operacao, hash string, actor int64, now time.Time) ([]ResultadoLeitura, error) {
	if actor <= 0 || r.OperationID == "" || len(r.OperationID) > 120 || strings.Contains(r.OperationID, ":") || len(r.Codes) == 0 || len(r.Codes) > 100 {
		return nil, recusa("Confira os códigos e a operação.")
	}
	op := "eventos:" + r.OperationID
	// One namespace for all event operations, including production.
	if _, e := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtext($1))", "eventos:"+op); e != nil {
		return nil, e
	}
	var oldHash, raw string
	var oldActor int64
	e := tx.QueryRowContext(ctx, "SELECT request_hash,actor_id,result::text FROM event_operation_replays WHERE operation_id=$1", op).Scan(&oldHash, &oldActor, &raw)
	if e == nil {
		if oldHash != hash || oldActor != actor {
			return nil, dados.ErrConflict
		}
		var out []ResultadoLeitura
		e = json.Unmarshal([]byte(raw), &out)
		return out, e
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return nil, e
	}
	var used bool
	if e = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM movements WHERE operation_id=$1)", op).Scan(&used); e != nil {
		return nil, e
	}
	if used {
		return nil, dados.ErrConflict
	}
	// Serialize portion operations in one order, including batches that overlap.
	if _, e = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtext('eventos:portion-operations'))"); e != nil {
		return nil, e
	}
	result := make([]ResultadoLeitura, 0, len(r.Codes))
	for i, code := range r.Codes {
		x := ResultadoLeitura{Code: code}
		id, err := strconv.ParseInt(strings.TrimPrefix(code, "PE-"), 10, 64)
		if err != nil || id <= 0 || !strings.HasPrefix(code, "PE-") {
			x.Message = "Código de porção inválido."
			result = append(result, x)
			continue
		}
		x.Code = fmt.Sprintf("PE-%06d", id)
		err = operarUma(ctx, tx, stock, label, id, r, action, fmt.Sprintf("%s:%d", op, i+1), hash, actor, now)
		if err != nil {
			var refusal recusa
			if !errors.As(err, &refusal) {
				return nil, err
			}
			x.Message = err.Error()
		} else {
			x.OK = true
		}
		result = append(result, x)
	}
	b, e := json.Marshal(result)
	if e != nil {
		return nil, e
	}
	_, e = tx.ExecContext(ctx, "INSERT INTO event_operation_replays(operation_id,request_hash,actor_id,result) VALUES($1,$2,$3,$4::jsonb)", op, hash, actor, string(b))
	return result, e
}
func operarUma(ctx context.Context, tx *sql.Tx, stock Estoque, label LabelFunc, id int64, r OperacaoReq, action dominio.Operacao, op, hash string, actor int64, now time.Time) error {
	var p dominio.Porcao
	var prazos dominio.Prazos
	var lot, sku, wh, eventID int64
	var units, expiry string
	var service time.Time
	e := tx.QueryRowContext(ctx, `SELECT p.event_id,p.status,p.storage,p.produced_at,p.thawed_at,p.expires_on::text,p.shelf_life_days_used,p.stock_lot_id,p.sku_id,p.warehouse_id,p.units::text,e.service_starts_at,COALESCE(ep.shelf_life_thawed_days,0)
 FROM packed_portions p JOIN events e ON e.id=p.event_id JOIN product_skus s ON s.id=p.sku_id JOIN event_products ep ON ep.item_id=s.item_id WHERE p.id=$1 FOR UPDATE OF p`, id).Scan(&eventID, &p.Status, &p.Storage, &p.ProducedAt, &p.ThawedAt, &expiry, &p.ShelfLifeDaysUsed, &lot, &sku, &wh, &units, &service, &prazos.Descongelado)
	if errors.Is(e, sql.ErrNoRows) {
		return recusa("Porção não encontrada.")
	}
	if e != nil {
		return e
	}
	if r.EventID != 0 && eventID != r.EventID {
		return recusa("Porção de outro evento.")
	}
	loc, e := time.LoadLocation("America/Fortaleza")
	if e != nil {
		return e
	}
	p.ExpiresOn, e = time.ParseInLocation("2006-01-02", expiry, loc)
	if e != nil {
		return e
	}
	next, e := dominio.Transicao(p, dominio.Acao{Operacao: action, Agora: now, Servico: service, LacradaNaoAquecida: r.SealedNotHeated, Motivo: r.Reason}, prazos)
	if e != nil {
		return recusa(e.Error())
	}
	dest, newLot := wh, lot
	var movement *int64
	if action == dominio.Levar || action == dominio.Retornar {
		name := "Eventos VR — no evento"
		if action == dominio.Retornar {
			name = "Câmara Eventos VR"
		}
		e = tx.QueryRowContext(ctx, "SELECT id FROM warehouses WHERE name=$1 AND active", name).Scan(&dest)
		if errors.Is(e, sql.ErrNoRows) {
			return recusa("Depósito de eventos não cadastrado ou inativo.")
		}
		if e != nil {
			return e
		}
		m, l, e := stock.Transferir(ctx, tx, MovimentoReq{LotID: lot, SKUID: sku, WarehouseID: wh, DestinationID: dest, ActorID: actor, Units: units, OperationID: op, Hash: hash, Reason: string(action)})
		if e != nil {
			return e
		}
		movement = &m
		newLot = l
	} else if action == dominio.Servir || action == dominio.Descartar {
		m, e := stock.SaidaNoLote(ctx, tx, MovimentoReq{LotID: lot, SKUID: sku, WarehouseID: wh, ActorID: actor, Units: units, OperationID: op, Hash: hash, Reason: r.Reason, ProductionDate: service})
		if e != nil {
			return e
		}
		movement = &m
	}
	revise := action == dominio.Descongelar || action == dominio.Reimprimir
	if _, e = tx.ExecContext(ctx, `UPDATE packed_portions SET status=$2,storage=$3,thawed_at=$4,shelf_life_days_used=$5,expires_on=$6::date,warehouse_id=$7,stock_lot_id=$8,revision=revision+CASE WHEN $9 THEN 1 ELSE 0 END,updated_at=now() WHERE id=$1`, id, next.Status, next.Storage, next.ThawedAt, next.ShelfLifeDaysUsed, next.ExpiresOn.Format("2006-01-02"), dest, newLot, revise); e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO packed_portion_events(packed_portion_id,operation_id,event_type,movement_id,previous_warehouse_id,next_warehouse_id,previous_expires_on,next_expires_on,reason,actor_id) VALUES($1,$2,$3,$4,$5,$6,$7::date,$8::date,NULLIF($9,''),$10)`, id, op, action, movement, wh, dest, expiry, next.ExpiresOn.Format("2006-01-02"), r.Reason, actor); e != nil {
		return e
	}
	if action == dominio.Servir || action == dominio.Descartar {
		if _, e = tx.ExecContext(ctx, "UPDATE print_jobs SET status='CANCELLED',last_error='Porção servida ou descartada' WHERE packed_portion_id=$1 AND status='PENDING'", id); e != nil {
			return e
		}
	}
	if revise {
		if e = label(ctx, tx, id, actor); e != nil {
			return e
		}
	}
	if e = dados.Invariante(ctx, tx, lot); e != nil {
		return e
	}
	if newLot != lot {
		return dados.Invariante(ctx, tx, newLot)
	}
	return nil
}
