package main

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"estoque/internal/eventos"
	"estoque/internal/eventos/dados"
	"estoque/internal/eventos/dominio"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestEventosProducaoAtomic(t *testing.T) {
	a, _, _, _ := newStockTestApp(t)
	db := a.db
	ctx := context.Background()
	actor := crateTestUser(t, db)
	var cat, item, sku, ev, wh int64
	seed := func(q string, dst *int64, args ...any) {
		t.Helper()
		if e := db.QueryRow(q, args...).Scan(dst); e != nil {
			t.Fatal(e)
		}
	}
	seed("INSERT INTO categories(name) VALUES('Eventos VR') RETURNING id", &cat)
	seed("INSERT INTO inventory_items(name,category_id,unit_code) VALUES('Mini pizza', $1,'UN') RETURNING id", &item, cat)
	seed("INSERT INTO product_skus(item_id,brand_id,content_quantity,active) VALUES($1,0,1,true) RETURNING id", &sku, item)
	seed("INSERT INTO events(name,venue,service_starts_at) VALUES('Saudades teste','Local',now()) RETURNING id", &ev)
	seed("INSERT INTO warehouses(name) VALUES('Câmara Eventos VR') RETURNING id", &wh)
	if _, e := db.Exec("INSERT INTO event_products(item_id,package_type,units_per_package,tare_g,shelf_life_chilled_days) VALUES($1,'BANDEJA',3,5,3)", item); e != nil {
		t.Fatal(e)
	}
	now := time.Now()
	req := eventos.ProducaoReq{OperationID: "producao-teste", EventID: ev, SKUID: sku, Storage: dominio.Refrigerado, ProducedAt: now, WeightMode: dominio.Grupo, Portions: []dominio.PorcaoEntrada{{Units: "3"}, {Units: "2"}}, Groups: []dominio.GrupoEntrada{{GrossTotalG: 511, PackageCount: 2}}}
	run := func(r eventos.ProducaoReq, label eventos.LabelFunc) (dados.Resultado, error) {
		tx, e := db.BeginTx(ctx, nil)
		if e != nil {
			return dados.Resultado{}, e
		}
		defer tx.Rollback()
		res, e := eventos.Produzir(ctx, tx, eventosStockAdapter{}, label, r, crateHash(r), actor, now)
		if e == nil {
			e = tx.Commit()
		}
		return res, e
	}
	first, e := run(req, enqueuePortionLabel)
	if e != nil {
		t.Fatal(e)
	}
	second, e := run(req, enqueuePortionLabel)
	if e != nil || !reflect.DeepEqual(first, second) {
		t.Fatal(first, second, e)
	}
	changed := req
	changed.Portions = []dominio.PorcaoEntrada{{Units: "4"}, {Units: "2"}}
	if _, e = run(changed, enqueuePortionLabel); !errors.Is(e, dados.ErrConflict) {
		t.Fatal(e)
	}
	assertStock(t, a, sku, wh, "5.000", "0.0000")
	var n int
	if e = db.QueryRow("SELECT count(*) FROM print_jobs WHERE packed_portion_id IS NOT NULL").Scan(&n); e != nil || n != 2 {
		t.Fatal(n, e)
	}
	var zpl string
	if err := db.QueryRow("SELECT zpl FROM print_jobs WHERE packed_portion_id=$1", first.PortionIDs[0]).Scan(&zpl); err != nil {
		t.Fatal(err)
	}
	if strings.Count(zpl, "^GFA,") != 1 || !strings.Contains(zpl, eventosVRLogo) || !strings.Contains(zpl, "^FDLA,"+portionCode(first.PortionIDs[0])+"^FS") || strings.Contains(zpl, "^FDVR^FS") {
		t.Fatal("logo VR ou QR incorreto")
	}
	bitmap, err := hex.DecodeString(strings.TrimSuffix(strings.TrimPrefix(eventosVRLogo, "^GFA,1358,1358,14,"), "^FS"))
	if err != nil || len(bitmap) != 14*97 {
		t.Fatal("bitmap VR inválido", err)
	}
	req.OperationID = "rollback-teste"
	_, e = run(req, func(context.Context, *sql.Tx, int64, int64) error { return errors.New("impressao indisponivel") })
	if e == nil {
		t.Fatal("rollback esperado")
	}
	assertStock(t, a, sku, wh, "5.000", "0.0000")
}
