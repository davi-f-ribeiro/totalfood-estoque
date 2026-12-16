package main

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type catalogItemRequest struct {
	Name         string `json:"name"`
	CategoryID   int64  `json:"category_id"`
	UnitCode     string `json:"unit_code"`
	MinimumStock string `json:"minimum_stock"`
	Notes        string `json:"notes"`
	Active       *bool  `json:"active"`
	Version      int64  `json:"version,omitempty"`
	OperationID  string `json:"operation_id,omitempty"`
}

type catalogSKURequest struct {
	ItemID          int64  `json:"item_id"`
	BrandID         int64  `json:"brand_id"`
	Name            string `json:"name,omitempty"`
	Barcode         string `json:"barcode"`
	ContentQuantity string `json:"content_quantity,omitempty"`
	Active          *bool  `json:"active"`
	Version         int64  `json:"version,omitempty"`
	OperationID     string `json:"operation_id,omitempty"`
}

func (a *app) registerCatalogHandlers(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stock/groups", a.requireAuth("stock", "read", a.categoryGroups))
	mux.HandleFunc("GET /api/admin/groups", a.requireAuth("catalog", "write", a.categoryGroups))
	mux.HandleFunc("POST /api/admin/groups", a.requireAuth("catalog", "write", a.createCategoryGroup))
	mux.HandleFunc("GET /catalog", a.uiPage("catalog", "Catálogo", "catalog", "read"))
	mux.HandleFunc("GET /products", a.uiPage("products", "Produtos", "catalog", "read"))
	mux.HandleFunc("GET /api/catalog/options", a.requireAuth("catalog", "read", a.handleCatalogOptions))
	mux.HandleFunc("GET /api/catalog/items", a.requireAuth("catalog", "read", a.handleCatalogItems))
	mux.HandleFunc("GET /api/catalog/items/{id}/skus", a.requireAuth("catalog", "read", a.handleCatalogItemSKUs))
	mux.HandleFunc("GET /api/catalog/brands", a.requireAuth("catalog", "read", a.handleCatalogBrands))
	mux.HandleFunc("POST /api/catalog/brands", a.requireAuth("catalog", "write", a.handleCreateCatalogBrand))
	mux.HandleFunc("PATCH /api/catalog/brands/{id}", a.requireAuth("catalog", "write", a.handleUpdateCatalogBrand))
	mux.HandleFunc("GET /api/catalog/products", a.requireAuth("catalog", "read", a.handleCatalogProducts))
	mux.HandleFunc("POST /api/catalog/items", a.requireAuth("catalog", "write", a.handleCreateCatalogItem))
	mux.HandleFunc("PATCH /api/catalog/items/{id}", a.requireAuth("catalog", "write", a.handleUpdateCatalogItem))
	mux.HandleFunc("POST /api/catalog/skus", a.requireAuth("catalog", "write", a.handleCreateCatalogSKU))
	mux.HandleFunc("PATCH /api/catalog/skus/{id}", a.requireAuth("catalog", "write", a.handleUpdateCatalogSKU))
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Dados inválidos. Confira os campos e tente de novo.")
		return false
	}
	return true
}

func (a *app) handleCatalogOptions(w http.ResponseWriter, r *http.Request) {
	cats, err := simpleRows(r, a.db, `SELECT c.id,concat_ws(' › ',p.name,c.name) AS label FROM categories c LEFT JOIN categories p ON p.id=c.parent_id WHERE c.active ORDER BY label`)
	if err != nil {
		writeJSONError(w, 500, "Erro interno.")
		return
	}
	units, err := simpleRows(r, a.db, `SELECT code,name FROM units WHERE active=true ORDER BY code`)
	if err != nil {
		writeJSONError(w, 500, "Erro interno.")
		return
	}
	writeJSON(w, 200, map[string]any{"categories": cats, "units": units})
}

func simpleRows(r *http.Request, db *sql.DB, q string) ([]map[string]any, error) {
	rows, err := db.QueryContext(r.Context(), q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id any
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"id": id, "name": name})
	}
	return out, rows.Err()
}

const catalogPageSize = 30

type catalogPageCursor struct {
	Rank int    `json:"r"`
	Name string `json:"n"`
	ID   int64  `json:"i"`
}

type catalogPageResponse struct {
	Items      []map[string]any `json:"items"`
	HasMore    bool             `json:"has_more"`
	NextCursor string           `json:"next_cursor,omitempty"`
}

