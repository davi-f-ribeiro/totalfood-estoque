package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode"
)

type printJob struct {
	ID         int64  `json:"id"`
	PortionID  *int64 `json:"packed_portion_id,omitempty"`
	CrateID    *int64 `json:"crate_id,omitempty"` // nil para etiqueta de teste
	Revision   int    `json:"revision"`
	ZPL        string `json:"zpl"`
	ClaimToken string `json:"claim_token,omitempty"`
	Status     string `json:"status"`
}

func printerText(s string, max int) string {
	replacements := strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i", "ó", "o", "ô", "o", "õ", "o", "ú", "u", "ç", "c", "Á", "A", "À", "A", "Â", "A", "Ã", "A", "É", "E", "Ê", "E", "Í", "I", "Ó", "O", "Ô", "O", "Õ", "O", "Ú", "U", "Ç", "C")
	s = replacements.Replace(s)
	var b strings.Builder
	for _, r := range s {
		if r == '^' || r == '~' || r == '\\' || r < 32 || unicode.IsControl(r) {
			continue
		}
		if r > 126 {
			continue
		}
		b.WriteRune(r)
		if b.Len() >= max {
			break
		}
	}
	return b.String()
}

// crateZPL follows the existing 60x60mm TotalFood label visual identity.
// LOGODP.GRF is provisioned in Zebra volatile memory by the ESP32 firmware.
func crateZPL(c crateRow) string {
	name := printerText(strings.ToUpper(c.Product), 44)
	doc := printerText(c.Document, 20)
	if doc == "" {
		doc = "NAO INFORMADO"
	}
	code := printerText(c.Code, 32)
	received := printerText(c.Received, 20)
	return fmt.Sprintf(`^XA
^CI28
^PW480
^LL480
^LH0,0
^FX Logo TotalFood centralizado como no modelo Despacho.
^FO160,10^XGR:LOGODP.GRF,1,1^FS
^FO16,84^GB448,3,3^FS
^FO16,94^A0N,28,23^FB448,2,3,L,0^FD%s^FS
^FO16,154^A0N,23,19^FDCAIXA %d/%d^FS
^FO16,183^A0N,24,20^FD%s^FS
^FO16,214^A0N,23,19^FDPESO LIQ.:^FS
^FO16,242^A0N,28,24^FD%s KG^FS
^FO16,276^A0N,19,17^FDENTRADA: %s^FS
^FO16,299^A0N,19,17^FDLOTE: TF-%d^FS
^FO16,322^A0N,19,17^FDNF: %s^FS
^FO315,157^BQN,2,4^FDLA,%s^FS
^FO16,346^GB448,3,3^FS
^FX Rodape institucional TotalFood.
^FO16,354^A0N,21,19^FDTOTAL FOOD ALIMENTOS^FS
^FO16,379^A0N,18,16^FDCNPJ: 17.053.741/0001-33^FS
^FO16,402^A0N,18,16^FDRUA MARIO GUEDES, 50^FS
^FO16,425^A0N,18,16^FDCEP 60811-012 - FORTALEZA, CE^FS
^FO16,451^A0N,15,13^FDREV %d^FS
^PQ1
^XZ
`, name, c.Position, c.Total, code, strings.ReplaceAll(c.Weight, ".", ","), received, c.OriginLotID, doc, code, c.Revision)
}

func enqueueCrateLabel(ctx context.Context, tx *sql.Tx, crateID, actorID int64) error {
	c, err := getCrate(ctx, tx, crateID, false)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE print_jobs SET status='CANCELLED',last_error='Substituída por etiqueta mais recente'
  WHERE crate_id=$1 AND status='PENDING'`, crateID); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO print_jobs(crate_id,revision,zpl,created_by) VALUES($1,$2,$3,$4)
  ON CONFLICT (crate_id,revision) DO NOTHING`, crateID, c.Revision, crateZPL(c), actorID)
	return err
}
func (a *app) registerPrintHandlers(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/print/devices", a.requireAuth("warehouses", "write", a.handlePrintPair))
	mux.HandleFunc("GET /api/print/devices", a.requireAuth("warehouses", "write", a.handlePrintDevices))
	mux.HandleFunc("POST /api/print/devices/{id}/revoke", a.requireAuth("warehouses", "write", a.handlePrintRevoke))
	mux.HandleFunc("POST /api/print/devices/{id}/test", a.requireAuth("warehouses", "write", a.handlePrintTest))
	mux.HandleFunc("GET /api/print/jobs", a.requireAuth("movement_entry", "write", a.handlePrintJobs))
	mux.HandleFunc("POST /api/print/jobs/{id}/retry", a.requireAuth("movement_entry", "write", a.handlePrintRetry))
	mux.HandleFunc("POST /api/print/jobs/claim", a.requirePrinter(a.handlePrintClaim))
	mux.HandleFunc("POST /api/print/jobs/{id}/ack", a.requirePrinter(a.handlePrintAck))
	mux.HandleFunc("POST /api/print/jobs/{id}/fail", a.requirePrinter(a.handlePrintFail))
	mux.HandleFunc("POST /api/print/jobs/{id}/uncertain", a.requirePrinter(a.handlePrintUncertain))
}

