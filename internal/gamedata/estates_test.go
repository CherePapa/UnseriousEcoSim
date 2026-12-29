package gamedata

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestEmbeddedEstates(t *testing.T) {
	data, err := LoadEstates()
	if err != nil {
		t.Fatalf("LoadEstates: %v", err)
	}
	if len(data.Estates) != 6 {
		t.Errorf("expected 6 estates, got %d", len(data.Estates))
	}
	if len(data.Privileges) < 8 {
		t.Errorf("expected at least 8 privileges, got %d", len(data.Privileges))
	}
	if len(data.Governments) < 4 {
		t.Errorf("expected at least 4 governments, got %d", len(data.Governments))
	}
	for _, est := range data.Estates {
		if len(est.Wants) == 0 {
			t.Errorf("estate %q has no wants", est.ID)
		}
		if est.BaseShare <= 0 {
			t.Errorf("estate %q has zero base_share", est.ID)
		}
	}
	for _, p := range data.Privileges {
		if len(p.Loyalty) == 0 && p.Modifiers.ArmyMult == 0 && p.Modifiers.ResearchMult == 0 &&
			p.Modifiers.TradeMult == 0 && len(p.Modifiers.Production) == 0 {
			t.Errorf("privilege %q has no effects", p.ID)
		}
	}
}

const validEstatesJSON = `{
	"estates": [{
		"id": "a", "name": "Сословие", "description": "x", "base_share": 1.0, "loyalty_start": 50,
		"wants": [{"description": "власть", "government": ["g1"]}]
	}],
	"privileges": [{
		"id": "p", "name": "Привилегия", "description": "x", "estate": "a",
		"loyalty": {"a": 1}, "modifiers": {"trade_mult": 0.1}
	}],
	"governments": [{
		"id": "g1", "name": "Правление", "description": "x", "weight": 1, "estate_bias": {"a": 1}
	}]
}`

func TestLoadEstatesFSParsesValid(t *testing.T) {
	fsys := fstest.MapFS{"estates/estates.json": {Data: []byte(validEstatesJSON)}}
	data, err := LoadEstatesFS(fsys, "estates/estates.json")
	if err != nil {
		t.Fatalf("LoadEstatesFS: %v", err)
	}
	if len(data.Estates) != 1 || len(data.Privileges) != 1 || len(data.Governments) != 1 {
		t.Fatalf("unexpected data: %+v", data)
	}
}

func TestLoadEstatesFSRejectsInvalid(t *testing.T) {
	cases := []struct {
		name string
		data string
	}{
		{"bad json", `{`},
		{"no estates", strings.Replace(validEstatesJSON, `"estates": [{`, `"estates": [], "x": [{`, 1)},
		{"empty estate id", strings.Replace(validEstatesJSON, `"id": "a"`, `"id": ""`, 1)},
		{"empty estate name", strings.Replace(validEstatesJSON, `"name": "Сословие"`, `"name": ""`, 1)},
		{"zero share", strings.Replace(validEstatesJSON, `"base_share": 1.0`, `"base_share": 0`, 1)},
		{"shares do not sum to 1", strings.Replace(validEstatesJSON, `"base_share": 1.0`, `"base_share": 0.5`, 1)},
		{"loyalty out of range", strings.Replace(validEstatesJSON, `"loyalty_start": 50`, `"loyalty_start": 150`, 1)},
		{"want without condition", strings.Replace(validEstatesJSON, `{"description": "власть", "government": ["g1"]}`, `{"description": "власть"}`, 1)},
		{"want without description", strings.Replace(validEstatesJSON, `"description": "власть"`, `"description": ""`, 1)},
		{"want unknown government", strings.Replace(validEstatesJSON, `"government": ["g1"]`, `"government": ["nope"]`, 1)},
		{"want unknown privilege", strings.Replace(validEstatesJSON, `{"description": "власть", "government": ["g1"]}`, `{"description": "w", "privilege": "nope"}`, 1)},
		{"want resource without amount", strings.Replace(validEstatesJSON, `{"description": "власть", "government": ["g1"]}`, `{"description": "w", "resource": "wheat"}`, 1)},
		{"duplicate estate", `{
			"estates": [
				{"id":"a","name":"А","description":"x","base_share":0.5,"loyalty_start":50,"wants":[{"description":"w","government":["g1"]}]},
				{"id":"a","name":"Б","description":"x","base_share":0.5,"loyalty_start":50,"wants":[{"description":"w","government":["g1"]}]}
			],
			"privileges": [],
			"governments": [{"id":"g1","name":"Г","description":"x","weight":1}]
		}`},
		{"duplicate privilege", `{
			"estates": [{"id":"a","name":"А","description":"x","base_share":1,"loyalty_start":50,"wants":[{"description":"w","government":["g1"]}]}],
			"privileges": [
				{"id":"p","name":"П","description":"x","estate":"a"},
				{"id":"p","name":"П2","description":"y","estate":"a"}
			],
			"governments": [{"id":"g1","name":"Г","description":"x","weight":1}]
		}`},
		{"privilege unknown estate", strings.Replace(validEstatesJSON, `"estate": "a"`, `"estate": "nope"`, 1)},
		{"privilege unknown government", strings.Replace(validEstatesJSON, `"estate": "a",`, `"estate": "a", "allowed_governments": ["nope"],`, 1)},
		{"privilege unknown loyalty estate", strings.Replace(validEstatesJSON, `"loyalty": {"a": 1}`, `"loyalty": {"nope": 1}`, 1)},
		{"privilege bad modifier", strings.Replace(validEstatesJSON, `"trade_mult": 0.1`, `"trade_mult": -2`, 1)},
		{"no governments", strings.Replace(validEstatesJSON, `"governments": [{`, `"governments": [], "y": [{`, 1)},
		{"empty government id", strings.Replace(validEstatesJSON, `"id": "g1"`, `"id": ""`, 1)},
		{"zero government weight", strings.Replace(validEstatesJSON, `"weight": 1`, `"weight": 0`, 1)},
		{"government unknown estate bias", strings.Replace(validEstatesJSON, `"estate_bias": {"a": 1}`, `"estate_bias": {"nope": 1}`, 1)},
		{"government empty name", strings.Replace(validEstatesJSON, `"name": "Правление"`, `"name": ""`, 1)},
		{"unknown field", strings.Replace(validEstatesJSON, `"weight": 1`, `"weight": 1, "might": 2`, 1)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fsys := fstest.MapFS{"estates/estates.json": {Data: []byte(tc.data)}}
			if _, err := LoadEstatesFS(fsys, "estates/estates.json"); err == nil {
				t.Fatalf("expected validation error for %s", tc.name)
			}
		})
	}
}
