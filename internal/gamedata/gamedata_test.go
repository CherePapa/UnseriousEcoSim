package gamedata

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestEmbeddedWorldGen(t *testing.T) {
	data, err := LoadWorldGen()
	if err != nil {
		t.Fatalf("LoadWorldGen: %v", err)
	}
	if len(data.NameStems) < 10 || len(data.NameEndings) < 5 {
		t.Errorf("name banks are too small: %d stems, %d endings", len(data.NameStems), len(data.NameEndings))
	}
	if len(data.Templates) < 5 {
		t.Fatalf("expected at least 5 country templates, got %d", len(data.Templates))
	}
	seen := map[string]bool{}
	for _, tpl := range data.Templates {
		if seen[tpl.ID] {
			t.Errorf("duplicate template id %q", tpl.ID)
		}
		seen[tpl.ID] = true
		if tpl.Title == "" || tpl.Description == "" {
			t.Errorf("template %q must have title and description", tpl.ID)
		}
		if tpl.PopulationMin < 5000 || tpl.PopulationMax > 20000 {
			t.Errorf("template %q: population %d..%d outside the intended 5-20k range", tpl.ID, tpl.PopulationMin, tpl.PopulationMax)
		}
		if tpl.StartTilesMin < 1 || tpl.StartTilesMax > 3 {
			t.Errorf("template %q: start tiles %d..%d outside 1..3", tpl.ID, tpl.StartTilesMin, tpl.StartTilesMax)
		}
		if len(tpl.Resources) == 0 {
			t.Errorf("template %q has no resources", tpl.ID)
		}
	}
}

const validWorldGen = `{
	"name_stems": ["Вал", "Кор"],
	"name_endings": ["ия", "ланд"],
	"templates": [{
		"id": "t1", "title": "Тест", "description": "Описание", "weight": 1,
		"start_tiles_min": 1, "start_tiles_max": 3,
		"population_min": 1000, "population_max": 2000,
		"gdp_per_capita_min": 8, "gdp_per_capita_max": 12,
		"treasury_min": 100, "treasury_max": 500,
		"resources": {"wheat": 100}
	}]
}`

func TestLoadWorldGenFSParsesValid(t *testing.T) {
	fsys := fstest.MapFS{"countries/templates.json": {Data: []byte(validWorldGen)}}
	data, err := LoadWorldGenFS(fsys, "countries/templates.json")
	if err != nil {
		t.Fatalf("LoadWorldGenFS: %v", err)
	}
	if len(data.Templates) != 1 || data.Templates[0].ID != "t1" {
		t.Fatalf("unexpected templates: %+v", data.Templates)
	}
}

