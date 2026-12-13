package main

import (
	"context"
	"errors"
	eventoshttp "estoque/internal/eventos/http"
	"log"
	"net/http"
)

func (a *app) registerEventosHandlers(mux *http.ServeMux) {
	eventoshttp.Registrar(mux, a.db, eventosStockAdapter{}, a.requireAuth, func(ctx context.Context) int64 { return userFromContext(ctx).ID }, enqueuePortionLabel, crateHash, func(w http.ResponseWriter, e error) {
		if errors.Is(e, errOperationConflict) {
			writeJSONError(w, 409, "Identificador de operação já utilizado.")
			return
		}
		if pgError(e) != nil {
			log.Printf("eventos: %v", e)
			writeJSONError(w, 500, "Não foi possível registrar a produção.")
			return
		}
		log.Printf("eventos: %v", e)
		writeJSONError(w, 400, "Confira os dados de produção, conservação e pesagem.")
	})
}
