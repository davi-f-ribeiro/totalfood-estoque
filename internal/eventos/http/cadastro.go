package http

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func bad(w http.ResponseWriter, s string) { reply(w, 400, map[string]string{"error": s}) }
func readBody(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(v) != nil {
		bad(w, "Dados inválidos.")
		return false
	}
	return true
}
func idPath(w http.ResponseWriter, r *http.Request, key string) (int64, bool) {
	id, e := strconv.ParseInt(r.PathValue(key), 10, 64)
	if e != nil || id <= 0 {
		bad(w, "Identificador inválido.")
		return 0, false
	}
	return id, true
}

type eventInput struct {
	Name    string    `json:"name"`
	Venue   string    `json:"venue"`
	Service time.Time `json:"service_starts_at"`
	Guests  *int      `json:"guests"`
	Notes   string    `json:"notes"`
	Status  string    `json:"status"`
	Version int64     `json:"version"`
}
type productInput struct {
	ItemID       int64  `json:"item_id"`
	Package      string `json:"package_type"`
	Units        string `json:"units_per_package"`
	Weight       *int   `json:"standard_net_weight_g"`
	Tare         int    `json:"tare_g"`
	Chilled      *int   `json:"shelf_life_chilled_days"`
	Frozen       *int   `json:"shelf_life_frozen_days"`
	Thawed       *int   `json:"shelf_life_thawed_days"`
	Regeneration string `json:"regeneration"`
	Allergens    string `json:"allergens"`
	Version      int64  `json:"version"`
}

