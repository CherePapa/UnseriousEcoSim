package gamedata

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestEmbeddedLaws(t *testing.T) {
	data, err := LoadLaws()
	if err != nil {
		t.Fatalf("LoadLaws: %v", err)
	}
	if len(data.Laws) < 10 {
		t.Fatalf("expected at least 10 laws, got %d", len(data.Laws))
	}
	seen := map[string]bool{}
	for _, law := range data.Laws {
		if seen[law.ID] {
			t.Errorf("duplicate law id %q", law.ID)
		}
		seen[law.ID] = true
		if law.Name == "" || law.Description == "" || law.Group == "" {
			t.Errorf("invalid law: %+v", law)
		}
		if law.Days < 1 {
			t.Errorf("law %s: days must be >= 1", law.ID)
		}
	}
	for _, id := range []string{"law_free_trade", "law_protectionism", "law_war_tax", "law_public_schools"} {
		found := false
		for _, law := range data.Laws {
			if law.ID == id {
				found = true
			}
		}
		if !found {
			t.Errorf("expected law %q", id)
		}
	}
}

func TestLoadLawsFSRejectsInvalid(t *testing.T) {
	valid := `{"laws":[{"id":"l","name":"Закон","description":"x","group":"g","cost":10,"days":5}]}`
	cases := []struct {
		name string
		data string
	}{
		{"bad json", `{`},
		{"empty list", `{"laws":[]}`},
		{"empty name", strings.Replace(valid, `"name":"Закон"`, `"name":""`, 1)},
		{"empty id", strings.Replace(valid, `"id":"l"`, `"id":""`, 1)},
		{"empty group", strings.Replace(valid, `"group":"g"`, `"group":""`, 1)},
		{"zero days", strings.Replace(valid, `"days":5`, `"days":0`, 1)},
		{"unknown era", strings.Replace(valid, `"days":5`, `"days":5,"min_era":"space"`, 1)},
		{"unknown field", strings.Replace(valid, `"days":5`, `"days":5,"luck":1`, 1)},
		{"duplicate id", `{"laws":[
			{"id":"l","name":"Закон","description":"x","group":"g","cost":10,"days":5},
			{"id":"l","name":"Закон 2","description":"y","group":"g","cost":10,"days":5}
		]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fsys := fstest.MapFS{"laws/laws.json": {Data: []byte(tc.data)}}
			if _, err := LoadLawsFS(fsys, "laws/laws.json"); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}
