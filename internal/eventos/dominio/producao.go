package dominio

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type PesoModo string

const (
	SemPeso    PesoModo = "SEM_PESO"
	Padrao     PesoModo = "PADRAO"
	Grupo      PesoModo = "GRUPO"
	Individual PesoModo = "INDIVIDUAL"
)

type PorcaoEntrada struct {
	Units        string `json:"units"`
	GrossWeightG *int   `json:"gross_weight_g,omitempty"`
}
type GrupoEntrada struct {
	GrossTotalG  int `json:"gross_total_g"`
	PackageCount int `json:"package_count"`
}
type PesoResultado struct {
	NetWeightG *int
	Group      int
}

var unidadesPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,10})(\.[0-9]{1,3})?$`)

func UnidadesMil(s string) (int64, error) {
	if !unidadesPattern.MatchString(s) {
		return 0, errors.New("Informe unidades positivas com até três casas decimais.")
	}
	p := strings.SplitN(s, ".", 2)
	n, _ := strconv.ParseInt(p[0], 10, 64)
	n *= 1000
	if len(p) == 2 {
		f, _ := strconv.ParseInt(p[1]+strings.Repeat("0", 3-len(p[1])), 10, 64)
		n += f
	}
	if n <= 0 {
		return 0, errors.New("Informe unidades maiores que zero.")
	}
	return n, nil
}
func UnidadesTexto(n int64) string { return fmt.Sprintf("%d.%03d", n/1000, n%1000) }
func PrepararPorcoes(p []PorcaoEntrada, grupos []GrupoEntrada, modo PesoModo, tara int, padrao *int) (string, []PesoResultado, []string, error) {
	fail := func(s string) (string, []PesoResultado, []string, error) { return "", nil, nil, errors.New(s) }
	if len(p) == 0 || len(p) > 1000 || tara < 0 {
		return fail("Informe de 1 a 1000 porções e uma tara válida.")
	}
	var total int64
	r := make([]PesoResultado, len(p))
	for i, x := range p {
		n, e := UnidadesMil(x.Units)
		if e != nil {
			return "", nil, nil, e
		}
		total += n
		if total > 99999999999999 {
			return fail("Quantidade total acima do limite de estoque.")
		}
		if modo != Individual && x.GrossWeightG != nil {
			return fail("Peso individual não corresponde ao modo escolhido.")
		}
		r[i].Group = -1
	}
	if modo != Grupo && len(grupos) != 0 {
		return fail("Grupos não correspondem ao modo escolhido.")
	}
	avisos := []string{}
	switch modo {
	case SemPeso:
	case Padrao:
		if padrao == nil || *padrao <= 0 {
			return fail("Cadastre o peso padrão do produto.")
		}
		for i := range r {
			r[i].NetWeightG = padrao
		}
	case Individual:
		for i, x := range p {
			if x.GrossWeightG == nil {
				return fail("Informe o peso bruto de cada porção.")
			}
			v, e := PesoIndividual(*x.GrossWeightG, tara)
			if e != nil {
				return "", nil, nil, e
			}
			r[i].NetWeightG = &v
		}
	case Grupo:
		pos := 0
		for j, g := range grupos {
			if g.PackageCount <= 0 || g.PackageCount > len(p)-pos {
				return fail("Os grupos devem corresponder ao número de porções.")
			}
			pesos, e := DistribuirGramas(g.GrossTotalG, g.PackageCount, tara)
			if e != nil {
				return "", nil, nil, e
			}
			for _, v := range pesos {
				g := v
				r[pos] = PesoResultado{NetWeightG: &g, Group: j}
				pos++
			}
			net := g.GrossTotalG - g.PackageCount*tara
			if padrao != nil && AvisoPeso(net, g.PackageCount, *padrao) {
				avisos = append(avisos, fmt.Sprintf("Peso médio %d g, padrão %d g. Confira a balança.", (net+g.PackageCount/2)/g.PackageCount, *padrao))
			}
		}
		if pos != len(p) {
			return fail("Os grupos devem corresponder ao número de porções.")
		}
	default:
		return fail("Modo de peso inválido.")
	}
	return UnidadesTexto(total), r, avisos, nil
}
