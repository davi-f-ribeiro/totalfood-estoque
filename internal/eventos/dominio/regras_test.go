package dominio

import (
	"reflect"
	"testing"
	"time"
)

func TestDistribuirGramas(t *testing.T) {
	p, e := DistribuirGramas(1262, 5, 5)
	if e != nil || !reflect.DeepEqual(p, []int{248, 248, 247, 247, 247}) {
		t.Fatal(p, e)
	}
	for _, v := range [][3]int{{25, 5, 5}, {0, 1, 0}, {10, 0, 0}, {10, 1, -1}} {
		if _, e := DistribuirGramas(v[0], v[1], v[2]); e == nil {
			t.Fatal(v)
		}
	}
	for n := 1; n <= 30; n++ {
		for bruto := n*5 + 1; bruto < 400; bruto++ {
			p, e := DistribuirGramas(bruto, n, 5)
			if e != nil {
				t.Fatal(e)
			}
			s := 0
			for _, g := range p {
				s += g
			}
			if s != bruto-n*5 {
				t.Fatal(n, bruto, s)
			}
		}
	}
}
func TestValidade(t *testing.T) {
	prod := time.Date(2026, 12, 31, 1, 0, 0, 0, time.UTC)
	v, d, e := Validade(prod, Refrigerado, Prazos{Refrigerado: 3})
	if e != nil || d != 3 || v.Format("2006-01-02") != "2027-01-02" {
		t.Fatal(v, d, e)
	}
	if _, _, e = Validade(prod, Congelado, Prazos{}); e == nil {
		t.Fatal("prazo ausente")
	}
	if SituacaoValidade(v, v) != "Vence hoje" || SituacaoValidade(v, v.AddDate(0, 0, 1)) != "Vencida" {
		t.Fatal("situação")
	}
}
func TestTransicoes(t *testing.T) {
	agora := time.Date(2026, 12, 31, 10, 0, 0, 0, fortaleza)
	for _, s := range []Status{NaCamara, EmEvento, Servida, Descartada} {
		for _, op := range []Operacao{Levar, Retornar, Descongelar, Servir, Descartar, Reimprimir} {
			p := Porcao{Status: s, Storage: Refrigerado, ProducedAt: agora.AddDate(0, 0, -1), ExpiresOn: agora.AddDate(0, 0, 1)}
			_, e := Transicao(p, Acao{Operacao: op, Agora: agora, Servico: agora, LacradaNaoAquecida: true, Motivo: "avaria"}, Prazos{})
			ok := s == NaCamara && (op == Levar || op == Descartar || op == Reimprimir) || s == EmEvento && (op == Retornar || op == Servir || op == Descartar || op == Reimprimir)
			if (e == nil) != ok {
				t.Fatal(s, op, e)
			}
		}
	}
	p := Porcao{Status: NaCamara, Storage: Congelado, ProducedAt: agora.AddDate(0, 0, -2), ExpiresOn: Data(agora).AddDate(0, 0, 1)}
	a := Acao{Operacao: Descongelar, Agora: agora}
	for _, dias := range []int{0, 3} {
		q, e := Transicao(p, a, Prazos{Descongelado: dias})
		if dias == 0 {
			if e == nil {
				t.Fatal("sem prazo")
			}
			continue
		}
		if e != nil || q.Storage != Refrigerado || q.ThawedAt == nil || !q.ExpiresOn.Equal(p.ExpiresOn) {
			t.Fatal(q, e)
		}
		if _, e := Transicao(q, a, Prazos{Descongelado: 3}); e == nil {
			t.Fatal("duplo descongelamento")
		}
	}
	if _, e := Transicao(p, Acao{Operacao: Levar, Agora: agora, Servico: agora}, Prazos{}); e == nil {
		t.Fatal("congelada")
	}
	p.Storage = Refrigerado
	p.Status = EmEvento
	if _, e := Transicao(p, Acao{Operacao: Retornar}, Prazos{}); e == nil {
		t.Fatal("sem confirmação")
	}
	if _, e := Transicao(p, Acao{Operacao: Descartar}, Prazos{}); e == nil {
		t.Fatal("sem motivo")
	}
}

func TestPesos(t *testing.T) {
	if p, e := PesoIndividual(255, 5); e != nil || p != 250 {
		t.Fatal(p, e)
	}
	if _, e := PesoIndividual(5, 5); e == nil {
		t.Fatal("tara igual")
	}
	for _, c := range []struct {
		peso  int
		aviso bool
	}{{84, true}, {85, false}, {100, false}, {115, false}, {116, true}} {
		if AvisoPeso(c.peso, 1, 100) != c.aviso {
			t.Fatal(c)
		}
	}
}
