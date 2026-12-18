package dados

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"estoque/internal/eventos/dominio"
)

type Produto struct {
	Nome        string
	Evento      string
	WarehouseID int64
	Tare        int
	Standard    *int
	Prazos      dominio.Prazos
}

func ProdutoProducao(ctx context.Context, tx *sql.Tx, eventID, skuID int64) (Produto, error) {
	var p Produto
	err := tx.QueryRowContext(ctx, `SELECT i.name,e.name,w.id,ep.tare_g,ep.standard_net_weight_g,
 COALESCE(ep.shelf_life_chilled_days,0),COALESCE(ep.shelf_life_frozen_days,0),COALESCE(ep.shelf_life_thawed_days,0)
 FROM events e CROSS JOIN product_skus s JOIN inventory_items i ON i.id=s.item_id
 JOIN event_products ep ON ep.item_id=i.id JOIN categories c ON c.id=i.category_id
 CROSS JOIN warehouses w
 WHERE e.id=$1 AND e.status='PLANEJADO' AND s.id=$2 AND s.active AND i.active
 AND i.unit_code='UN' AND c.name='Eventos VR' AND w.name='Câmara Eventos VR' AND w.active
 FOR SHARE OF e,ep,s,i,w`, eventID, skuID).Scan(&p.Nome, &p.Evento, &p.WarehouseID, &p.Tare, &p.Standard, &p.Prazos.Refrigerado, &p.Prazos.Congelado, &p.Prazos.Descongelado)
	return p, err
}

type Resultado struct {
	MovementID int64    `json:"movement_id"`
	LotID      int64    `json:"lot_id"`
	PortionIDs []int64  `json:"portion_ids"`
	Warnings   []string `json:"warnings"`
}

var ErrConflict = errors.New("Identificador de operação já utilizado com dados diferentes.")

// Serialize retries before the lookup; the existing movement holds the request hash.
func LockReplay(ctx context.Context, tx *sql.Tx, op, hash string, actor int64) (Resultado, bool, error) {
	var r Resultado
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, "eventos:"+op); err != nil {
		return r, false, err
	}
	var batchUsed bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM event_operation_replays WHERE operation_id=$1)", op).Scan(&batchUsed); err != nil {
		return r, false, err
	}
	if batchUsed {
		return r, false, ErrConflict
	}
	var oldHash string
	var oldActor sql.NullInt64
	err := tx.QueryRowContext(ctx, `SELECT id,request_hash,user_id FROM movements WHERE operation_id=$1`, op).Scan(&r.MovementID, &oldHash, &oldActor)
	if errors.Is(err, sql.ErrNoRows) {
		return r, false, nil
	}
	if err != nil {
		return r, false, err
	}
	if oldHash != hash || !oldActor.Valid || oldActor.Int64 != actor {
		return r, false, ErrConflict
	}
	// Original response is kept on the first historical production event.
	var raw []byte
	err = tx.QueryRowContext(ctx, `SELECT reason FROM packed_portion_events WHERE operation_id=$1 AND event_type='PRODUZIDA'`, op+":1").Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return r, false, ErrConflict
	}
	if err != nil {
		return r, false, err
	}
	err = json.Unmarshal(raw, &r)
	return r, true, err
}
func Grupo(ctx context.Context, tx *sql.Tx, g dominio.GrupoEntrada, tara int, actor int64) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx, `INSERT INTO event_weighing_groups(gross_total_g,package_count,tare_each_g,actor_id) VALUES($1,$2,$3,$4) RETURNING id`, g.GrossTotalG, g.PackageCount, tara, actor).Scan(&id)
	return id, err
}

type PorcaoNova struct {
	EventID, LotID, MovementID, SKUID, WarehouseID, ActorID int64
	Position, Total, Days                                   int
	Units                                                   string
	Weight                                                  *int
	Mode                                                    dominio.PesoModo
	GroupID                                                 *int64
	Storage                                                 dominio.Storage
	ProducedAt, ExpiresOn                                   time.Time
	ChillEnd                                                *time.Time
	CookTemp                                                *float64
}

func InserirPorcao(ctx context.Context, tx *sql.Tx, p PorcaoNova) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx, `INSERT INTO packed_portions(event_id,stock_lot_id,origin_lot_id,entry_movement_id,sku_id,warehouse_id,position,position_total,units,net_weight_g,weight_mode,weighing_group_id,storage,produced_at,shelf_life_days_used,expires_on,chill_end_at,cook_end_temp_c)
 VALUES($1,$2,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15::date,$16,$17) RETURNING id`, p.EventID, p.LotID, p.MovementID, p.SKUID, p.WarehouseID, p.Position, p.Total, p.Units, p.Weight, p.Mode, p.GroupID, p.Storage, p.ProducedAt, p.Days, p.ExpiresOn.Format("2006-01-02"), p.ChillEnd, p.CookTemp).Scan(&id)
	return id, err
}
func HistoricoProducao(ctx context.Context, tx *sql.Tx, r Resultado, p PorcaoNova, id int64, op string) error {
	var snapshot any
	if p.Position == 1 {
		b, e := json.Marshal(r)
		if e != nil {
			return e
		}
		snapshot = string(b)
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO packed_portion_events(packed_portion_id,operation_id,event_type,movement_id,next_warehouse_id,next_expires_on,actor_id,reason) VALUES($1,$2,'PRODUZIDA',$3,$4,$5::date,$6,$7)`, id, fmt.Sprintf("%s:%d", op, p.Position), p.MovementID, p.WarehouseID, p.ExpiresOn.Format("2006-01-02"), p.ActorID, snapshot)
	return err
}
func Invariante(ctx context.Context, tx *sql.Tx, lot int64) error {
	var ok bool
	err := tx.QueryRowContext(ctx, `SELECT l.initial_quantity-COALESCE((SELECT sum(quantity) FROM stock_lot_allocations WHERE stock_lot_id=l.id),0)=COALESCE((SELECT sum(units) FROM packed_portions WHERE stock_lot_id=l.id AND status IN ('NA_CAMARA','EM_EVENTO')),0) FROM stock_lots l WHERE l.id=$1`, lot).Scan(&ok)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("invariante de estoque de porções violada")
	}
	return nil
}