type printerCtxKey struct{}

func (a *app) requirePrinter(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if token == "" || len(token) > 256 || token == r.Header.Get("Authorization") {
			writeJSONError(w, 401, "Impressora não autorizada.")
			return
		}
		var id int64
		err := a.db.QueryRowContext(r.Context(), `SELECT id FROM print_devices WHERE token_hash=$1 AND active=true`, hashToken(token)).Scan(&id)
		// 401 is final for the ESP32: it discards a pending confirmation. A database
		// failure must stay retryable, so it never answers 401.
		if errors.Is(err, sql.ErrNoRows) {
			writeJSONError(w, 401, "Impressora não autorizada.")
			return
		}
		if err != nil {
			log.Printf("printer auth lookup failed: %v", err)
			writeJSONError(w, 503, "Fila indisponível.")
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), printerCtxKey{}, id)))
	}
}
func printerID(ctx context.Context) int64 { id, _ := ctx.Value(printerCtxKey{}).(int64); return id }
func (a *app) handlePrintPair(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if len(req.Name) < 3 || len(req.Name) > 60 {
		writeJSONError(w, 400, "Informe um nome de 3 a 60 caracteres.")
		return
	}
	token, err := newToken()
	if err != nil {
		writeJSONError(w, 500, "Não foi possível gerar credenciais.")
		return
	}
	var id int64
	err = a.db.QueryRowContext(r.Context(), `INSERT INTO print_devices(name,token_hash) VALUES($1,$2) RETURNING id`, req.Name, hashToken(token)).Scan(&id)
	if err != nil {
		writeJSONError(w, 409, "Já existe uma impressora com esse nome ou não foi possível cadastrar.")
		return
	}
	writeJSON(w, 201, map[string]any{"id": id, "name": req.Name, "token": token})
}

// expireStalePrintClaims marca como incerta toda reserva vencida. Uma etiqueta
// que perdeu a confirmação não é reenviada às cegas: o operador decide.
// Roda ao buscar a fila e também ao listar a fila, as impressoras e ao criar
// teste, porque no Render gratuito não há processo em segundo plano: sem isso,
// uma reserva vencida ficava "reservada" até alguma impressora buscar a fila.
func expireStalePrintClaims(ctx context.Context, db interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}) error {
	_, err := db.ExecContext(ctx, `UPDATE print_jobs SET status='UNCERTAIN',
  last_error='Tempo de confirmação esgotado' WHERE status='CLAIMED' AND claim_expires_at<now()`)
	return err
}

