package gamedata

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestEmbeddedTechs(t *testing.T) {
	techs, err := LoadTechs()
	if err != nil {
		t.Fatalf("LoadTechs: %v", err)
	}
	if len(techs) < 8 {
		t.Fatalf("expected a meaningful tech tree, got %d technologies", len(techs))
	}
	byID := map[string]Tech{}
	for _, tech := range techs {
		byID[tech.ID] = tech
		if tech.Cost <= 0 || tech.Name == "" || tech.Description == "" {
			t.Errorf("invalid tech: %+v", tech)
		}
	}
	for _, id := range []string{"fire", "stone_tools", "pottery", "bronze_working", "steam_engine"} {
		if _, ok := byID[id]; !ok {
			t.Errorf("expected technology %q", id)
		}
	}
	if byID["bronze_working"].SetsEra != "bronze" {
		t.Errorf("bronze_working sets_era = %q, want bronze", byID["bronze_working"].SetsEra)
	}
	if byID["steam_engine"].SetsEra != "industrial" {
		t.Errorf("steam_engine sets_era = %q, want industrial", byID["steam_engine"].SetsEra)
	}
	if len(byID["steam_engine"].RequiresMutations) == 0 {
		t.Error("steam_engine must require a mutation")
	}
}

func TestEmbeddedMutations(t *testing.T) {
	mutations, err := LoadMutations()
	if err != nil {
		t.Fatalf("LoadMutations: %v", err)
	}
	if len(mutations) < 3 {
		t.Fatalf("expected at least 3 mutations, got %d", len(mutations))
	}
	byID := map[string]Mutation{}
	for _, m := range mutations {
		byID[m.ID] = m
		if m.Chance < 1 || m.Chance > 100 {
			t.Errorf("mutation %s: chance %d out of range", m.ID, m.Chance)
		}
		if m.Description == "" {
			t.Errorf("mutation %s: description is required", m.ID)
		}
	}
	for _, id := range []string{"dense_bones", "wool_skin", "iron_lungs"} {
		if _, ok := byID[id]; !ok {
			t.Errorf("expected mutation %q", id)
		}
	}
	if len(byID["iron_lungs"].Requires.Buildings) == 0 || len(byID["iron_lungs"].Requires.Resources) == 0 {
		t.Error("iron_lungs must depend on a building and a resource")
	}
}

func TestLoadTechsFSRejectsInvalid(t *testing.T) {
	valid := `{"technologies":[{"id":"fire","name":"Огонь","description":"x","era":"stone","cost":25,
		"modifiers":{"production":{"wheat":0.1}}}]}`
	cases := []struct {
		name string
		data string
	}{
		{"bad json", `{`},
		{"empty list", `{"technologies":[]}`},
		{"empty name", strings.Replace(valid, `"name":"Огонь"`, `"name":""`, 1)},
		{"empty id", strings.Replace(valid, `"id":"fire"`, `"id":""`, 1)},
		{"zero cost", strings.Replace(valid, `"cost":25`, `"cost":0`, 1)},
		{"unknown era", strings.Replace(valid, `"era":"stone"`, `"era":"space"`, 1)},
		{"unknown sets era", strings.Replace(valid, `"cost":25`, `"cost":25,"sets_era":"space"`, 1)},
		{"empty requirement", strings.Replace(valid, `"cost":25`, `"cost":25,"requires":[""]`, 1)},
		{"zero modifier", strings.Replace(valid, `"wheat":0.1`, `"wheat":0`, 1)},
		{"too negative modifier", strings.Replace(valid, `"wheat":0.1`, `"wheat":-1.5`, 1)},
		{"unknown field", strings.Replace(valid, `"cost":25`, `"cost":25,"price":1`, 1)},
		{"duplicate id", `{"technologies":[
			{"id":"fire","name":"Огонь","description":"x","era":"stone","cost":25},
			{"id":"fire","name":"Огонь 2","description":"y","era":"stone","cost":30}
		]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fsys := fstest.MapFS{"techs/techs.json": {Data: []byte(tc.data)}}
			if _, err := LoadTechsFS(fsys, "techs/techs.json"); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}

func TestLoadMutationsFSRejectsInvalid(t *testing.T) {
	valid := `{"mutations":[{"id":"iron_lungs","name":"Железные лёгкие","description":"x","chance":8,
		"requires":{"techs":["bronze_working"]},"modifiers":{"army_mult":0.1}}]}`
	cases := []struct {
		name string
		data string
	}{
		{"bad json", `{`},
		{"empty list", `{"mutations":[]}`},
		{"empty name", strings.Replace(valid, `"name":"Железные лёгкие"`, `"name":""`, 1)},
		{"empty id", strings.Replace(valid, `"id":"iron_lungs"`, `"id":""`, 1)},
		{"empty description", strings.Replace(valid, `"description":"x"`, `"description":""`, 1)},
		{"zero chance", strings.Replace(valid, `"chance":8`, `"chance":0`, 1)},
		{"chance over 100", strings.Replace(valid, `"chance":8`, `"chance":101`, 1)},
		{"no conditions", strings.Replace(valid, `"requires":{"techs":["bronze_working"]}`, `"requires":{}`, 1)},
		{"unknown era", strings.Replace(valid, `"techs":["bronze_working"]`, `"techs":["bronze_working"],"era":"space"`, 1)},
		{"negative resource", strings.Replace(valid, `"techs":["bronze_working"]`, `"techs":["bronze_working"],"resources":{"coal":-5}`, 1)},
		{"negative population", strings.Replace(valid, `"techs":["bronze_working"]`, `"techs":["bronze_working"],"min_population":-1`, 1)},
		{"unknown field", strings.Replace(valid, `"chance":8`, `"chance":8,"luck":1`, 1)},
		{"duplicate id", `{"mutations":[
			{"id":"m","name":"М","description":"x","chance":5,"requires":{"techs":["fire"]}},
			{"id":"m","name":"М2","description":"y","chance":5,"requires":{"techs":["fire"]}}
		]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fsys := fstest.MapFS{"mutations/mutations.json": {Data: []byte(tc.data)}}
			if _, err := LoadMutationsFS(fsys, "mutations/mutations.json"); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}