func encodeCatalogCursor(c catalogPageCursor) (string, error) {
	b, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func decodeCatalogCursor(raw string) (catalogPageCursor, error) {
	var c catalogPageCursor
	b, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return c, err
	}
	if c.Rank < 0 || c.Rank > 1 || c.Name == "" || c.ID <= 0 {
		return c, errors.New("invalid catalog cursor")
	}
	return c, nil
}

func (a *app) handleCatalogItems(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if r.URL.Query().Get("paged") == "1" {
		var cursor *catalogPageCursor
		if raw := strings.TrimSpace(r.URL.Query().Get("cursor")); raw != "" {
			decoded, err := decodeCatalogCursor(raw)
			if err != nil {
				writeJSONError(w, http.StatusBadRequest, "Não foi possível carregar a lista. Atualize a página e tente de novo.")
				return
			}
			cursor = &decoded
		}
		out, err := catalogItemsPage(r, a.db, q, cursor)
		if err != nil {
			writeJSONError(w, 500, "Erro interno.")
			return
		}
		writeJSON(w, 200, out)
		return
	}
	out, err := catalogItems(r, a.db, q)
	if err != nil {
		writeJSONError(w, 500, "Erro interno.")
		return
	}
	writeJSON(w, 200, out)
}

func catalogItemsPage(r *http.Request, db *sql.DB, q string, cursor *catalogPageCursor) (catalogPageResponse, error) {
	arg := "%" + q + "%"
	hasCursor := cursor != nil
	cursorRank, cursorName, cursorID := 0, "", int64(0)
	if cursor != nil {
		cursorRank, cursorName, cursorID = cursor.Rank, cursor.Name, cursor.ID
	}
	rows, err := db.QueryContext(r.Context(), `
WITH parent_page AS (
    SELECT i.id,i.name,COALESCE(c.name,'') AS category,COALESCE(i.category_id,0) AS category_id,
           i.unit_code,COALESCE(i.minimum_stock::text,'') AS minimum_stock,
           COALESCE(i.notes,'') AS notes,i.active,i.version,
           CASE WHEN i.active THEN 0 ELSE 1 END AS active_rank,
           lower(i.name) AS sort_name
    FROM inventory_items i
    LEFT JOIN categories c ON c.id=i.category_id
    WHERE (
        $1='' OR translate(lower(i.name), `+searchAccents+`) LIKE translate(lower($2), `+searchAccents+`)
        OR EXISTS (
            SELECT 1 FROM product_skus sx
            WHERE sx.item_id=i.id
              AND (translate(lower(COALESCE(sx.name,'')), `+searchAccents+`) LIKE translate(lower($2), `+searchAccents+`)
                   OR EXISTS (SELECT 1 FROM brands bx WHERE bx.id=sx.brand_id AND translate(lower(bx.name), `+searchAccents+`) LIKE translate(lower($2), `+searchAccents+`))
                   OR COALESCE(sx.barcode,'') LIKE $2)
        )
    )
      AND (
        $3::boolean=false
        OR (CASE WHEN i.active THEN 0 ELSE 1 END, lower(i.name), i.id)
           > ($4::int, $5::text, $6::bigint)
      )
    ORDER BY active_rank,sort_name,i.id
    LIMIT 31
)
SELECT p.id,p.name,p.category,p.category_id,p.unit_code,p.minimum_stock,p.notes,p.active,p.version,
       (SELECT count(*) FROM product_skus s WHERE s.item_id=p.id) AS sku_count,
       p.active_rank,p.sort_name
FROM parent_page p
ORDER BY p.active_rank,p.sort_name,p.id
`, q, arg, hasCursor, cursorRank, cursorName, cursorID)
	if err != nil {
		return catalogPageResponse{}, err
	}
	defer rows.Close()

	items := make([]map[string]any, 0, catalogPageSize+1)
	cursors := make([]catalogPageCursor, 0, catalogPageSize+1)
	for rows.Next() {
		var id, categoryID, skuCount, version int64
		var name, category, unit, minimum, notes, sortName string
		var active bool
		var rank int
		if err := rows.Scan(&id, &name, &category, &categoryID, &unit, &minimum, &notes, &active, &version, &skuCount, &rank, &sortName); err != nil {
			return catalogPageResponse{}, err
		}
		items = append(items, map[string]any{"id": id, "name": name, "category": category, "category_id": categoryID, "unit": unit, "minimum_stock": minimum, "notes": notes, "active": active, "version": version, "sku_count": skuCount})
		cursors = append(cursors, catalogPageCursor{Rank: rank, Name: sortName, ID: id})
	}
	if err := rows.Err(); err != nil {
		return catalogPageResponse{}, err
	}

	out := catalogPageResponse{Items: items, HasMore: len(items) > catalogPageSize}
	if out.HasMore {
		out.Items = out.Items[:catalogPageSize]
		cursors = cursors[:catalogPageSize]
		next, err := encodeCatalogCursor(cursors[len(cursors)-1])
		if err != nil {
			return catalogPageResponse{}, err
		}
		out.NextCursor = next
	}
	return out, nil
}

