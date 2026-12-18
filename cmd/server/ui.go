package main

import (
	"context"
	"embed"
	"html/template"
	"io/fs"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

//go:embed templates/*.html static/* static/vendor/*.js
var uiFS embed.FS

var uiTemplates = template.Must(template.ParseFS(uiFS, "templates/*.html"))

type uiData struct {
	Title              string
	User               authUser
	CSRF               string
	Page               string
	Error              string
	CanEvents          bool
	CanEventsWrite     bool
	CanStock           bool
	CanEntry           bool
	CanExit            bool
	CanTransfer        bool
	CanReports         bool
	CanCatalog         bool
	CanCatalogWrite    bool
	CanAssets          bool
	CanCosts           bool
	CanCostsWrite      bool
	CanPlanning        bool
	CanMaterialRead    bool
	CanMaterialWrite   bool
	CanMaterialFulfill bool
	CanMaterialReceive bool
	CanPlanningWrite   bool
	CanLogistics       bool
	CanLogisticsWrite  bool
	CanDispatch        bool
	CanDispatchWrite   bool
	CanDelivery        bool
	CanInventory       bool
	CanInventoryWrite  bool
	CanStockAdjustment bool
	CanAdmin           bool
	CanUserAdmin       bool
	CanProfileAdmin    bool
	CanWarehouseAdmin  bool
	CanGroupAdmin      bool
}

func (a *app) registerUIHandlers(mux *http.ServeMux) {
	staticFS, _ := fs.Sub(uiFS, "static")
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))
	mux.HandleFunc("GET /{$}", a.redirectToAuthorizedHome)
	mux.HandleFunc("GET /app", a.redirectToAuthorizedHome)
	mux.HandleFunc("GET /login", a.showLogin)
	mux.HandleFunc("POST /login", a.handleLoginForm)
	mux.HandleFunc("GET /change-password", a.showChangePassword)
	mux.HandleFunc("GET /home", a.uiPage("home", "Início", "stock", "read"))
	mux.HandleFunc("GET /eventos", a.uiPage("eventos", "Eventos", "stock", "read"))
	mux.HandleFunc("GET /eventos/cadastro", a.uiPage("eventos_cadastro", "Cadastro de eventos", "events", "read"))
	mux.HandleFunc("GET /stock", a.uiPage("stock", "Estoque", "stock", "read"))
	mux.HandleFunc("GET /reports", a.uiPage("reports", "Relatórios", "operations", "read"))
	mux.HandleFunc("GET /entry", a.uiPage("movement", "Entrada", "movement_entry", "write"))
	mux.HandleFunc("GET /exit", a.uiPage("movement", "Saída", "movement_exit", "write"))
	mux.HandleFunc("GET /transfer", a.uiPage("movement", "Transferência", "movement_transfer", "write"))
	mux.HandleFunc("GET /no-access", a.noAccess)
	mux.HandleFunc("GET /api/warehouses", a.requireAuth("stock", "read", a.handleWarehouses))
	mux.HandleFunc("GET /api/stock", a.requireAuth("stock", "read", a.handleStock))
	mux.HandleFunc("GET /api/stock/detail/{item_id}", a.requireAuth("stock", "read", a.handleStockDetail))
	mux.HandleFunc("GET /api/stock/availability", a.requireAuth("stock", "read", a.handleStockAvailability))
	mux.HandleFunc("GET /api/products/lookup", a.requireAuth("stock", "read", a.handleLookup))
}

func (a *app) showLogin(w http.ResponseWriter, r *http.Request) {
	a.render(w, "login.html", uiData{Title: "Estoque"})
}
func (a *app) noAccess(w http.ResponseWriter, r *http.Request) {
	a.render(w, "no_access.html", uiData{Title: "Sem acesso", Page: "no-access"})
}