func jsonRows(w http.ResponseWriter, r *http.Request, db *sql.DB, query string, args ...any) {
	var b []byte
	if e := db.QueryRowContext(r.Context(), query, args...).Scan(&b); e != nil {
		reply(w, 500, map[string]string{"error": "Falha na consulta."})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(b)
}
func registrarCadastro(mux *http.ServeMux, db *sql.DB, auth Auth) {
	mux.HandleFunc("GET /api/events", auth("events", "read", func(w http.ResponseWriter, r *http.Request) {
		jsonRows(w, r, db, "SELECT COALESCE(jsonb_agg(to_jsonb(e) ORDER BY service_starts_at DESC),'[]'::jsonb) FROM events e")
	}))
	mux.HandleFunc("GET /api/events/{id}", auth("events", "read", func(w http.ResponseWriter, r *http.Request) {
		id, ok := idPath(w, r, "id")
		if !ok {
			return
		}
		jsonRows(w, r, db, "SELECT COALESCE((SELECT to_jsonb(e) FROM events e WHERE id=$1),'null'::jsonb)", id)
	}))
	for _, method := range []string{"POST", "PATCH"} {
		path := "/api/events"
		if method == "PATCH" {
			path += "/{id}"
		}
		mux.HandleFunc(method+" "+path, auth("events", "write", func(w http.ResponseWriter, r *http.Request) {
			var in eventInput
			if !readBody(w, r, &in) {
				return
			}
			in.Name = strings.TrimSpace(in.Name)
			in.Venue = strings.TrimSpace(in.Venue)
			if in.Name == "" || in.Venue == "" || in.Service.IsZero() || in.Guests != nil && *in.Guests <= 0 {
				bad(w, "Confira nome, local, data e convidados.")
				return
			}
			var id, version int64
			var e error
			if method == "POST" {
				e = db.QueryRowContext(r.Context(), "INSERT INTO events(name,venue,service_starts_at,guests,notes) VALUES($1,$2,$3,$4,$5) RETURNING id,version", in.Name, in.Venue, in.Service, in.Guests, in.Notes).Scan(&id, &version)
			} else {
				var ok bool
				id, ok = idPath(w, r, "id")
				if !ok {
					return
				}
				if in.Status != "PLANEJADO" && in.Status != "ENCERRADO" {
					bad(w, "Situação inválida.")
					return
				}
				e = db.QueryRowContext(r.Context(), "UPDATE events SET name=$2,venue=$3,service_starts_at=$4,guests=$5,notes=$6,status=$7,version=version+1 WHERE id=$1 AND version=$8 AND status='PLANEJADO' RETURNING id,version", id, in.Name, in.Venue, in.Service, in.Guests, in.Notes, in.Status, in.Version).Scan(&id, &version)
			}
			if e != nil {
				reply(w, 409, map[string]string{"error": "Nome já usado, evento encerrado ou versão desatualizada."})
				return
			}
			reply(w, 200, map[string]any{"id": id, "version": version})
		}))
	}
	mux.HandleFunc("GET /api/event-products", auth("events", "read", func(w http.ResponseWriter, r *http.Request) {
		jsonRows(w, r, db, "SELECT COALESCE(jsonb_agg(to_jsonb(p)||jsonb_build_object('name',i.name) ORDER BY i.name),'[]'::jsonb) FROM event_products p JOIN inventory_items i ON i.id=p.item_id")
	}))
	for _, method := range []string{"POST", "PATCH"} {
		path := "/api/event-products"
		if method == "PATCH" {
			path += "/{item_id}"
		}
		mux.HandleFunc(method+" "+path, auth("events", "write", func(w http.ResponseWriter, r *http.Request) {
			var p productInput
			if !readBody(w, r, &p) {
				return
			}
			if method == "PATCH" {
				var ok bool
				p.ItemID, ok = idPath(w, r, "item_id")
				if !ok {
					return
				}
			}
			var version int64
			var e error
			args := []any{p.ItemID, p.Package, p.Units, p.Weight, p.Tare, p.Chilled, p.Frozen, p.Thawed, p.Regeneration, p.Allergens}
			if method == "POST" {
				e = db.QueryRowContext(r.Context(), `INSERT INTO event_products(item_id,package_type,units_per_package,standard_net_weight_g,tare_g,shelf_life_chilled_days,shelf_life_frozen_days,shelf_life_thawed_days,regeneration,allergens)
 SELECT i.id,$2,$3::numeric,$4,$5,$6,$7,$8,$9,$10 FROM inventory_items i JOIN categories c ON c.id=i.category_id WHERE i.id=$1 AND i.unit_code='UN' AND c.name='Eventos VR' RETURNING version`, args...).Scan(&version)
			} else {
				args = append(args, p.Version)
				e = db.QueryRowContext(r.Context(), `UPDATE event_products SET package_type=$2,units_per_package=$3::numeric,standard_net_weight_g=$4,tare_g=$5,shelf_life_chilled_days=$6,shelf_life_frozen_days=$7,shelf_life_thawed_days=$8,regeneration=$9,allergens=$10,version=version+1 WHERE item_id=$1 AND version=$11 AND EXISTS(SELECT 1 FROM inventory_items i JOIN categories c ON c.id=i.category_id WHERE i.id=$1 AND i.unit_code='UN' AND c.name='Eventos VR') RETURNING version`, args...).Scan(&version)
			}
			if e != nil {
				reply(w, 409, map[string]string{"error": "Confira unidade UN, categoria Eventos VR, prazos, quantidade e versão."})
				return
			}
			reply(w, 200, map[string]any{"item_id": p.ItemID, "version": version})
		}))
	}
	// Operational choices deliberately omit any costs and do not require configuration permission.
	mux.HandleFunc("GET /api/packed-portions/options", auth("stock", "read", func(w http.ResponseWriter, r *http.Request) {
		jsonRows(w, r, db, `SELECT jsonb_build_object('events',(SELECT COALESCE(jsonb_agg(jsonb_build_object('id',id,'name',name)),'[]'::jsonb) FROM events WHERE status='PLANEJADO'),'products',(SELECT COALESCE(jsonb_agg(jsonb_build_object('sku_id',s.id,'name',i.name,'units',p.units_per_package::text)),'[]'::jsonb) FROM event_products p JOIN inventory_items i ON i.id=p.item_id JOIN product_skus s ON s.item_id=i.id WHERE s.active AND i.active))`)
	}))
	mux.HandleFunc("GET /api/packed-portions/situation", auth("stock", "read", situacao(db)))
	mux.HandleFunc("GET /api/event-products/available", auth("events", "write", func(w http.ResponseWriter, r *http.Request) {
		jsonRows(w, r, db, `SELECT coalesce(jsonb_agg(jsonb_build_object('id',i.id,'name',i.name) ORDER BY i.name),'[]'::jsonb)
 FROM inventory_items i JOIN categories c ON c.id=i.category_id
 WHERE i.active AND i.unit_code='UN' AND c.name='Eventos VR' AND NOT EXISTS(SELECT 1 FROM event_products ep WHERE ep.item_id=i.id)`)
	}))
	const portionSelect = `SELECT p.*,i.name AS product,e.name AS event_name,ep.regeneration,ep.allergens FROM packed_portions p JOIN product_skus s ON s.id=p.sku_id JOIN inventory_items i ON i.id=s.item_id JOIN events e ON e.id=p.event_id JOIN event_products ep ON ep.item_id=i.id`
	mux.HandleFunc("GET /api/packed-portions", auth("stock", "read", func(w http.ResponseWriter, r *http.Request) {
		eventID, _ := strconv.ParseInt(r.URL.Query().Get("event_id"), 10, 64)
		jsonRows(w, r, db, "SELECT COALESCE(jsonb_agg(to_jsonb(q)),'[]'::jsonb) FROM ("+portionSelect+" WHERE ($1::bigint=0 OR p.event_id=$1) AND ($2='' OR p.status=$2) ORDER BY p.id DESC LIMIT 1000) q", eventID, r.URL.Query().Get("status"))
	}))
	mux.HandleFunc("GET /api/packed-portions/{id}", auth("stock", "read", func(w http.ResponseWriter, r *http.Request) {
		id, ok := idPath(w, r, "id")
		if !ok {
			return
		}
		jsonRows(w, r, db, "SELECT COALESCE((SELECT to_jsonb(q) FROM ("+portionSelect+" WHERE p.id=$1) q),'null'::jsonb)", id)
	}))
	mux.HandleFunc("GET /api/events/{id}/summary", auth("events", "read", func(w http.ResponseWriter, r *http.Request) {
		id, ok := idPath(w, r, "id")
		if !ok {
			return
		}
		jsonRows(w, r, db, `SELECT jsonb_build_object('event_id',$1::bigint,'operations',(SELECT COALESCE(jsonb_agg(to_jsonb(q)),'[]'::jsonb) FROM (SELECT i.id AS item_id,i.name,h.event_type,CASE WHEN h.event_type='DESCARTADA' THEN h.reason ELSE NULL END AS reason,count(*) AS portions,sum(p.units) AS units,sum(p.net_weight_g) AS net_weight_g FROM packed_portion_events h JOIN packed_portions p ON p.id=h.packed_portion_id JOIN product_skus s ON s.id=p.sku_id JOIN inventory_items i ON i.id=s.item_id WHERE p.event_id=$1 GROUP BY i.id,i.name,h.event_type,CASE WHEN h.event_type='DESCARTADA' THEN h.reason ELSE NULL END ORDER BY i.name,h.event_type) q),'remaining',(SELECT COALESCE(jsonb_agg(to_jsonb(q)),'[]'::jsonb) FROM (SELECT i.name,p.status,count(*) AS portions,sum(p.units) AS units,sum(p.net_weight_g) AS net_weight_g FROM packed_portions p JOIN product_skus s ON s.id=p.sku_id JOIN inventory_items i ON i.id=s.item_id WHERE p.event_id=$1 AND p.status IN ('NA_CAMARA','EM_EVENTO') GROUP BY i.name,p.status ORDER BY i.name,p.status) q))`, id)
	}))
}
