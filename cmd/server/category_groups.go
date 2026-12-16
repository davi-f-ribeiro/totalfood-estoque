package main

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"
)

type categoryGroup struct {
	ID     int64  `json:"id"`
	Parent int64  `json:"parent_id"`
	Name   string `json:"name"`
}

func (a *app) categoryGroups(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.QueryContext(r.Context(), "SELECT id,coalesce(parent_id,0),name FROM categories WHERE active ORDER BY name")
	if err != nil {
		writeJSONError(w, 500, "Falha ao carregar grupos.")
		return
	}
	defer rows.Close()
	groups := []categoryGroup{}
	for rows.Next() {
		var g categoryGroup
		if err := rows.Scan(&g.ID, &g.Parent, &g.Name); err != nil {
			writeJSONError(w, 500, "Falha ao ler grupos.")
			return
		}
		groups = append(groups, g)
	}
	if rows.Err() != nil {
		writeJSONError(w, 500, "Falha ao ler grupos.")
		return
	}
	writeJSON(w, 200, groups)
}

func (a *app) createCategoryGroup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name   string `json:"name"`
		Parent int64  `json:"parent_id"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	name := strings.Join(strings.Fields(req.Name), " ")
	if req.Parent < 0 || name == "" || utf8.RuneCountInString(name) > 80 {
		writeJSONError(w, 400, "Informe um nome de até 80 caracteres e um grupo válido.")
		return
	}
	var id int64
	err := a.db.QueryRowContext(r.Context(), `INSERT INTO categories(name,parent_id)
 SELECT $1::text,NULLIF($2::bigint,0)
 WHERE $2=0 OR EXISTS(SELECT 1 FROM categories WHERE id=$2 AND parent_id IS NULL AND active)
 ON CONFLICT DO NOTHING RETURNING id`, name, req.Parent).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		writeJSONError(w, 409, "Nome já usado ou grupo superior inválido.")
		return
	}
	if err != nil {
		writeJSONError(w, 500, "Falha ao criar grupo.")
		return
	}
	writeJSON(w, 201, categoryGroup{ID: id, Parent: req.Parent, Name: name})
}