func (a *app) handlePrintDevices(w http.ResponseWriter, r *http.Request) {
	if err := expireStalePrintClaims(r.Context(), a.db); err != nil {
		log.Printf("printer list expire failed: %v", err)
	}
	// last_test_* mostra o último teste de cada impressora, para a tela de
	// Administração dizer se a etiqueta chegou ao USB.
	rows, err := a.db.QueryContext(r.Context(), `SELECT d.id,d.name,d.active,t.status,
  to_char(t.created_at AT TIME ZONE 'America/Fortaleza','DD/MM/YYYY HH24:MI'),
  to_char(d.last_seen_at AT TIME ZONE 'America/Fortaleza','DD/MM/YYYY HH24:MI')
FROM print_devices d
LEFT JOIN LATERAL (SELECT status,created_at FROM print_jobs
  WHERE device_id=d.id AND crate_id IS NULL AND packed_portion_id IS NULL ORDER BY id DESC LIMIT 1) t ON true
ORDER BY d.id`)
	if err != nil {
		log.Printf("printer list failed: %v", err)
		writeJSONError(w, 500, "Falha ao consultar impressoras.")
		return
	}
	defer rows.Close()
	var devices = []map[string]any{}
	for rows.Next() {
		var id int64
		var name string
		var active bool
		var testStatus, testAt, seenAt sql.NullString
		if err = rows.Scan(&id, &name, &active, &testStatus, &testAt, &seenAt); err != nil {
			log.Printf("printer list scan failed: %v", err)
			writeJSONError(w, 500, "Falha ao consultar impressoras.")
			return
		}
		d := map[string]any{"id": id, "name": name, "active": active}
		if testStatus.Valid {
			d["last_test_status"], d["last_test_at"] = testStatus.String, testAt.String
		}
		if seenAt.Valid {
			d["last_seen_at"] = seenAt.String
		}
		devices = append(devices, d)
	}
	writeJSON(w, 200, map[string]any{"devices": devices})
}
func (a *app) handlePrintJobs(w http.ResponseWriter, r *http.Request) {
	if err := expireStalePrintClaims(r.Context(), a.db); err != nil {
		log.Printf("print queue expire failed: %v", err)
	}
	rows, err := a.db.QueryContext(r.Context(), `SELECT j.id,j.crate_id,j.packed_portion_id,j.revision,j.status,COALESCE(c.box_position,p.position),COALESCE(c.box_total,p.position_total),
   i.name,COALESCE(j.last_error,'') FROM print_jobs j LEFT JOIN stock_crates c ON c.id=j.crate_id LEFT JOIN packed_portions p ON p.id=j.packed_portion_id LEFT JOIN product_skus s ON s.id=COALESCE(c.sku_id,p.sku_id)
   LEFT JOIN inventory_items i ON i.id=s.item_id WHERE c.id IS NOT NULL OR p.id IS NOT NULL ORDER BY j.id DESC LIMIT 100`)
	if err != nil {
		writeJSONError(w, 500, "Falha ao consultar fila.")
		return
	}
	defer rows.Close()
	jobs := []map[string]any{}
	for rows.Next() {
		var id int64
		var cid, pid sql.NullInt64
		var rev, pos, total int
		var status, product, reason string
		if err = rows.Scan(&id, &cid, &pid, &rev, &status, &pos, &total, &product, &reason); err != nil {
			writeJSONError(w, 500, "Falha ao consultar fila.")
			return
		}
		job := map[string]any{"id": id, "revision": rev, "status": status, "reason": reason, "product": product, "position": pos, "total": total}
		if cid.Valid {
			job["crate_id"] = cid.Int64
			job["crate_code"] = crateCode(cid.Int64)
		}
		if pid.Valid {
			job["packed_portion_id"] = pid.Int64
			job["portion_code"] = portionCode(pid.Int64)
		}
		jobs = append(jobs, job)
	}
	writeJSON(w, 200, map[string]any{"jobs": jobs})
}
func (a *app) handlePrintClaim(w http.ResponseWriter, r *http.Request) {
	id := printerID(r.Context())
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeJSONError(w, 503, "Fila indisponível.")
		return
	}
	defer tx.Rollback()
	// Visto por último a cada busca, com ou sem etiqueta na fila: é o sinal de
	// que o ESP alcança o servidor. Trava a impressora antes das etiquetas, na
	// mesma ordem do teste e da revogação, para não haver impasse entre elas.
	if _, err = tx.ExecContext(r.Context(), `UPDATE print_devices SET last_seen_at=now() WHERE id=$1`, id); err != nil {
		writeJSONError(w, 503, "Fila indisponível.")
		return
	}
	if err = expireStalePrintClaims(r.Context(), tx); err != nil {
		writeJSONError(w, 503, "Fila indisponível.")
		return
	}
	token, err := newToken()
	if err != nil {
		writeJSONError(w, 503, "Fila indisponível.")
		return
	}
	var job printJob
	var crateID, portionID sql.NullInt64
	err = tx.QueryRowContext(r.Context(), `WITH next_job AS (
   SELECT id FROM print_jobs WHERE status='PENDING' AND (device_id IS NULL OR device_id=$1)
   ORDER BY id FOR UPDATE SKIP LOCKED LIMIT 1
  )
  UPDATE print_jobs j SET status='CLAIMED',device_id=$1,claim_token_hash=$2,claimed_at=now(),
    claim_expires_at=now()+interval '5 minutes'
  FROM next_job n WHERE j.id=n.id RETURNING j.id,j.crate_id,j.packed_portion_id,j.revision,j.zpl,j.status`, id, hashToken(token)).
		Scan(&job.ID, &crateID, &portionID, &job.Revision, &job.ZPL, &job.Status)
	if portionID.Valid {
		job.PortionID = &portionID.Int64
	}
	if crateID.Valid {
		job.CrateID = &crateID.Int64
	}
	if errors.Is(err, sql.ErrNoRows) {
		if err = tx.Commit(); err != nil {
			writeJSONError(w, 503, "Fila indisponível.")
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err != nil {
		log.Printf("printer claim db error: %v", err)
		writeJSONError(w, 503, "Fila indisponível.")
		return
	}
	if err = tx.Commit(); err != nil {
		writeJSONError(w, 503, "Fila indisponível.")
		return
	}
	if r.URL.Query().Get("format") == "zpl" {
		w.Header().Set("Content-Type", "application/vnd.zebra-zpl")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Print-Job-ID", strconv.FormatInt(job.ID, 10))
		w.Header().Set("X-Print-Claim", token)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(job.ZPL))
		return
	}
	job.ClaimToken = token
	writeJSON(w, 200, job)
}

