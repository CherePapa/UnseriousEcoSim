package simulation

import (
	"math"
	"strings"
	"testing"
)

func divine28Engine(t *testing.T, deity string, chosen bool, scenario string) (*Engine, *Country, *Tile) {
	t.Helper()
	e := NewEngine(42)
	e.EventsByEra = map[Era][]RandomEvent{}
	e.EnableGodModeWithOptions(deity, chosen, scenario)
	id := e.CountryIDs()[0]
	c := e.Countries[id]
	return e, c, e.CapitalTile(c)
}

func TestDivine28NewDeitiesPassives(t *testing.T) {
	// Солнцеликий: пророчества −20%, каждые 10 дней +0,25 благочестия всем.
	se, _, _ := divine28Engine(t, "sun", false, "sandbox")
	prophet := mustPower(t, "prophet")
	if cost := se.DivinePowerCost(prophet); cost != 52 {
		t.Errorf("sun prophet cost = %v, want 52", cost)
	}
	cS := se.Countries[se.CountryIDs()[0]]
	se.Divine.Piety[cS.ID] = 50
	se.Divine.LastPrayerDay = 9 // чтобы не генерировать молитвы
	se.Time = 10
	se.processDivine()
	if got, want := se.Divine.Piety[cS.ID], 50+0.25-0.5; math.Abs(got-want) > 1e-6 {
		t.Errorf("sun piety drift = %v, want %v", got, want)
	}
	// Для сравнения: Громовержец без пассивки роста даёт 49.5.
	te, _, _ := divine28Engine(t, "thunderer", false, "sandbox")
	cT := te.Countries[te.CountryIDs()[0]]
	te.Divine.Piety[cT.ID] = 50
	te.Divine.LastPrayerDay = 9
	te.Time = 10
	te.processDivine()
	if got := te.Divine.Piety[cT.ID]; math.Abs(got-49.5) > 1e-6 {
		t.Errorf("thunderer piety drift = %v, want 49.5", got)
	}

	// Морской Владыка: дождь даёт 55 пшеницы, награда за молитвы +25%.
	sea, sc, stile := divine28Engine(t, "sea", false, "sandbox")
	sea.Divine.Faith = 1000
	wheatBefore := resourceQuantity(sc, "wheat")
	if _, err := sea.CastDivinePower("rain", stile.Q, stile.R); err != nil {
		t.Fatalf("sea rain: %v", err)
	}
	if got := resourceQuantity(sc, "wheat") - wheatBefore; got < 55-1e-6 {
		t.Errorf("sea rain wheat = +%v, want +55", got)
	}
	// Награда за молитву: блокируем награды заповедей и заслуг, чтобы измерить чистое +25%.
	sea2, sc2, stile2 := divine28Engine(t, "sea", false, "sandbox")
	d2 := sea2.Divine
	d2.Faith = 1000
	d2.FaithEarned = 150
	for _, cmd := range divineCommandmentDefs {
		d2.CommandmentsDone = append(d2.CommandmentsDone, cmd.ID)
	}
	for _, f := range divineFeatDefs {
		d2.FeatsDone = append(d2.FeatsDone, f.ID)
	}
	d2.LastPrayerDay = 1
	sea2.Time = 1
	d2.Prayers = []DivinePrayer{{
		ID: "p-sea", CountryID: sc2.ID, CountryName: sc2.Name, Need: "harvest", PowerID: "harvest",
		Title: "Хлеба насущного!", Q: stile2.Q, R: stile2.R, CreatedDay: 1, ExpiresDay: 31,
		RewardFaith: 15, PenaltyPiety: 4,
	}}
	earnedBefore := d2.FaithEarned
	if _, err := sea2.AnswerDivinePrayer("p-sea"); err != nil {
		t.Fatalf("sea answer prayer: %v", err)
	}
	if got, want := d2.FaithEarned-earnedBefore, 18.8; math.Abs(got-want) > 0.05 {
		t.Errorf("sea prayer reward = +%v, want +%v (+25%% of 15)", got, want)
	}

	// Тихий Жнец: штраф благочестия ×0,7, ропот от кар ×0,8, +10% веры при ропоте 40+.
	de, dc, dtile := divine28Engine(t, "death", false, "sandbox")
	de.Divine.Faith = 1000
	de.Divine.Piety[dc.ID] = 50
	if _, err := de.CastDivinePower("eclipse", dtile.Q, dtile.R); err != nil {
		t.Fatalf("death eclipse: %v", err)
	}
	if got, want := de.Divine.Piety[dc.ID], 50-8*0.7; math.Abs(got-want) > 1e-6 {
		t.Errorf("death curse piety = %v, want %v", got, want)
	}
	if got, want := de.Divine.Wrath, 8*0.8; math.Abs(got-want) > 1e-6 {
		t.Errorf("death curse wrath = %v, want %v", got, want)
	}
	de.Time = 7
	de.Divine.Wrath = 0
	low := de.DivineFaithPerDay()
	de.Divine.Wrath = 45
	high := de.DivineFaithPerDay()
	// 1.10 (пассивка) × 0.9667 (штраф ропота 45) ≈ 1.063
	if high <= low*1.05 {
		t.Errorf("death faith at wrath 45 = %v, want > 1.05 × %v", high, low)
	}
	// У Громовержца такого бонуса нет.
	te2, _, _ := divine28Engine(t, "thunderer", false, "sandbox")
	te2.Time = 7
	te2.Divine.Wrath = 0
	tLow := te2.DivineFaithPerDay()
	te2.Divine.Wrath = 45
	tHigh := te2.DivineFaithPerDay()
	if tHigh >= tLow {
		t.Errorf("thunderer faith must drop with wrath: low=%v high=%v", tLow, tHigh)
	}
}