func TestLoadWorldGenFSRejectsInvalid(t *testing.T) {
	cases := []struct {
		name string
		data string
	}{
		{"bad json", `{`},
		{"empty stems", strings.Replace(validWorldGen, `"name_stems": ["Вал", "Кор"]`, `"name_stems": []`, 1)},
		{"empty stem part", strings.Replace(validWorldGen, `"name_stems": ["Вал", "Кор"]`, `"name_stems": ["Вал", " "]`, 1)},
		{"empty endings", strings.Replace(validWorldGen, `"name_endings": ["ия", "ланд"]`, `"name_endings": []`, 1)},
		{"no templates", strings.Replace(validWorldGen, `"templates": [{`, `"templates": []}, {"x": [{`, 1)},
		{"empty id", strings.Replace(validWorldGen, `"id": "t1"`, `"id": ""`, 1)},
		{"empty title", strings.Replace(validWorldGen, `"title": "Тест"`, `"title": ""`, 1)},
		{"empty description", strings.Replace(validWorldGen, `"description": "Описание"`, `"description": ""`, 1)},
		{"zero weight", strings.Replace(validWorldGen, `"weight": 1`, `"weight": 0`, 1)},
		{"bad start tiles", strings.Replace(validWorldGen, `"start_tiles_max": 3`, `"start_tiles_max": 4`, 1)},
		{"inverted start tiles", strings.Replace(validWorldGen, `"start_tiles_min": 1, "start_tiles_max": 3`, `"start_tiles_min": 3, "start_tiles_max": 1`, 1)},
		{"bad population range", strings.Replace(validWorldGen, `"population_min": 1000, "population_max": 2000`, `"population_min": 3000, "population_max": 2000`, 1)},
		{"zero gdp per capita", strings.Replace(validWorldGen, `"gdp_per_capita_min": 8`, `"gdp_per_capita_min": 0`, 1)},
		{"negative treasury", strings.Replace(validWorldGen, `"treasury_min": 100`, `"treasury_min": -1`, 1)},
		{"empty resources", strings.Replace(validWorldGen, `"resources": {"wheat": 100}`, `"resources": {}`, 1)},
		{"zero resource", strings.Replace(validWorldGen, `"resources": {"wheat": 100}`, `"resources": {"wheat": 0}`, 1)},
		{"unknown field", strings.Replace(validWorldGen, `"weight": 1`, `"weight": 1, "wight": 2`, 1)},
		{"duplicate id", `{
			"name_stems": ["Вал"], "name_endings": ["ия"],
			"templates": [
				{"id":"t1","title":"А","description":"x","weight":1,"start_tiles_min":1,"start_tiles_max":1,"population_min":1000,"population_max":1000,"gdp_per_capita_min":1,"gdp_per_capita_max":1,"treasury_min":0,"treasury_max":0,"resources":{"wheat":1}},
				{"id":"t1","title":"Б","description":"y","weight":1,"start_tiles_min":1,"start_tiles_max":1,"population_min":1000,"population_max":1000,"gdp_per_capita_min":1,"gdp_per_capita_max":1,"treasury_min":0,"treasury_max":0,"resources":{"wheat":1}}
			]
		}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fsys := fstest.MapFS{"countries/templates.json": {Data: []byte(tc.data)}}
			if _, err := LoadWorldGenFS(fsys, "countries/templates.json"); err == nil {
				t.Fatalf("expected validation error for %s", tc.name)
			}
		})
	}
}

func TestEmbeddedTribes(t *testing.T) {
	data, err := LoadTribes()
	if err != nil {
		t.Fatalf("LoadTribes: %v", err)
	}
	if len(data.Prefixes) < 5 || len(data.Nouns) < 5 {
		t.Errorf("expected rich name lists, got %d prefixes and %d nouns", len(data.Prefixes), len(data.Nouns))
	}
	if len(data.Traits) < 4 {
		t.Errorf("expected at least 4 tribe traits, got %d", len(data.Traits))
	}
	for _, trait := range data.Traits {
		if trait.Title == "" || trait.Description == "" {
			t.Errorf("trait %q must have title and description", trait.ID)
		}
	}
}

func TestLoadTribesFSRejectsInvalid(t *testing.T) {
	valid := `{"prefixes":["Дикие"],"nouns":["волки"],
		"traits":[{"id":"warlike","title":"Воинственные","description":"x","weight":1,"strength_mult":1,"population_mult":1}]}`

	cases := []struct {
		name string
		data string
	}{
		{"bad json", `{`},
		{"no prefixes", strings.Replace(valid, `"prefixes":["Дикие"]`, `"prefixes":[]`, 1)},
		{"no nouns", strings.Replace(valid, `"nouns":["волки"]`, `"nouns":[]`, 1)},
		{"no traits", strings.Replace(valid, `"traits":[{"id":"warlike","title":"Воинственные","description":"x","weight":1,"strength_mult":1,"population_mult":1}]`, `"traits":[]`, 1)},
		{"zero weight", strings.Replace(valid, `"weight":1`, `"weight":0`, 1)},
		{"zero strength", strings.Replace(valid, `"strength_mult":1`, `"strength_mult":0`, 1)},
		{"zero population mult", strings.Replace(valid, `"population_mult":1`, `"population_mult":0`, 1)},
		{"empty trait id", strings.Replace(valid, `"id":"warlike"`, `"id":""`, 1)},
		{"empty trait title", strings.Replace(valid, `"title":"Воинственные"`, `"title":""`, 1)},
		{"unknown field", strings.Replace(valid, `"weight":1`, `"weight":1,"wight":2`, 1)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fsys := fstest.MapFS{"tribes/tribes.json": {Data: []byte(tc.data)}}
			if _, err := LoadTribesFS(fsys, "tribes/tribes.json"); err == nil {
				t.Fatalf("expected validation error for %s, got nil", tc.name)
			}
		})
	}
}

func TestLoadTribesFSRejectsDuplicateTrait(t *testing.T) {
	data := `{"prefixes":["Дикие"],"nouns":["волки"],
		"traits":[
			{"id":"warlike","title":"Воинственные","description":"x","weight":1,"strength_mult":1,"population_mult":1},
			{"id":"warlike","title":"Ещё раз","description":"y","weight":1,"strength_mult":1,"population_mult":1}
		]}`
	fsys := fstest.MapFS{"tribes/tribes.json": {Data: []byte(data)}}
	if _, err := LoadTribesFS(fsys, "tribes/tribes.json"); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("expected duplicate trait error, got %v", err)
	}
}
