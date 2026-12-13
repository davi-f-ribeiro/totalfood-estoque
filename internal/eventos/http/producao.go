package http

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"estoque/internal/eventos"
	"estoque/internal/eventos/dados"
	"net/http"
	"time"
)

type Auth func(string, string, http.HandlerFunc) http.HandlerFunc
type Actor func(context.Context) int64
type ErrorWriter func(http.ResponseWriter, error)

func Registrar(mux *http.ServeMux, db *sql.DB, stock eventos.Estoque, auth Auth, actor Actor, label eventos.LabelFunc, hash func(any) string, fail ErrorWriter) {
	mux.HandleFunc("POST /api/packed-portions/produce", auth("movement_entry", "write", func(w http.ResponseWriter, r *http.Request) {
		var req eventos.ProducaoReq
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			http.Error(w, "Dados de produção inválidos.", 400)
			return
		}
		tx, err := db.BeginTx(r.Context(), nil)
		if err != nil {
			fail(w, err)
			return
		}
		defer tx.Rollback()
		res, err := eventos.Produzir(r.Context(), tx, stock, label, req, hash(req), actor(r.Context()), time.Now())
		if err != nil {
			if errors.Is(err, dados.ErrConflict) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(409)
				json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
				return
			}
			fail(w, err)
			return
		}
		if err = tx.Commit(); err != nil {
			fail(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(res)
	}))
}