func (a *app) showChangePassword(w http.ResponseWriter, r *http.Request) {
	u, _, err := a.authenticate(r.Context(), r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	csrf, _ := a.sessionCSRF(r.Context(), r)
	a.render(w, "change_password.html", uiData{Title: "Alterar senha", User: u, CSRF: csrf, Page: "change-password"})
}

func (a *app) handleLoginForm(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		a.render(w, "login.html", uiData{Title: "Estoque", Error: "Usuário ou senha incorretos."})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	req := loginRequest{Login: r.FormValue("login"), Password: r.FormValue("password")}
	if strings.TrimSpace(req.Login) == "" || req.Password == "" {
		a.render(w, "login.html", uiData{Title: "Estoque", Error: "Usuário ou senha incorretos."})
		return
	}
	id, ok := a.verifyPassword(r.Context(), req.Login, req.Password)
	if !ok {
		a.render(w, "login.html", uiData{Title: "Estoque", Error: "Usuário ou senha incorretos."})
		return
	}
	tok, _ := newToken()
	csrf := csrfForSession(tok)
	exp := now().Add(sessionDuration)
	_, err := a.db.ExecContext(r.Context(), `INSERT INTO sessions (user_id,token_hash,csrf_token_hash,expires_at) VALUES ($1,$2,$3,$4)`, id, hashToken(tok), hashToken(csrf), exp)
	if err != nil {
		a.render(w, "login.html", uiData{Title: "Estoque", Error: "Não foi possível entrar agora. Tente de novo."})
		return
	}
	setSessionCookie(w, tok, exp)
	http.Redirect(w, r, "/app", http.StatusSeeOther)
}

func (a *app) verifyPassword(ctx context.Context, login, pass string) (int64, bool) {
	var id int64
	var hash string
	var active bool
	err := a.db.QueryRowContext(ctx, `SELECT id,password_hash,active FROM users WHERE login=$1`, login).Scan(&id, &hash, &active)
	if err != nil || !active {
		return 0, false
	}
	return id, bcryptCompare(hash, pass)
}

func (a *app) uiPage(tmpl, title, res, act string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, _, err := a.authenticate(r.Context(), r)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if u.MustChangePassword {
			http.Redirect(w, r, "/change-password", http.StatusSeeOther)
			return
		}
		ok, err := a.hasPermission(r.Context(), u.ID, res, act)
		if err != nil || !ok {
			http.Redirect(w, r, "/no-access", http.StatusSeeOther)
			return
		}
		csrf, _ := a.sessionCSRF(r.Context(), r)
		data, err := a.uiDataForUser(r.Context(), u, csrf, tmpl, title)
		if err != nil {
			http.Error(w, "Não foi possível carregar a página.", http.StatusInternalServerError)
			return
		}
		a.render(w, tmpl+".html", data)
	}
}

func (a *app) uiDataForUser(ctx context.Context, u authUser, csrf, page, title string) (uiData, error) {
	rows, err := a.db.QueryContext(ctx, `SELECT p.resource,p.action
FROM profile_permissions pp
JOIN permissions p ON p.id=pp.permission_id
WHERE pp.profile_id=$1`, u.ProfileID)
	if err != nil {
		return uiData{}, err
	}
	defer rows.Close()
	perms := map[string]bool{}
	for rows.Next() {
		var resource, action string
		if err := rows.Scan(&resource, &action); err != nil {
			return uiData{}, err
		}
		perms[resource+"/"+action] = true
	}
	if err := rows.Err(); err != nil {
		return uiData{}, err
	}
	has := func(resource, action string) bool { return perms[resource+"/"+action] }
	canUserAdmin := has("users", "write")
	canProfileAdmin := has("profiles", "write")
	canWarehouseAdmin := has("warehouses", "write")
	return uiData{
		Title: title, User: u, CSRF: csrf, Page: page,
		CanEvents:          has("events", "read"),
		CanEventsWrite:     has("events", "write"),
		CanStock:           has("stock", "read"),
		CanEntry:           has("movement_entry", "write"),
		CanExit:            has("movement_exit", "write"),
		CanTransfer:        has("movement_transfer", "write"),
		CanReports:         has("operations", "read"),
		CanCatalog:         has("catalog", "read"),
		CanCatalogWrite:    has("catalog", "write"),
		CanAssets:          has("assets", "read"),
		CanCosts:           has("costs", "read"),
		CanCostsWrite:      has("costs", "write"),
		CanPlanning:        has("planning", "read"),
		CanMaterialRead:    has("material_requests", "read"),
		CanMaterialWrite:   has("material_requests", "write"),
		CanMaterialFulfill: has("material_fulfillment", "write"),
		CanMaterialReceive: has("material_receipts", "write"),
		CanPlanningWrite:   has("planning", "write"),
		CanLogistics:       has("logistics", "read"),
		CanLogisticsWrite:  has("logistics", "write"),
		CanDispatch:        has("dispatch", "read"),
		CanDispatchWrite:   has("dispatch", "write"),
		CanDelivery:        has("delivery", "read"),
		CanInventory:       has("inventory_validation", "read"),
		CanInventoryWrite:  has("inventory_validation", "write"),
		CanStockAdjustment: has("stock_adjustment", "write"),
		CanAdmin:           canUserAdmin || canProfileAdmin || canWarehouseAdmin,
		CanUserAdmin:       canUserAdmin,
		CanProfileAdmin:    canProfileAdmin,
		CanWarehouseAdmin:  canWarehouseAdmin,
		CanGroupAdmin:      has("catalog", "write"),
	}, nil
}