func catalogItems(r *http.Request, db *sql.DB, q string) ([]map[string]any, error) {
	arg := "%" + q + "%"
	rows, err := db.QueryContext(r.Context(), `
SELECT i.id,i.name,COALESCE(c.name,''),COALESCE(i.category_id,0),i.unit_code,
       COALESCE(i.minimum_stock::text,''),COALESCE(i.notes,''),i.active,i.version,
       count(s.id) AS sku_count
FROM inventory_items i
LEFT JOIN categories c ON c.id=i.category_id
LEFT JOIN product_skus s ON s.item_id=i.id
WHERE $1='' OR translate(lower(i.name), `+searchAccents+`) LIKE translate(lower($2), `+searchAccents+`)
   OR EXISTS (
       SELECT 1 FROM product_skus sx
       WHERE sx.item_id=i.id
         AND (translate(lower(COALESCE(sx.name,'')), `+searchAccents+`) LIKE translate(lower($2), `+searchAccents+`)
              OR EXISTS (SELECT 1 FROM brands bx WHERE bx.id=sx.brand_id AND translate(lower(bx.name), `+searchAccents+`) LIKE translate(lower($2), `+searchAccents+`))
              OR COALESCE(sx.barcode,'') LIKE $2)
   )
GROUP BY i.id,c.name
ORDER BY i.active DESC,i.name
LIMIT 50`, q, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, categoryID, skuCount, version int64
		var name, category, unit, minimum, notes string
		var active bool
		if err := rows.Scan(&id, &name, &category, &categoryID, &unit, &minimum, &notes, &active, &version, &skuCount); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"id": id, "name": name, "category": category, "category_id": categoryID, "unit": unit, "minimum_stock": minimum, "notes": notes, "active": active, "version": version, "sku_count": skuCount})
	}
	return out, rows.Err()
}

func (a *app) handleCatalogItemSKUs(w http.ResponseWriter, r *http.Request) {
	itemID, ok := pathID(w, r)
	if !ok {
		return
	}
	var exists bool
	if err := a.db.QueryRowContext(r.Context(), `SELECT EXISTS(SELECT 1 FROM inventory_items WHERE id=$1)`, itemID).Scan(&exists); err != nil {
		writeJSONError(w, 500, "Erro interno.")
		return
	}
	if !exists {
		writeJSONError(w, http.StatusNotFound, "Item não encontrado.")
		return
	}
	rows, err := a.db.QueryContext(r.Context(), `
SELECT s.id,s.item_id,COALESCE(s.name,''),CASE WHEN b.id=0 THEN 'Sem marca' ELSE b.name END,s.brand_id,COALESCE(s.barcode,''),
       s.content_quantity::text,s.active,s.version,
       EXISTS(SELECT 1 FROM movement_lines mh WHERE mh.sku_id=s.id) AS has_history
FROM product_skus s
JOIN brands b ON b.id=s.brand_id
WHERE s.item_id=$1
ORDER BY s.active DESC,b.name,s.content_quantity,s.id`, itemID)
	if err != nil {
		writeJSONError(w, 500, "Erro interno.")
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, parentID, brandID, version int64
		var name, brand, barcode, contentQuantity string
		var active, hasHistory bool
		if err := rows.Scan(&id, &parentID, &name, &brand, &brandID, &barcode, &contentQuantity, &active, &version, &hasHistory); err != nil {
			writeJSONError(w, 500, "Erro interno.")
			return
		}
		out = append(out, map[string]any{"id": id, "item_id": parentID, "name": name, "brand": brand, "brand_id": brandID, "barcode": barcode, "content_quantity": contentQuantity, "active": active, "version": version, "has_history": hasHistory})
	}
	writeJSON(w, 200, out)
}

