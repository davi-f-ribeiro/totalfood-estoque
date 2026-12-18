package eventos

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"estoque/internal/eventos/dados"
	"estoque/internal/eventos/dominio"
)

type ProducaoReq struct {
	OperationID string                  `json:"operation_id"`
	EventID     int64                   `json:"event_id"`
	SKUID       int64                   `json:"sku_id"`
	Storage     dominio.Storage         `json:"storage"`
	ProducedAt  time.Time               `json:"produced_at"`
	ChillEnd    *time.Time              `json:"chill_end_at,omitempty"`
	CookTemp    *float64                `json:"cook_end_temp_c,omitempty"`
	WeightMode  dominio.PesoModo        `json:"weight_mode"`
	Portions    []dominio.PorcaoEntrada `json:"portions"`
	Groups      []dominio.GrupoEntrada  `json:"groups"`
}
type LabelFunc func(context.Context, *sql.Tx, int64, int64) error

// Caller supplies the authenticated actor, canonical request hash and transaction.
// Gate 01: production always records zero unit cost; no recipe dependency.
func Produzir(ctx context.Context, tx *sql.Tx, stock Estoque, enqueue LabelFunc, r ProducaoReq, hash string, actor int64, now time.Time) (dados.Resultado, error) {
	var out dados.Resultado
	if actor <= 0 || r.EventID <= 0 || r.SKUID <= 0 || len(r.OperationID) == 0 || len(r.OperationID) > 120 || strings.Contains(r.OperationID, ":") || hash == "" || enqueue == nil {
		return out, errors.New("Dados de produção inválidos.")
	}
	op := "eventos:" + r.OperationID
	out, replay, err := dados.LockReplay(ctx, tx, op, hash, actor)
	if err != nil || replay {
		return out, err
	}
	p, err := dados.ProdutoProducao(ctx, tx, r.EventID, r.SKUID)
	if errors.Is(err, sql.ErrNoRows) {
		return out, errors.New("Confira o evento aberto, o produto de evento em UN e a Câmara Eventos VR.")
	}
	if err != nil {
		return out, err
	}
	if r.ProducedAt.IsZero() {
		r.ProducedAt = now
	}
	if r.ProducedAt.After(now) || r.ChillEnd != nil && (r.ChillEnd.Before(r.ProducedAt) || r.ChillEnd.After(now)) {
		return out, errors.New("Confira as datas de produção e resfriamento.")
	}
	expires, days, err := dominio.Validade(r.ProducedAt, r.Storage, p.Prazos)
	if err != nil {
		return out, err
	}
	units, weights, warnings, err := dominio.PrepararPorcoes(r.Portions, r.Groups, r.WeightMode, p.Tare, p.Standard)
	if err != nil {
		return out, err
	}
	m, l, err := stock.Entrada(ctx, tx, EntradaReq{SKUID: r.SKUID, WarehouseID: p.WarehouseID, ActorID: actor, Units: units, UnitCost: "0", OperationID: op, Hash: hash, ProducedAt: r.ProducedAt, ExpiresOn: expires})
	if err != nil {
		return out, err
	}
	out = dados.Resultado{MovementID: m, LotID: l, Warnings: warnings, PortionIDs: make([]int64, len(r.Portions))}
	groups := make([]int64, len(r.Groups))
	for i, g := range r.Groups {
		groups[i], err = dados.Grupo(ctx, tx, g, p.Tare, actor)
		if err != nil {
			return out, err
		}
	}
	rows := make([]dados.PorcaoNova, len(r.Portions))
	for i, portion := range r.Portions {
		var group *int64
		if weights[i].Group >= 0 {
			group = &groups[weights[i].Group]
		}
		rows[i] = dados.PorcaoNova{EventID: r.EventID, LotID: l, MovementID: m, SKUID: r.SKUID, WarehouseID: p.WarehouseID, ActorID: actor, Position: i + 1, Total: len(rows), Days: days, Units: portion.Units, Weight: weights[i].NetWeightG, Mode: r.WeightMode, GroupID: group, Storage: r.Storage, ProducedAt: r.ProducedAt, ExpiresOn: expires, ChillEnd: r.ChillEnd, CookTemp: r.CookTemp}
		out.PortionIDs[i], err = dados.InserirPorcao(ctx, tx, rows[i])
		if err != nil {
			return out, err
		}
	}
	for i, id := range out.PortionIDs {
		if err = dados.HistoricoProducao(ctx, tx, out, rows[i], id, op); err != nil {
			return out, err
		}
		if err = enqueue(ctx, tx, id, actor); err != nil {
			return out, fmt.Errorf("etiqueta da porção: %w", err)
		}
	}
	if err = dados.Invariante(ctx, tx, l); err != nil {
		return out, err
	}
	return out, nil
}
