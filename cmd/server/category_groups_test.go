package main

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
)

func TestCategoryGroupFilter(t *testing.T) {
	a, sku, wh, other := newStockTestApp(t)
	createTestUser(t, a, "groups-director", "secret", "Diretor", true)
	u := doLogin(t, a, "groups-director", "secret")
	root := lookupID(t, a, "SELECT id FROM categories WHERE name='Alimentos'")
	child := lookupID(t, a, "SELECT id FROM categories WHERE name='Cereais e grãos'")
	if _, err := a.db.Exec("UPDATE inventory_items SET category_id=$1, minimum_stock=50 WHERE name='Arroz'", child); err != nil {
		t.Fatal(err)
	}
	if _, err := a.createEntry(context.Background(), movementRequest{OperationID: "group-entry", SKUID: sku, WarehouseID: wh, Quantity: "10", UnitCost: "1"}, "group-entry"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		params string
		want   int
	}{
		{fmt.Sprintf("group_id=%d", root), 1},
		{fmt.Sprintf("group_id=%d&subgroup_id=%d&warehouse_id=%d&q=arroz&below_minimum=1", root, child, wh), 1},
		{fmt.Sprintf("group_id=%d&subgroup_id=%d", child, child), 0},
		{fmt.Sprintf("subgroup_id=%d&warehouse_id=%d", child, other), 0},
		{fmt.Sprintf("group_id=%d&offset=1", root), 0},
	} {
		rr := authReq(a, "GET", "/api/stock?"+tc.params, nil, u, "")
		var got struct{ Items []json.RawMessage }
		if rr.Code != 200 || json.Unmarshal(rr.Body.Bytes(), &got) != nil || len(got.Items) != tc.want {
			t.Fatalf("%s: %d %s", tc.params, rr.Code, rr.Body.String())
		}
	}
	if rr := authReq(a, "GET", "/api/stock?group_id=-1", nil, u, ""); rr.Code != 400 {
		t.Fatalf("invalid filter: %d", rr.Code)
	}
	create := func(name string, parent int64, want int) {
		rr := authReq(a, "POST", "/api/admin/groups", map[string]any{"name": name, "parent_id": parent}, u, "")
		if rr.Code != want {
			t.Fatalf("create %s: %d %s", name, rr.Code, rr.Body.String())
		}
	}
	create("Teste novo grupo", 0, 201)
	create(" teste NOVO grupo ", 0, 409)
	create("Teste filho", root, 201)
	create("Teste neto", child, 409)
}
