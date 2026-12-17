package main

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"strings"
)

// Logo VR fornecido em PNG, convertido para 112 x 97 pontos monocromáticos.
//
//go:embed eventos_vr.zpl
var eventosVRLogo string

func portionCode(id int64) string { return fmt.Sprintf("PE-%06d", id) }
func enqueuePortionLabel(ctx context.Context, tx *sql.Tx, id, actor int64) error {
	var rev, pos, total int
	var name, event, units, mode, storage, produced, expiry string
	var weight sql.NullInt64
	err := tx.QueryRowContext(ctx, `SELECT p.revision,p.position,p.position_total,i.name,e.name,p.units::text,p.weight_mode,p.storage,
 CASE WHEN p.thawed_at IS NULL THEN 'PROD '||to_char(p.produced_at AT TIME ZONE 'America/Fortaleza','DD/MM HH24:MI') ELSE 'DESC '||to_char(p.thawed_at AT TIME ZONE 'America/Fortaleza','DD/MM HH24:MI') END,
 to_char(p.expires_on,'DD/MM/YYYY'),p.net_weight_g FROM packed_portions p JOIN events e ON e.id=p.event_id JOIN product_skus s ON s.id=p.sku_id JOIN inventory_items i ON i.id=s.item_id WHERE p.id=$1`, id).Scan(&rev, &pos, &total, &name, &event, &units, &mode, &storage, &produced, &expiry, &weight)
	if err != nil {
		return err
	}
	units = strings.TrimRight(strings.TrimRight(units, "0"), ".")
	content := units + " UN"
	if weight.Valid {
		content += fmt.Sprintf(" - %d G", weight.Int64)
		if mode == "GRUPO" {
			content += " PESO MEDIO"
		}
	}
	conservation := "REFRIGERADO 0 A 4 C"
	if storage == "CONGELADO" {
		conservation = "CONGELADO -18 C"
	}

	zpl := fmt.Sprintf(`^XA
^PW480
^LL480
^FO16,8%s
^FO164,40^A0N,26,22^FD%s^FS
^FO16,112^A0N,30,24^FB448,2,3,L,0^FD%s^FS
^FO16,180^A0N,25,20^FD%s^FS
^FO16,215^A0N,20,16^FD%s^FS
^FO16,251^A0N,20,16^FD%s^FS
^FO16,287^A0N,26,21^FDVAL %s^FS
^FO16,328^A0N,18,14^FD%s^FS
^FO350,249^BQN,2,4^FDLA,%s^FS
^FO350,355^A0N,19,16^FD%d/%d^FS
^FO16,390^GB448,2,2^FS
^FO16,410^A0N,24,20^FDRESTAURANTES VR^FS
^FO16,450^A0N,16,13^FDREV %d^FS
^PQ1
^XZ`, eventosVRLogo, portionCode(id), printerText(strings.ToUpper(name), 44), printerText(content, 44), printerText(event, 34), produced, expiry, conservation, portionCode(id), pos, total, rev)
	if _, err = tx.ExecContext(ctx, `UPDATE print_jobs SET status='CANCELLED',last_error='Substituída por etiqueta mais recente' WHERE packed_portion_id=$1 AND status='PENDING'`, id); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO print_jobs(packed_portion_id,revision,zpl,created_by) VALUES($1,$2,$3,$4) ON CONFLICT(packed_portion_id,revision) DO NOTHING`, id, rev, zpl, actor)
	return err
}
