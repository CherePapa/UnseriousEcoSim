package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestSaveLoadPreservesDynastyAndUnions: «Корона и кровь» (0.13) переживает
// сохранение и загрузку: династии, наследники, претенденты, унии и притязания.
func TestSaveLoadPreservesDynastyAndUnions(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(2026)
	ids := engine.CountryIDs()
	engine.PlayerCountry = ids[0]
	engine.EnsureDynasties()
	a := engine.Countries[ids[0]]
	a.Ruler.Legitimacy = 77
	a.Ruler.Spouse = "Княжна Тестовая"
	a.DynastyPrestige = 66
	a.Heirs[0].Upbringing = "sage"
	a.Heirs[0].Quirk = "philosopher"
	a.Pretenders = append(a.Pretenders, &simulation.Pretender{
		ID: "P-test", Name: "Тёмный Претендент", House: "Теневы", Origin: "bastard", Claim: 55, Plot: 42, Support: 30,
	})
	for i := 0; i < 5; i++ {
		engine.Tick()
	}
	engine.ChangeRelations(ids[0], ids[1], 100)
	engine.Unions = []*simulation.PersonalUnion{{
		ID: "U1", SeniorID: ids[0], JuniorID: ids[1], Since: 50, Integration: 30, Tribute: 1.5,
	}}
	engine.UnionSeq = 1
	engine.ThroneClaims = []*simulation.ThroneClaim{{Claimant: ids[0], Target: ids[2], Since: 55}}
	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	loaded, err := store.LoadGame(name)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	la, lb := loaded.Countries[ids[0]], loaded.Countries[ids[1]]
	if la == nil || lb == nil {
		t.Fatal("countries lost on load")
	}
	if !la.DynastyReady || la.Ruler.Legitimacy != 77 || la.DynastyPrestige != 66 || la.Ruler.Spouse != "Княжна Тестовая" {
		t.Errorf("dynasty fields lost: ready=%v ruler=%+v prestige=%d", la.DynastyReady, la.Ruler, la.DynastyPrestige)
	}
	if len(la.Heirs) == 0 || la.Heirs[0].Upbringing != "sage" || la.Heirs[0].Quirk != "philosopher" {
		t.Errorf("heirs lost: %+v", la.Heirs)
	}
	if simulation.PretenderByID(la, "P-test") == nil || simulation.PretenderByID(la, "P-test").Plot != 42 {
		t.Errorf("pretender lost: %+v", la.Pretenders)
	}
	if len(loaded.Unions) != 1 || loaded.Unions[0].ID != "U1" || loaded.Unions[0].Integration != 30 || loaded.UnionSeq != 1 {
		t.Errorf("unions lost: %+v seq=%d", loaded.Unions, loaded.UnionSeq)
	}
	if len(loaded.ThroneClaims) != 1 || loaded.ThroneClaims[0].Target != ids[2] {
		t.Errorf("throne claims lost: %+v", loaded.ThroneClaims)
	}
	if loaded.Rules != simulation.DefaultWorldRules() {
		t.Errorf("rules after load = %+v", loaded.Rules)
	}
}

// TestLoadMigratesLegacy20Save: сейв 20.0 без династических полей загружается,
// а «нравы мира» сохраняются; унии и притязания пустые.
func TestLoadMigratesLegacy20Save(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(2026)
	engine.PlayerCountry = engine.CountryIDs()[0]
	engine.Rules = simulation.WorldRules{Aggression: simulation.AggressionAggressive, EventRate: 150, DilemmaRate: 100, ResearchRate: 100}
	for i := 0; i < 10; i++ {
		engine.Tick()
	}
	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("read save: %v", err)
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatalf("unmarshal save: %v", err)
	}
	obj["version"] = "20.0"
	delete(obj, "unions")
	delete(obj, "union_seq")
	delete(obj, "throne_claims")
	if countries, ok := obj["countries"].(map[string]any); ok {
		for _, v := range countries {
			if c, ok := v.(map[string]any); ok {
				delete(c, "dynasty_ready")
				delete(c, "heirs")
				delete(c, "pretenders")
				delete(c, "regency")
				delete(c, "election")
				if ruler, ok := c["ruler"].(map[string]any); ok {
					delete(ruler, "legitimacy")
					delete(ruler, "age")
					delete(ruler, "age_days")
					delete(ruler, "reign_days")
				}
			}
		}
	}
	legacyRaw, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		t.Fatalf("marshal legacy: %v", err)
	}
	const legacyName = "ecosim_legacy20.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatalf("write legacy: %v", err)
	}
	loaded, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy 20.0: %v", err)
	}
	if len(loaded.Unions) != 0 || len(loaded.ThroneClaims) != 0 {
		t.Errorf("legacy 20.0 must start without unions/claims: %+v %+v", loaded.Unions, loaded.ThroneClaims)
	}
	if loaded.Rules.Aggression != simulation.AggressionAggressive || loaded.Rules.EventRate != 150 {
		t.Errorf("legacy 20.0 rules lost: %+v", loaded.Rules)
	}
	c := loaded.Countries[loaded.PlayerCountry]
	if c == nil || c.Ruler == nil {
		t.Fatal("legacy 20.0 lost ruler")
	}
	// Старый правитель без поля legitimacy считается обычным (60).
	if c.Ruler.Legitimacy != 0 || c.Ruler.LegitimacyValue() != simulation.LegitimacyDefault {
		t.Errorf("legacy ruler legitimacy = %d (%d), want default %d", c.Ruler.Legitimacy, c.Ruler.LegitimacyValue(), simulation.LegitimacyDefault)
	}
	// Династия оживает детерминированно, без ГПСЧ.
	loaded.EnsureDynasties()
	if !c.DynastyReady || len(c.Heirs) == 0 || c.Ruler.LegitimacyValue() < 1 {
		t.Errorf("dynasty did not initialize on legacy save: ready=%v heirs=%d", c.DynastyReady, len(c.Heirs))
	}
	if got := c.Ruler.LegitimacyValue(); got < 55 || got > 80 {
		t.Errorf("legacy ruler legitimacy after ensure = %d, want reasonable default", got)
	}
}
