package http

import (
	"database/sql"
	"estoque/internal/eventos/dominio"
	"net/http"
	"strconv"
	"time"
)

type produtoSituacao struct {
	Item        int64  `json:"item_id"`
	Nome        string `json:"product"`
	Camara      int    `json:"camera"`
	Evento      int    `json:"event"`
	Servidas    int    `json:"served"`
	Descartadas int    `json:"discarded"`
	Validade    string `json:"validity"`
}

// A próxima validade considera apenas porções ativas. O resumo não usa o limite da lista de etiquetas.
func situacao(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.URL.Query().Get("event_id"), 10, 64)
		if err != nil || id <= 0 {
			bad(w, "Escolha o evento.")
			return
		}
		rows, err := db.QueryContext(r.Context(), `SELECT i.id,i.name,
 count(*) FILTER (WHERE p.status='NA_CAMARA'),count(*) FILTER (WHERE p.status='EM_EVENTO'),
 count(*) FILTER (WHERE p.status='SERVIDA'),count(*) FILTER (WHERE p.status='DESCARTADA'),
 coalesce((min(p.expires_on) FILTER (WHERE p.status IN ('NA_CAMARA','EM_EVENTO')))::text,'')
 FROM packed_portions p JOIN product_skus s ON s.id=p.sku_id JOIN inventory_items i ON i.id=s.item_id
 WHERE p.event_id=$1 GROUP BY i.id,i.name ORDER BY i.name,i.id`, id)
		fail := func() { reply(w, 500, map[string]string{"error": "Não foi possível consultar a situação."}) }
		if err != nil {
			fail()
			return
		}
		defer rows.Close()
		now := time.Now()
		result := []produtoSituacao{}
		for rows.Next() {
			var x produtoSituacao
			var date string
			if err := rows.Scan(&x.Item, &x.Nome, &x.Camara, &x.Evento, &x.Servidas, &x.Descartadas, &date); err != nil {
				fail()
				return
			}
			if date != "" {
				v, err := time.ParseInLocation("2006-01-02", date, dominio.Data(now).Location())
				if err != nil {
					fail()
					return
				}
				x.Validade = dominio.SituacaoValidade(v, now) + " · " + v.Format("02/01/2006")
			}
			result = append(result, x)
		}
		if rows.Err() != nil {
			fail()
			return
		}
		reply(w, 200, result)
	}
}
