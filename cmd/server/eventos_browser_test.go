package main

import (
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
)

func TestEventosBrowser(t *testing.T) {
	if os.Getenv("VR_BROWSER") != "1" {
		t.Skip("set VR_BROWSER=1 with Playwright installed")
	}
	a, _, _, _ := newStockTestApp(t)
	actor := crateTestUser(t, a.db)
	var item int64
	if err := a.db.QueryRow("WITH c AS (INSERT INTO categories(name) VALUES('Eventos VR') RETURNING id) INSERT INTO inventory_items(name,category_id,unit_code) SELECT 'Mini pizza',id,'UN' FROM c RETURNING id").Scan(&item); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"INSERT INTO warehouses(name) VALUES('Câmara Eventos VR'),('Eventos VR — no evento')", fmt.Sprintf("INSERT INTO product_skus(item_id,brand_id,content_quantity,active) VALUES(%d,0,1,true)", item)} {
		if _, err := a.db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	tok, err := newToken()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.db.Exec("INSERT INTO sessions(user_id,token_hash,csrf_token_hash,expires_at) VALUES($1,$2,$3,now()+interval '1 hour')", actor, hashToken(tok), hashToken(csrfForSession(tok))); err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(newHTTPServer("", a).Handler)
	defer s.Close()
	cmd := exec.Command("node", "../../scripts/eventos-browser.cjs", s.URL, tok, fmt.Sprint(item))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	var sku, wh int64
	if err := a.db.QueryRow("SELECT id FROM product_skus WHERE item_id=$1", item).Scan(&sku); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Câmara Eventos VR", "Eventos VR — no evento"} {
		if err := a.db.QueryRow("SELECT id FROM warehouses WHERE name=$1", name).Scan(&wh); err != nil {
			t.Fatal(err)
		}
		assertStock(t, a, sku, wh, "0.000", "0")
	}
	var n int
	if err := a.db.QueryRow("SELECT count(*) FROM events WHERE status='ENCERRADO'").Scan(&n); err != nil || n != 1 {
		t.Fatal("encerramento", n, err)
	}
	if err := a.db.QueryRow("SELECT count(*) FROM print_jobs WHERE packed_portion_id IS NOT NULL AND status='PENDING'").Scan(&n); err != nil || n != 0 {
		t.Fatal("etiquetas pendentes", n, err)
	}
}
