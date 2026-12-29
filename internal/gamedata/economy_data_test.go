package gamedata

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestEmbeddedGoods(t *testing.T) {
	goods, err := LoadGoods()
	if err != nil {
		t.Fatalf("LoadGoods: %v", err)
	}
	if len(goods) < 7 {
		t.Fatalf("expected at least 7 goods, got %d", len(goods))
	}
	index := map[string]Good{}
	for _, good := range goods {
		if good.ID == "" || good.Name == "" || good.Price <= 0 || good.ReferenceStock <= 0 {
			t.Errorf("invalid good: %+v", good)
		}
		index[good.ID] = good
	}
	for _, id := range []string{"wheat", "wood", "wool", "iron", "coal", "oil", "tea", "tools", "cloth"} {
		if _, ok := index[id]; !ok {
			t.Errorf("expected good %q in registry", id)
		}
	}
	if index["tools"].Name != "Инструменты" {
		t.Errorf("tools name = %q", index["tools"].Name)
	}
}

func TestEmbeddedBuildings(t *testing.T) {
	buildings, err := LoadBuildings()
	if err != nil {
		t.Fatalf("LoadBuildings: %v", err)
	}
	if len(buildings) < 5 {
		t.Fatalf("expected at least 5 buildings, got %d", len(buildings))
	}
	byID := map[string]Building{}
	for _, b := range buildings {
		byID[b.ID] = b
		if len(b.Outputs) == 0 || len(b.Cost) == 0 || b.BuildDays < 1 {
			t.Errorf("invalid building %+v", b)
		}
	}
	if _, ok := byID["farm"]; !ok {
		t.Error("expected farm building")
	}
	if byID["oil_derrick"].Era != "bronze" {
		t.Errorf("oil derrick era = %q, want bronze", byID["oil_derrick"].Era)
	}
}

func TestLoadGoodsFSRejectsInvalid(t *testing.T) {
	valid := `{"goods":[{"id":"wheat","name":"Пшеница","price":10,"category":"food","reference_stock":500}]}`
	cases := []struct {
		name string
		data string
	}{
		{"bad json", `{`},
		{"empty goods", `{"goods":[]}`},
		{"empty name", strings.Replace(valid, `"name":"Пшеница"`, `"name":""`, 1)},
		{"empty id", strings.Replace(valid, `"id":"wheat"`, `"id":""`, 1)},
		{"zero price", strings.Replace(valid, `"price":10`, `"price":0`, 1)},
		{"negative price", strings.Replace(valid, `"price":10`, `"price":-5`, 1)},
		{"zero reference stock", strings.Replace(valid, `"reference_stock":500`, `"reference_stock":0`, 1)},
		{"missing reference stock", strings.Replace(valid, `,"reference_stock":500`, ``, 1)},
		{"unknown field", strings.Replace(valid, `"category":"food"`, `"category":"food","colour":"red"`, 1)},
		{"duplicate id", `{"goods":[
			{"id":"wheat","name":"Пшеница","price":10,"category":"food","reference_stock":500},
			{"id":"wheat","name":"Дубль","price":11,"category":"food","reference_stock":500}
		]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fsys := fstest.MapFS{"goods/goods.json": {Data: []byte(tc.data)}}
			if _, err := LoadGoodsFS(fsys, "goods/goods.json"); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}

func TestLoadBuildingsFSRejectsInvalid(t *testing.T) {
	valid := `{"buildings":[{"id":"farm","name":"Ферма","description":"x","cost":{"wood":15},
		"build_days":10,"outputs":{"wheat":5}}]}`
	cases := []struct {
		name string
		data string
	}{
		{"bad json", `{`},
		{"empty buildings", `{"buildings":[]}`},
		{"empty name", strings.Replace(valid, `"name":"Ферма"`, `"name":""`, 1)},
		{"empty id", strings.Replace(valid, `"id":"farm"`, `"id":""`, 1)},
		{"zero build days", strings.Replace(valid, `"build_days":10`, `"build_days":0`, 1)},
		{"empty cost", strings.Replace(valid, `"cost":{"wood":15}`, `"cost":{}`, 1)},
		{"empty outputs", strings.Replace(valid, `"outputs":{"wheat":5}`, `"outputs":{}`, 1)},
		{"zero output amount", strings.Replace(valid, `"outputs":{"wheat":5}`, `"outputs":{"wheat":0}`, 1)},
		{"negative cost amount", strings.Replace(valid, `"cost":{"wood":15}`, `"cost":{"wood":-1}`, 1)},
		{"negative input amount", strings.Replace(valid, `"build_days":10`, `"build_days":10,"inputs":{"iron":-2}`, 1)},
		{"unknown era", strings.Replace(valid, `"build_days":10`, `"build_days":10,"era":"space"`, 1)},
		{"unknown field", strings.Replace(valid, `"build_days":10`, `"build_days":10,"days":1`, 1)},
		{"duplicate id", `{"buildings":[
			{"id":"farm","name":"Ферма","description":"x","cost":{"wood":15},"build_days":10,"outputs":{"wheat":5}},
			{"id":"farm","name":"Ферма 2","description":"y","cost":{"wood":15},"build_days":10,"outputs":{"wheat":6}}
		]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fsys := fstest.MapFS{"buildings/buildings.json": {Data: []byte(tc.data)}}
			if _, err := LoadBuildingsFS(fsys, "buildings/buildings.json"); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}