func (a *app) handleCreateCatalogItem(w http.ResponseWriter, r *http.Request) {
	var req catalogItemRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	normalizeCatalogItemRequest(&req)
	if !validItemReq(req) {
		writeJSONError(w, http.StatusBadRequest, "Preencha o nome, a categoria, a unidade e o estoque mínimo.")
		return
	}
	if req.OperationID == "" {
		writeJSONError(w, http.StatusBadRequest, catalogOperationMissingMessage)
		return
	}
	active := true
	if req.Active != nil {
		active = *req.Active
	}
	hash := catalogRequestHash(userFromContext(r.Context()).ID, "inventory_items", req)
	res, err := a.createCatalogRecord(r.Context(), "inventory_items", req.OperationID, hash, func(tx *sql.Tx) (int64, error) {
		var duplicateID int64
		err := tx.QueryRowContext(r.Context(), `SELECT id FROM inventory_items WHERE lower(btrim(name))=lower(btrim($1)) LIMIT 1`, req.Name).Scan(&duplicateID)
		if err == nil {
			return 0, catalogDomainError{http.StatusConflict, "Já existe um item com este nome."}
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}
		var id int64
		err = tx.QueryRowContext(r.Context(), `INSERT INTO inventory_items (name,category_id,unit_code,minimum_stock,notes,active,operation_id,request_hash) VALUES ($1,$2,$3,$4,NULLIF($5,''),$6,$7,$8) RETURNING id`, req.Name, req.CategoryID, req.UnitCode, req.MinimumStock, req.Notes, active, req.OperationID, hash).Scan(&id)
		return id, err
	})
	if err != nil {
		if !writeCatalogCreateError(w, err) {
			writeCatalogItemError(w, err, "catalog item create failed")
		}
		return
	}
	writeCatalogCreateResult(w, res)
}

