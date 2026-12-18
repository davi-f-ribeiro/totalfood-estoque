package dominio

import (
	"errors"
	"fmt"
	"math/big"
	"time"
	_ "time/tzdata"
)

type Storage string

const (
	Refrigerado Storage = "REFRIGERADO"
	Congelado   Storage = "CONGELADO"
)

type Status string

const (
	NaCamara   Status = "NA_CAMARA"
	EmEvento   Status = "EM_EVENTO"
	Servida    Status = "SERVIDA"
	Descartada Status = "DESCARTADA"
)

type Operacao string

const (
	Levar       Operacao = "LEVADA_AO_EVENTO"
	Retornar    Operacao = "RETORNADA"
	Descongelar Operacao = "DESCONGELADA"
	Servir      Operacao = "SERVIDA"
	Descartar   Operacao = "DESCARTADA"
	Reimprimir  Operacao = "ETIQUETA_REIMPRESSA"
)

type Prazos struct{ Refrigerado, Congelado, Descongelado int }
type Porcao struct {
	Status            Status
	Storage           Storage
	ProducedAt        time.Time
	ThawedAt          *time.Time
	ExpiresOn         time.Time
	ShelfLifeDaysUsed int
}
type Acao struct {
	Operacao           Operacao
	Agora              time.Time
	Servico            time.Time
	LacradaNaoAquecida bool
	Motivo             string
}

var fortaleza = func() *time.Location {
	l, err := time.LoadLocation("America/Fortaleza")
	if err != nil {
		panic(err)
	}
	return l
}()

func Data(t time.Time) time.Time {
	y, m, d := t.In(fortaleza).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, fortaleza)
}
func Validade(produzida time.Time, conservacao Storage, p Prazos) (time.Time, int, error) {
	dias := 0
	switch conservacao {
	case Refrigerado:
		dias = p.Refrigerado
	case Congelado:
		dias = p.Congelado
	default:
		return time.Time{}, 0, errors.New("Conservação inválida.")
	}
	if produzida.IsZero() || dias <= 0 {
		return time.Time{}, 0, errors.New("Informe a produção e cadastre o prazo de validade para esta conservação.")
	}
	return Data(produzida).AddDate(0, 0, dias), dias, nil
}
func SituacaoValidade(validade, agora time.Time) string {
	d := Data(agora)
	v := Data(validade)
	if v.Before(d) {
		return "Vencida"
	}
	dias := int(v.Sub(d) / (24 * time.Hour))
	switch dias {
	case 0:
		return "Vence hoje"
	case 1:
		return "Vence amanhã"
	}
	return fmt.Sprintf("Vence em %d dias", dias)
}
func Transicao(p Porcao, a Acao, prazos Prazos) (Porcao, error) {
	recusa := func(m string) (Porcao, error) { return p, errors.New(m) }
	if p.Status == Servida {
		return recusa("Porção já foi servida.")
	}
	if p.Status == Descartada {
		return recusa("Porção já foi descartada.")
	}
	if p.Status != NaCamara && p.Status != EmEvento {
		return recusa("Estado inválido.")
	}
	switch a.Operacao {
	case Levar:
		if p.Status != NaCamara {
			return recusa("Porção não está na câmara.")
		}
		if p.Storage != Refrigerado {
			return recusa("Descongele a porção antes de levar ao evento.")
		}
		if a.Servico.IsZero() || a.Agora.IsZero() || Data(p.ExpiresOn).Before(Data(a.Servico)) || Data(p.ExpiresOn).Before(Data(a.Agora)) {
			return recusa("Porção vencida ou com validade anterior ao serviço.")
		}
		p.Status = EmEvento
	case Retornar:
		if p.Status != EmEvento {
			return recusa("Porção não está no evento.")
		}
		if !a.LacradaNaoAquecida {
			return recusa("Confirme que a porção está lacrada e não foi aquecida.")
		}
		p.Status = NaCamara
	case Descongelar:
		if p.Status != NaCamara || p.Storage != Congelado || p.ThawedAt != nil {
			return recusa("Somente porção congelada na câmara pode ser descongelada uma vez.")
		}
		if a.Agora.IsZero() || a.Agora.Before(p.ProducedAt) || Data(p.ExpiresOn).Before(Data(a.Agora)) {
			return recusa("Data de descongelamento inválida ou porção vencida.")
		}
		if prazos.Descongelado <= 0 {
			return recusa("Cadastre o prazo de validade após descongelamento.")
		}
		v := Data(a.Agora).AddDate(0, 0, prazos.Descongelado)
		if v.After(Data(p.ExpiresOn)) {
			v = Data(p.ExpiresOn)
		}
		t := a.Agora
		p.ThawedAt = &t
		p.Storage = Refrigerado
		p.ExpiresOn = v
		p.ShelfLifeDaysUsed = prazos.Descongelado
	case Servir:
		if p.Status != EmEvento {
			return recusa("Porção não está no evento.")
		}
		if a.Agora.IsZero() || Data(p.ExpiresOn).Before(Data(a.Agora)) {
			return recusa("Porção vencida ou data de serviço inválida.")
		}
		p.Status = Servida
	case Descartar:
		switch a.Motivo {
		case "vencida", "sobra regenerada", "avaria", "outro":
		default:
			return recusa("Informe um motivo de descarte válido.")
		}
		p.Status = Descartada
	case Reimprimir:
	default:
		return recusa("Operação inválida.")
	}
	return p, nil
}
func DistribuirGramas(bruto, n, tara int) ([]int, error) {
	if bruto <= 0 || n <= 0 || tara < 0 || tara > (bruto-1)/n {
		return nil, errors.New("O peso total é menor que a tara das embalagens. Confira a balança.")
	}
	liquido := bruto - n*tara
	base, resto := liquido/n, liquido%n
	pesos := make([]int, n)
	for i := range pesos {
		pesos[i] = base
		if i < resto {
			pesos[i]++
		}
	}
	return pesos, nil
}
func PesoIndividual(bruto, tara int) (int, error) {
	if bruto <= 0 || tara < 0 || bruto <= tara {
		return 0, errors.New("O peso total é menor que a tara das embalagens. Confira a balança.")
	}
	return bruto - tara, nil
}
func AvisoPeso(liquido, n, padrao int) bool {
	if liquido <= 0 || n <= 0 || padrao <= 0 {
		return false
	}
	// Compare the exact average rather than a rounded display value.
	total := new(big.Int).Mul(big.NewInt(int64(liquido)), big.NewInt(100))
	esperado := new(big.Int).Mul(big.NewInt(int64(n)), big.NewInt(int64(padrao)))
	minimo := new(big.Int).Mul(esperado, big.NewInt(85))
	maximo := new(big.Int).Mul(esperado, big.NewInt(115))
	return total.Cmp(minimo) < 0 || total.Cmp(maximo) > 0
}
