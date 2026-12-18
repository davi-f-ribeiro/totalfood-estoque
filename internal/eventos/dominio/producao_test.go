package dominio

import "testing"

func TestPrepararPorcoes(t *testing.T) {
	p := []PorcaoEntrada{{Units: "3"}, {Units: "3"}, {Units: "2.500"}}
	padrao := 250
	total, r, a, e := PrepararPorcoes(p, []GrupoEntrada{{GrossTotalG: 510, PackageCount: 2}, {GrossTotalG: 105, PackageCount: 1}}, Grupo, 5, &padrao)
	if e != nil || total != "8.500" || len(r) != 3 || *r[0].NetWeightG != 250 || *r[2].NetWeightG != 100 || r[2].Group != 1 || len(a) != 1 {
		t.Fatal(total, r, a, e)
	}
	for _, v := range []string{"0", "-1", "1.0001", "100000000000", "1e3"} {
		if _, e := UnidadesMil(v); e == nil {
			t.Fatal(v)
		}
	}
	if _, _, _, e := PrepararPorcoes(p, []GrupoEntrada{{GrossTotalG: 500, PackageCount: 2}}, Grupo, 5, &padrao); e == nil {
		t.Fatal("grupo incompleto")
	}
	if _, _, _, e := PrepararPorcoes(p, nil, Padrao, 0, nil); e == nil {
		t.Fatal("peso padrão ausente")
	}
}