func TestDivine28RivalAndChosen(t *testing.T) {
	e, c, _ := divine28Engine(t, "great_goose", true, "golden_path")
	d := e.Divine
	if d.RivalDeity == "" || d.RivalDeity == "great_goose" {
		t.Fatalf("rival deity not assigned: %q", d.RivalDeity)
	}
	if d.RivalFavor != DivineRivalStartFavor {
		t.Errorf("rival start favor = %v, want %v", d.RivalFavor, DivineRivalStartFavor)
	}
	if !d.ChosenPeopleEnabled || d.ChosenCountryID != "" {
		t.Errorf("chosen people flags wrong: enabled=%v chosen=%q", d.ChosenPeopleEnabled, d.ChosenCountryID)
	}
	// Соперник снижает доход веры: 0 → 100 даёт ×0.6.
	e.Time = 7
	d.RivalFavor = 0
	full := e.DivineFaithPerDay()
	d.RivalFavor = 100
	penalized := e.DivineFaithPerDay()
	if math.Abs(penalized-full*0.6) > 0.02 {
		t.Errorf("rival 100 income = %v, want 0.6 × %v", penalized, full)
	}
	d.RivalFavor = 15

	// Избранный народ: +10 благочестия, +5 смеха, +5 к влиянию соперника.
	d.Piety[c.ID] = 20
	d.RivalFavor = 15
	laughBefore := c.LaughPoints
	if err := e.ChooseChosenPeople(c.ID); err != nil {
		t.Fatalf("ChooseChosenPeople: %v", err)
	}
	if d.ChosenCountryID != c.ID {
		t.Errorf("chosen country = %q, want %q", d.ChosenCountryID, c.ID)
	}
	if math.Abs(d.Piety[c.ID]-30) > 1e-6 {
		t.Errorf("chosen piety = %v, want 30", d.Piety[c.ID])
	}
	if c.LaughPoints != laughBefore+5 {
		t.Errorf("chosen laugh = %v, want %v", c.LaughPoints, laughBefore+5)
	}
	if math.Abs(d.RivalFavor-20) > 1e-6 {
		t.Errorf("rival favor after chosen = %v, want 20", d.RivalFavor)
	}
	if err := e.ChooseChosenPeople(c.ID); err == nil {
		t.Error("second chosen people pick must fail")
	}
	// Избранный народ усиливает доход веры.
	e.Time = 7
	d.RivalFavor = 0
	for id := range d.Piety {
		d.Piety[id] = 50
	}
	withChosen := e.DivineFaithPerDay()
	d.ChosenCountryID = ""
	withoutChosen := e.DivineFaithPerDay()
	if withChosen <= withoutChosen*1.02 {
		t.Errorf("chosen people must boost faith: with=%v without=%v", withChosen, withoutChosen)
	}

	// Без опции избранный народ выбрать нельзя.
	e2, c2, _ := divine28Engine(t, "great_goose", false, "sandbox")
	if err := e2.ChooseChosenPeople(c2.ID); err == nil || !strings.Contains(err.Error(), "не был включён") {
		t.Errorf("chosen people without option must fail: %v", err)
	}
	// Сценарий "chosen" автоматически включает опцию.
	e3, _, _ := divine28Engine(t, "great_goose", false, "chosen")
	if !e3.Divine.ChosenPeopleEnabled {
		t.Error("scenario chosen must enable chosen people")
	}

	// Соперник раз в 20 дней нашёптывает сомнение (не избранному народу).
	e4, c4, _ := divine28Engine(t, "great_goose", true, "rivalry")
	e4.ChooseChosenPeople(c4.ID)
	for id, p := range e4.Divine.Piety {
		if id == c4.ID {
			e4.Divine.Piety[id] = 50
		} else {
			e4.Divine.Piety[id] = 50
			_ = p
		}
	}
	e4.Divine.RivalFavor = 15
	e4.Divine.RivalLastActDay = 0
	e4.Divine.LastPrayerDay = 21 // без генерации молитв
	e4.Time = 21                 // не кратно 10 — без дрейфа благочестия
	e4.processDivine()
	if math.Abs(e4.Divine.RivalFavor-18) > 1e-6 {
		t.Errorf("rival favor after act = %v, want 18", e4.Divine.RivalFavor)
	}
	if math.Abs(e4.Divine.Piety[c4.ID]-50) > 1e-6 {
		t.Errorf("rival must not target chosen people: %v", e4.Divine.Piety[c4.ID])
	}
	dropped := 0
	for id, p := range e4.Divine.Piety {
		if id != c4.ID && p < 50-1e-6 {
			dropped++
			// 2 + 15/50 = 2.3
			if math.Abs(p-(50-2.3)) > 1e-6 {
				t.Errorf("rival act drop = %v, want 2.3", 50-p)
			}
		}
	}
	if dropped != 1 {
		t.Errorf("rival act must target exactly one non-chosen country, dropped=%d", dropped)
	}
	if e4.Divine.RivalLastActDay != 21 {
		t.Errorf("rival last act day = %d, want 21", e4.Divine.RivalLastActDay)
	}

	// Божественный диспут: −25 к влиянию соперника; при переходе через 10 даёт +40 веры.
	de, dc, _ := divine28Engine(t, "great_goose", false, "sandbox")
	de.Divine.Faith = 1000
	de.Divine.FaithEarned = 600 // ранг «Божок»
	de.Divine.RivalFavor = 40
	earnedBefore := de.Divine.FaithEarned
	msg, err := de.CastDivinePower("dispute", -500, -500)
	if err != nil {
		t.Fatalf("dispute: %v", err)
	}
	if math.Abs(de.Divine.RivalFavor-15) > 1e-6 {
		t.Errorf("dispute rival favor = %v, want 15", de.Divine.RivalFavor)
	}
	if !strings.Contains(strings.ToLower(msg), "диспут") || de.Divine.PowerCasts["dispute"] != 1 {
		t.Errorf("dispute message/counter wrong: %q casts=%d", msg, de.Divine.PowerCasts["dispute"])
	}
	_ = dc
	// Переход через порог 10 даёт +40 веры.
	de2, _, _ := divine28Engine(t, "great_goose", false, "sandbox")
	de2.Divine.Faith = 1000
	de2.Divine.FaithEarned = 600
	de2.Divine.RivalFavor = 30
	earned2 := de2.Divine.FaithEarned
	if _, err := de2.CastDivinePower("dispute", -500, -500); err != nil {
		t.Fatalf("dispute 2: %v", err)
	}
	if math.Abs(de2.Divine.RivalFavor-5) > 1e-6 {
		t.Errorf("dispute 2 rival favor = %v, want 5", de2.Divine.RivalFavor)
	}
	if de2.Divine.FaithEarned-earned2 < 40 {
		t.Errorf("dispute threshold bonus missing: +%v, want >= 40", de2.Divine.FaithEarned-earned2)
	}
	_ = earnedBefore
}