func (a *app) handleUpdateCatalogItem(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req catalogItemRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	normalizeCatalogItemRequest(&req)
	if !validItemReq(req) || req.Version <= 0 || req.OperationID != "" {
		writeJSONError(w, http.StatusBadRequest, "Preencha o nome, a categoria, a unidade e o estoque mínimo.")
		return
	}
	var currentUnit string
	var currentVersion int64
	if err := a.db.QueryRowContext(r.Context(), `SELECT unit_code,version FROM inventory_items WHERE id=$1`, id).Scan(&currentUnit, &currentVersion); errors.Is(err, sql.ErrNoRows) {
		writeJSONError(w, http.StatusNotFound, "Item não encontrado.")
		return
	} else if err != nil {
		writeJSONError(w, 500, "Erro interno.")
		return
	}
	if currentVersion != req.Version {
		writeConcurrentEditError(w)
		return
	}
	var duplicate bool
	if err := a.db.QueryRowContext(r.Context(), `SELECT EXISTS(SELECT 1 FROM inventory_items WHERE id<>$1 AND lower(btrim(name))=lower(btrim($2)))`, id, req.Name).Scan(&duplicate); err != nil {
		writeJSONError(w, 500, "Erro interno.")
		return
	}
	if duplicate {
		writeJSONError(w, http.StatusConflict, "Já existe outro item com este nome.")
		return
	}
	if currentUnit != req.UnitCode {
		var used bool
		if err := a.db.QueryRowContext(r.Context(), `SELECT EXISTS (SELECT 1 FROM movement_lines WHERE item_id=$1)`, id).Scan(&used); err != nil {
			writeJSONError(w, 500, "Erro interno.")
			return
		}
		if used {
			writeJSONError(w, http.StatusConflict, "A unidade não pode mudar porque este item já tem movimentações.")
			return
		}
	}
	active := true
	if req.Active != nil {
		active = *req.Active
	}
	var newVersion int64
	err := a.db.QueryRowContext(r.Context(), `
UPDATE inventory_items
SET name=$1,category_id=$2,unit_code=$3,minimum_stock=$4,notes=NULLIF($5,''),active=$6,version=version+1
WHERE id=$7 AND version=$8
RETURNING version`, req.Name, req.CategoryID, req.UnitCode, req.MinimumStock, req.Notes, active, id, req.Version).Scan(&newVersion)
	if errors.Is(err, sql.ErrNoRows) {
		writeConcurrentEditError(w)
		return
	}
	if err != nil {
		writeCatalogItemError(w, err, "catalog item update failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "version": newVersion})
}

func (a *app) handleCreateCatalogSKU(w http.ResponseWriter, r *http.Request) {
	var req catalogSKURequest
	if !decodeJSON(w, r, &req) {
		return
	}
	normalizeCatalogSKURequest(&req)
	if req.ItemID <= 0 || req.BrandID < 0 || req.Barcode == "" || !positiveDecimal(req.ContentQuantity) {
		writeJSONError(w, http.StatusBadRequest, "Preencha o item, a marca, quanto vem em cada embalagem e o código de barras.")
		return
	}
	if req.OperationID == "" {
		writeJSONError(w, http.StatusBadRequest, catalogOperationMissingMessage)
		return
	}
	active := true
	if req.Active != nil {
		active = *req.Active
	}
	hash := catalogRequestHash(userFromContext(r.Context()).ID, "product_skus", req)
	res, err := a.createCatalogRecord(r.Context(), "product_skus", req.OperationID, hash, func(tx *sql.Tx) (int64, error) {
		var itemName, brandName, unit string
		if err := tx.QueryRowContext(r.Context(), `
SELECT i.name,CASE WHEN b.id=0 THEN 'Sem marca' ELSE b.name END,i.unit_code
FROM inventory_items i
JOIN brands b ON b.id=$2
WHERE i.id=$1 AND i.active=true AND (b.active=true OR b.id=0)`, req.ItemID, req.BrandID).Scan(&itemName, &brandName, &unit); errors.Is(err, sql.ErrNoRows) {
			return 0, catalogDomainError{http.StatusBadRequest, "Item ou marca inválidos."}
		} else if err != nil {
			return 0, err
		}
		name := req.Name
		if name == "" {
			name = productDisplayName(itemName, brandName, req.ContentQuantity, unit)
		}
		var id int64
		err := tx.QueryRowContext(r.Context(), `INSERT INTO product_skus (item_id,brand_id,name,barcode,content_quantity,active,operation_id,request_hash) VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`, req.ItemID, req.BrandID, name, req.Barcode, req.ContentQuantity, active, req.OperationID, hash).Scan(&id)
		return id, err
	})
	if err != nil {
		if !writeCatalogCreateError(w, err) {
			writeCatalogSKUError(w, err, "catalog sku create failed")
		}
		return
	}
	writeCatalogCreateResult(w, res)
}

func (a *app) handleUpdateCatalogSKU(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req catalogSKURequest
	if !decodeJSON(w, r, &req) {
		return
	}
	normalizeCatalogSKURequest(&req)
	if req.Barcode == "" || req.Version <= 0 || req.OperationID != "" {
		writeJSONError(w, http.StatusBadRequest, "Dados inválidos. Confira os campos e tente de novo.")
		return
	}
	var currentItem, currentBrand, currentVersion int64
	var currentUnit, targetUnit, currentContentQuantity, currentName, currentItemName, currentBrandName string
	var hasHistory bool
	err := a.db.QueryRowContext(r.Context(), `
SELECT s.item_id,s.brand_id,s.version,src.unit_code,s.content_quantity::text,COALESCE(s.name,''),src.name,b.name,
       EXISTS(SELECT 1 FROM movement_lines ml WHERE ml.sku_id=s.id)
FROM product_skus s
JOIN inventory_items src ON src.id=s.item_id
JOIN brands b ON b.id=s.brand_id
WHERE s.id=$1`, id).Scan(&currentItem, &currentBrand, &currentVersion, &currentUnit, &currentContentQuantity, &currentName, &currentItemName, &currentBrandName, &hasHistory)
	if errors.Is(err, sql.ErrNoRows) {
		writeJSONError(w, http.StatusNotFound, "Produto não encontrado.")
		return
	}
	if err != nil {
		writeJSONError(w, 500, "Erro interno.")
		return
	}
	if currentVersion != req.Version {
		writeConcurrentEditError(w)
		return
	}
	if req.ItemID <= 0 {
		req.ItemID = currentItem
	}
	if req.BrandID <= 0 {
		req.BrandID = currentBrand
	}
	if req.ContentQuantity == "" {
		req.ContentQuantity = currentContentQuantity
	}
	nameProvided := req.Name != ""
	if !positiveDecimal(req.ContentQuantity) {
		writeJSONError(w, http.StatusBadRequest, "Digite quanto vem em cada embalagem, maior que zero.")
		return
	}
	var targetItemName, targetBrandName string
	if err := a.db.QueryRowContext(r.Context(), `
SELECT i.unit_code,i.name,b.name
FROM inventory_items i JOIN brands b ON b.id=$2
WHERE i.id=$1`, req.ItemID, req.BrandID).Scan(&targetUnit, &targetItemName, &targetBrandName); errors.Is(err, sql.ErrNoRows) {
		writeJSONError(w, http.StatusBadRequest, "Item de destino não encontrado.")
		return
	} else if err != nil {
		writeJSONError(w, 500, "Erro interno.")
		return
	}
	if !nameProvided {
		legacyGenerated := productDisplayName(currentItemName, currentBrandName, currentContentQuantity, currentUnit)
		if currentName == legacyGenerated {
			req.Name = productDisplayName(targetItemName, targetBrandName, req.ContentQuantity, targetUnit)
		} else {
			req.Name = currentName
		}
	}
	if hasHistory && (currentItem != req.ItemID || currentBrand != req.BrandID) {
		writeJSONError(w, http.StatusConflict, "Item e marca não podem mudar porque este produto já tem histórico.")
		return
	}
	active := true
	if req.Active != nil {
		active = *req.Active
	}
	var newVersion int64
	err = a.db.QueryRowContext(r.Context(), `
UPDATE product_skus
SET item_id=$1,brand_id=$2,name=$3,barcode=$4,content_quantity=$5,active=$6,version=version+1
WHERE id=$7 AND version=$8
RETURNING version`, req.ItemID, req.BrandID, req.Name, req.Barcode, req.ContentQuantity, active, id, req.Version).Scan(&newVersion)
	if errors.Is(err, sql.ErrNoRows) {
		writeConcurrentEditError(w)
		return
	}
	if err != nil {
		writeCatalogSKUError(w, err, "catalog sku update failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "item_id": req.ItemID, "brand_id": req.BrandID, "moved": currentItem != req.ItemID || currentBrand != req.BrandID, "version": newVersion})
}

func writeCatalogItemError(w http.ResponseWriter, err error, logPrefix string) {
	log.Printf("%s error=%v", logPrefix, err)
	if violates(err, "idx_inventory_items_normalized_name_unique") {
		writeJSONError(w, http.StatusConflict, "Já existe um item com este nome.")
		return
	}
	writeJSONError(w, http.StatusBadRequest, "Não foi possível salvar o item.")
}

func writeCatalogSKUError(w http.ResponseWriter, err error, logPrefix string) {
	log.Printf("%s error=%v", logPrefix, err)
	if violates(err, "product_skus_barcode_key") {
		writeJSONError(w, http.StatusConflict, "Este código de barras já está cadastrado.")
		return
	}
	if isForeignKeyViolation(err) {
		writeJSONError(w, http.StatusBadRequest, "Item inválido.")
		return
	}
	writeJSONError(w, http.StatusBadRequest, "Não foi possível salvar o produto.")
}

func normalizeCatalogItemRequest(req *catalogItemRequest) {
	req.Name = strings.TrimSpace(req.Name)
	req.UnitCode = strings.TrimSpace(req.UnitCode)
	req.MinimumStock = normalizeDecimalInput(req.MinimumStock)
	req.Notes = strings.TrimSpace(req.Notes)
	req.OperationID = catalogOperationID(req.OperationID)
}

func normalizeCatalogSKURequest(req *catalogSKURequest) {
	req.Name = strings.TrimSpace(req.Name)
	req.Barcode = cleanBarcode(req.Barcode)
	req.ContentQuantity = normalizeDecimalInput(req.ContentQuantity)
	req.OperationID = catalogOperationID(req.OperationID)
	if req.ContentQuantity == "" && req.Version == 0 {
		req.ContentQuantity = "1"
	}
}

func validItemReq(req catalogItemRequest) bool {
	return req.Name != "" && req.CategoryID > 0 && req.UnitCode != "" && nonNegativeDecimal(req.MinimumStock)
}

func cleanBarcode(v string) string {
	return strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(v, "\r", ""), "\n", ""))
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(strings.TrimSpace(r.PathValue("id")), 10, 64)
	if err != nil || id <= 0 {
		writeJSONError(w, http.StatusBadRequest, "Identificador inválido.")
		return 0, false
	}
	return id, true
}