type printAckInput struct {
	ClaimToken string `json:"claim_token"`
	Error      string `json:"error,omitempty"`
}

func (a *app) handlePrintAck(w http.ResponseWriter, r *http.Request) {
	a.completePrintJob(w, r, "SENT")
}
func (a *app) handlePrintFail(w http.ResponseWriter, r *http.Request) {
	a.completePrintJob(w, r, "FAILED")
}
func (a *app) handlePrintUncertain(w http.ResponseWriter, r *http.Request) {
	a.completePrintJob(w, r, "UNCERTAIN")
}
func (a *app) completePrintJob(w http.ResponseWriter, r *http.Request, status string) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSONError(w, 400, "Trabalho inválido.")
		return
	}
	var req printAckInput
	if !decodeJSON(w, r, &req) {
		return
	}
	if len(req.ClaimToken) < 32 || len(req.ClaimToken) > 256 || len(req.Error) > 500 {
		writeJSONError(w, 400, "Confirmação inválida.")
		return
	}
	// An expired lease may still receive an authenticated confirmation.
	// Manual retry clears the old token and prevents an old ACK overriding a new claim.
	var updated string
	err = a.db.QueryRowContext(r.Context(), `UPDATE print_jobs SET
    status=$1,
    sent_at=CASE WHEN $1='SENT' THEN now() ELSE NULL END,
    last_error=CASE
      WHEN $1='FAILED' THEN COALESCE(NULLIF($5,''),'Falha informada pelo ESP32')
      WHEN $1='UNCERTAIN' THEN COALESCE(NULLIF($5,''),'Envio USB sem confirmação')
      ELSE NULL END
    WHERE id=$2 AND device_id=$3 AND claim_token_hash=$4
      AND (status IN ('CLAIMED','UNCERTAIN') OR status=$1)
    RETURNING status`, status, id, printerID(r.Context()), hashToken(req.ClaimToken), req.Error).Scan(&updated)
	if errors.Is(err, sql.ErrNoRows) {
		writeJSONError(w, 409, "Trabalho não reservado por esta impressora ou já encerrado.")
		return
	}
	if err != nil {
		writeJSONError(w, 503, "Não foi possível confirmar o trabalho.")
		return
	}
	writeJSON(w, 200, map[string]any{"id": id, "status": updated})
}
func (a *app) handlePrintRetry(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSONError(w, 400, "Trabalho inválido.")
		return
	}
	result, err := a.db.ExecContext(r.Context(), `UPDATE print_jobs SET status='PENDING',claim_token_hash=NULL,claimed_at=NULL,claim_expires_at=NULL,last_error=NULL
  WHERE id=$1 AND status IN ('UNCERTAIN','FAILED') AND revision=COALESCE((SELECT revision FROM stock_crates WHERE id=crate_id),(SELECT revision FROM packed_portions WHERE id=packed_portion_id AND status IN ('NA_CAMARA','EM_EVENTO')))`, id)
	if err != nil {
		writeJSONError(w, 500, "Falha ao reenfileirar.")
		return
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		writeJSONError(w, 409, "Só é possível reenviar um trabalho com falha ou confirmação incerta, ainda atual.")
		return
	}
	writeJSON(w, 200, map[string]any{"id": id, "status": "PENDING"})
}

func (a *app) handlePrintRevoke(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSONError(w, 400, "Impressora inválida.")
		return
	}
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeJSONError(w, 500, "Não foi possível revogar a impressora.")
		return
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(r.Context(), `UPDATE print_devices SET active=false WHERE id=$1`, id)
	if err != nil {
		log.Printf("printer revoke failed: %v", err)
		writeJSONError(w, 500, "Não foi possível revogar a impressora.")
		return
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		writeJSONError(w, 404, "Impressora não encontrada.")
		return
	}
	// Um teste que ainda não saiu não tem mais quem o imprima.
	if _, err = tx.ExecContext(r.Context(), `UPDATE print_jobs SET status='CANCELLED',last_error='Impressora revogada'
  WHERE device_id=$1 AND crate_id IS NULL AND packed_portion_id IS NULL AND status='PENDING'`, id); err != nil {
		log.Printf("printer revoke test cancel failed: %v", err)
		writeJSONError(w, 500, "Não foi possível revogar a impressora.")
		return
	}
	if err = tx.Commit(); err != nil {
		writeJSONError(w, 500, "Não foi possível revogar a impressora.")
		return
	}
	writeJSON(w, 200, map[string]any{"id": id, "status": "revoked"})
}