func TestDivine28Scenarios(t *testing.T) {
	if len(DivineScenarios()) != 6 {
		t.Errorf("scenarios = %d, want 6", len(DivineScenarios()))
	}
	if NormalizeDivineScenario("nonsense") != "sandbox" || DivineScenarioTitle("rivalry") != "Спор богов" {
		t.Errorf("scenario normalization/title wrong")
	}

	// golden_path: все страны с благочестием 60+ и «Золотой век».
	e, _, _ := divine28Engine(t, "great_goose", false, "golden_path")
	d := e.Divine
	d.LastPrayerDay = 1
	e.Time = 2
	for id := range d.Piety {
		d.Piety[id] = 65
	}
	d.Faith = 5000
	d.FaithEarned = 5000
	if _, err := e.CastDivinePower("golden_age", -500, -500); err != nil {
		t.Fatalf("golden_age: %v", err)
	}
	if d.ScenarioResult != "won" || d.ScenarioEndDay != 2 {
		t.Errorf("golden_path scenario result = %q day=%d, want won/2", d.ScenarioResult, d.ScenarioEndDay)
	}
	title, text := DivineScenarioResultInfo("golden_path", "won")
	if title == "" || text == "" {
		t.Error("golden_path result info empty")
	}
	e.DismissDivineScenario()
	if !d.ScenarioDismissed {
		t.Error("DismissDivineScenario must mark dismissed")
	}

	// doomsday: 8 обычных сил и «Конец света».
	e2, _, _ := divine28Engine(t, "great_goose", false, "doomsday")
	d2 := e2.Divine
	d2.LastPrayerDay = 1
	e2.Time = 2
	normal := 0
	for _, p := range divinePowerDefs {
		if p.Category != "final" && normal < 8 {
			d2.UsedPowers[p.ID] = true
			normal++
		}
	}
	d2.Faith = 5000
	d2.FaithEarned = 5000
	if _, err := e2.CastDivinePower("apocalypse", -500, -500); err != nil {
		t.Fatalf("apocalypse: %v", err)
	}
	if d2.ScenarioResult != "won" {
		t.Errorf("doomsday scenario result = %q, want won (progress: %s)", d2.ScenarioResult, mustScenarioText(e2))
	}

	// rivalry: влияние соперника ≤ 10 и ранг «Абсолют».
	e3, _, _ := divine28Engine(t, "great_goose", false, "rivalry")
	d3 := e3.Divine
	d3.LastPrayerDay = 1
	e3.Time = 2
	d3.RivalFavor = 10
	d3.FaithEarned = 5000
	e3.processDivine()
	if d3.ScenarioResult != "won" {
		t.Errorf("rivalry scenario result = %q, want won", d3.ScenarioResult)
	}

	// chosen: избранный народ с благочестием 90+ и «Абсолют».
	e4, c4, _ := divine28Engine(t, "sun", false, "chosen")
	d4 := e4.Divine
	if !d4.ChosenPeopleEnabled {
		t.Fatal("chosen scenario must enable chosen people")
	}
	if err := e4.ChooseChosenPeople(c4.ID); err != nil {
		t.Fatalf("ChooseChosenPeople: %v", err)
	}
	d4.LastPrayerDay = 1
	e4.Time = 2
	d4.Piety[c4.ID] = 92
	d4.FaithEarned = 5000
	e4.processDivine()
	if d4.ScenarioResult != "won" {
		t.Errorf("chosen scenario result = %q, want won (progress: %s)", d4.ScenarioResult, mustScenarioText(e4))
	}

	// Просрочка сценария: к 301-му дню — поражение.
	e5, _, _ := divine28Engine(t, "great_goose", false, "rivalry")
	d5 := e5.Divine
	d5.LastPrayerDay = 301
	d5.RivalFavor = 50
	d5.FaithEarned = 0
	e5.Time = 301
	e5.processDivine()
	if d5.ScenarioResult != "lost" || d5.ScenarioEndDay != 301 {
		t.Errorf("expired scenario result = %q day=%d, want lost/301", d5.ScenarioResult, d5.ScenarioEndDay)
	}
	title, text = DivineScenarioResultInfo("rivalry", "lost")
	if title == "" || text == "" {
		t.Error("lost result info empty")
	}
	// Песочница никогда не завершается.
	e6, _, _ := divine28Engine(t, "great_goose", false, "sandbox")
	e6.Divine.LastPrayerDay = 500
	e6.Divine.RivalFavor = 90
	e6.Time = 500
	e6.processDivine()
	if e6.Divine.ScenarioResult != "" {
		t.Errorf("sandbox must not have result, got %q", e6.Divine.ScenarioResult)
	}
}

func mustScenarioText(e *Engine) string {
	_, _, text := DivineScenarioProgress(e, e.Divine)
	return text
}