func (a *app) adminPage(w http.ResponseWriter, r *http.Request) {
	u, _, err := a.authenticate(r.Context(), r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if u.MustChangePassword {
		http.Redirect(w, r, "/change-password", http.StatusSeeOther)
		return
	}
	csrf, _ := a.sessionCSRF(r.Context(), r)
	data, err := a.uiDataForUser(r.Context(), u, csrf, "admin", "Administração")
	if err != nil {
		http.Error(w, "Não foi possível carregar a página.", http.StatusInternalServerError)
		return
	}
	if !data.CanAdmin {
		http.Redirect(w, r, "/no-access", http.StatusSeeOther)
		return
	}
	a.render(w, "admin.html", data)
}

func (a *app) redirectToAuthorizedHome(w http.ResponseWriter, r *http.Request) {
	u, _, err := a.authenticate(r.Context(), r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if u.MustChangePassword {
		http.Redirect(w, r, "/change-password", http.StatusSeeOther)
		return
	}
	data, err := a.uiDataForUser(r.Context(), u, "", "", "")
	if err != nil {
		http.Error(w, "Não foi possível carregar seus acessos.", http.StatusInternalServerError)
		return
	}
	for _, candidate := range []struct {
		allowed bool
		path    string
	}{
		{data.CanStock, "/home"},
		{data.CanEntry, "/entry"},
		{data.CanExit, "/exit"},
		{data.CanTransfer, "/transfer"},
		{data.CanReports, "/reports"},
		{data.CanCatalog, "/catalog"},
		{data.CanAssets, "/assets"},
		{data.CanCosts, "/recipes"},
		{data.CanPlanning, "/planner"},
		{data.CanMaterialRead, "/material-requests"},
		{data.CanLogistics, "/logistics"},
		{data.CanDispatch, "/dispatch"},
		{data.CanDelivery, "/driver"},
		{data.CanInventory, "/inventory"},
		{data.CanAdmin, "/admin"},
	} {
		if candidate.allowed {
			http.Redirect(w, r, candidate.path, http.StatusSeeOther)
			return
		}
	}
	http.Redirect(w, r, "/no-access", http.StatusSeeOther)
}

// sessionCSRF devolve o token CSRF que a página deve enviar. Ele é fixo por sessão
// (csrfForSession). Antes era sorteado a cada página carregada: abrir o sistema em uma
// segunda aba trocava o token no banco, e o próximo envio da primeira aba falhava com 403.
// O UPDATE só alcança sessões criadas antes desta mudança, que ainda guardam um token sorteado.
func (a *app) sessionCSRF(ctx context.Context, r *http.Request) (string, error) {
	c, _ := r.Cookie(sessionCookieName)
	if c == nil {
		return "", errAuthRequired
	}
	csrf := csrfForSession(c.Value)
	_, err := a.db.ExecContext(ctx, `UPDATE sessions SET csrf_token_hash=$1 WHERE token_hash=$2 AND csrf_token_hash<>$1 AND revoked_at IS NULL AND expires_at>now()`, hashToken(csrf), hashToken(c.Value))
	return csrf, err
}
func (a *app) render(w http.ResponseWriter, name string, data uiData) {
	setSecurityHeaders(w)
	// Página nunca fica guardada no navegador: depois de sair, Voltar não pode mostrar a tela anterior.
	w.Header().Set("Cache-Control", "no-store")
	_ = uiTemplates.ExecuteTemplate(w, name, data)
}

func (a *app) handleWarehouses(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.QueryContext(r.Context(), `SELECT id,name FROM warehouses WHERE active=true ORDER BY name`)
	if err != nil {
		writeJSONError(w, 500, "internal error")
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id int64
		var n string
		rows.Scan(&id, &n)
		out = append(out, map[string]any{"id": id, "name": n})
	}
	writeJSON(w, 200, out)
}

// Código de unidade (units.code), por exemplo KG, UN, L.
var unitCodePattern = regexp.MustCompile(`^[A-Z]{1,10}$`)

func (a *app) handleLookup(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) < 2 {
		writeJSON(w, 200, []any{})
		return
	}
	// unit=KG (opcional) filtra no banco, antes do limite de 10: a tela de
	// Caixas só aceita KG e, filtrando depois, um produto em KG podia ficar de fora.
	unit := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("unit")))
	if unit != "" && !unitCodePattern.MatchString(unit) {
		writeJSONError(w, http.StatusBadRequest, "Unidade inválida.")
		return
	}
	rows, err := a.db.QueryContext(r.Context(), `
SELECT s.id,i.name,CASE WHEN b.id=0 THEN '' ELSE b.name END,COALESCE(s.barcode,''),i.unit_code,s.content_quantity::text
FROM product_skus s
JOIN inventory_items i ON i.id=s.item_id
JOIN brands b ON b.id=s.brand_id
WHERE s.active=true AND i.active=true AND (b.active=true OR b.id=0)
  AND (s.barcode=$1 OR translate(lower(i.name), `+searchAccents+`) LIKE translate(lower($2), `+searchAccents+`) OR translate(lower(b.name), `+searchAccents+`) LIKE translate(lower($2), `+searchAccents+`)
       OR translate(lower(COALESCE(s.name,'')), `+searchAccents+`) LIKE translate(lower($2), `+searchAccents+`))
  AND ($3='' OR i.unit_code=$3)
ORDER BY i.name,b.name,s.content_quantity,s.id
LIMIT 10`, q, "%"+q+"%", unit)
	if err != nil {
		writeJSONError(w, 500, "internal error")
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id int64
		var item, brand, barcode, unit, contentQuantity string
		rows.Scan(&id, &item, &brand, &barcode, &unit, &contentQuantity)
		out = append(out, map[string]any{"sku_id": id, "item": item, "brand": brand, "barcode": barcode, "unit": unit, "content_quantity": contentQuantity})
	}
	writeJSON(w, 200, out)
}
func (a *app) handleStock(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	wh, _ := strconv.ParseInt(q.Get("warehouse_id"), 10, 64)
	if wh < 0 {
		wh = 0
	}
	offset := 0
	if raw := strings.TrimSpace(q.Get("offset")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 || n > 10_000_000 {
			writeJSONError(w, http.StatusBadRequest, "Página inválida.")
			return
		}
		offset = n
	}
	search := foldStockSearch(q.Get("q"))
	belowOnly := q.Get("below_minimum") == "1"
	var filters [2]int64
	for i, k := range []string{"group_id", "subgroup_id"} {
		if raw := q.Get(k); raw != "" {
			n, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || n <= 0 {
				writeJSONError(w, 400, "Filtro de grupo inválido.")
				return
			}
			filters[i] = n
		}
	}
	rows, err := a.db.QueryContext(r.Context(), stockRowsSQL(), wh, search, belowOnly, stockPageSize+1, offset, filters[0], filters[1])
	if err != nil {
		writeJSONError(w, 500, "internal error")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id int64
		var name, unit, min, qty, shortage string
		var below bool
		var lastAt *time.Time
		var lastDir, lastQty *string
		if err := rows.Scan(&id, &name, &unit, &min, &qty, &below, &shortage, &lastAt, &lastDir, &lastQty); err != nil {
			writeJSONError(w, 500, "internal error")
			return
		}
		// shortage: quanto falta para o mínimo. A tela mostra o valor; não calcula (guia de estilo, princípio 3).
		item := map[string]any{"item_id": id, "name": name, "unit": unit, "minimum": min, "quantity": qty, "below_minimum": below, "shortage": shortage, "last_moved_at": nil, "last_direction": nil, "last_quantity": nil}
		if lastAt != nil {
			item["last_moved_at"] = lastAt.Format(time.RFC3339)
			item["last_direction"] = *lastDir
			item["last_quantity"] = *lastQty
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		writeJSONError(w, 500, "internal error")
		return
	}
	more := len(items) > stockPageSize
	if more {
		items = items[:stockPageSize]
	}
	writeJSON(w, 200, map[string]any{"items": items, "limit": stockPageSize, "offset": offset, "more": more})
}

func bcryptCompare(hash, pass string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pass)) == nil
}
func now() time.Time { return time.Now() }

const sessionDuration = 12 * time.Hour

func setSecurityHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "same-origin")
}