// testLabelZPL is a 60x60 mm label that exercises the same path as a crate
// label: the TotalFood logo from Zebra memory, text and a QR code.
func testLabelZPL(printer, when string, jobID int64) string {
	name := printerText(strings.ToUpper(printer), 44)
	stamp := printerText(when, 20)
	return fmt.Sprintf(`^XA
^CI28
^PW480
^LL480
^LH0,0
^FO160,10^XGR:LOGODP.GRF,1,1^FS
^FO16,84^GB448,3,3^FS
^FO16,100^A0N,40,34^FDETIQUETA DE TESTE^FS
^FO16,154^A0N,24,20^FB448,2,3,L,0^FD%s^FS
^FO16,214^A0N,22,19^FDFILA TOTALFOOD OK^FS
^FO16,244^A0N,22,19^FDGERADA EM %s^FS
^FO16,274^A0N,22,19^FDTRABALHO %d^FS
^FO315,300^BQN,2,4^FDLA,TESTE-%d^FS
^FO16,346^GB448,3,3^FS
^FO16,354^A0N,21,19^FDTOTAL FOOD ALIMENTOS^FS
^FO16,451^A0N,15,13^FDNAO USAR EM CAIXA^FS
^PQ1
^XZ
`, name, stamp, jobID, jobID)
}

// handlePrintTest queues one test label for a specific printer. A test for the
// same printer that has not finished yet blocks another one, so a repeated tap
// or a lost response never prints twice.
func (a *app) handlePrintTest(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSONError(w, 400, "Impressora inválida.")
		return
	}
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeJSONError(w, 503, "Fila indisponível.")
		return
	}
	defer tx.Rollback()
	var name, when string
	var active bool
	err = tx.QueryRowContext(r.Context(), `SELECT name,active,to_char(now() AT TIME ZONE 'America/Fortaleza','DD/MM/YYYY HH24:MI')
  FROM print_devices WHERE id=$1 FOR UPDATE`, id).Scan(&name, &active, &when)
	if errors.Is(err, sql.ErrNoRows) {
		writeJSONError(w, 404, "Impressora não encontrada.")
		return
	}
	if err != nil {
		log.Printf("printer test lookup failed: %v", err)
		writeJSONError(w, 503, "Fila indisponível.")
		return
	}
	if !active {
		writeJSONError(w, 409, "Impressora revogada. Crie um acesso novo para testar.")
		return
	}
	if err = expireStalePrintClaims(r.Context(), tx); err != nil {
		log.Printf("printer test expire failed: %v", err)
		writeJSONError(w, 503, "Fila indisponível.")
		return
	}
	var waiting bool
	if err = tx.QueryRowContext(r.Context(), `SELECT EXISTS (SELECT 1 FROM print_jobs WHERE device_id=$1 AND crate_id IS NULL AND packed_portion_id IS NULL
  AND status IN ('PENDING','CLAIMED'))`, id).Scan(&waiting); err != nil {
		log.Printf("printer test pending check failed: %v", err)
		writeJSONError(w, 503, "Fila indisponível.")
		return
	}
	if waiting {
		writeJSONError(w, 409, "Já há uma etiqueta de teste aguardando esta impressora. No ESP32, toque em Buscar e imprimir etiquetas.")
		return
	}
	var jobID int64
	if err = tx.QueryRowContext(r.Context(), `INSERT INTO print_jobs(crate_id,revision,device_id,zpl,created_by)
  VALUES(NULL,1,$1,'^XA^XZ',$2) RETURNING id`, id, userFromContext(r.Context()).ID).Scan(&jobID); err != nil {
		log.Printf("printer test insert failed: %v", err)
		writeJSONError(w, 503, "Fila indisponível.")
		return
	}
	if _, err = tx.ExecContext(r.Context(), `UPDATE print_jobs SET zpl=$2 WHERE id=$1`, jobID, testLabelZPL(name, when, jobID)); err != nil {
		log.Printf("printer test label failed: %v", err)
		writeJSONError(w, 503, "Fila indisponível.")
		return
	}
	if err = tx.Commit(); err != nil {
		writeJSONError(w, 503, "Fila indisponível.")
		return
	}
	writeJSON(w, 201, map[string]any{"id": jobID, "device_id": id, "status": "PENDING"})
}
