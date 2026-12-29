package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	engine := simulation.NewEngine(99)
	ids := engine.CountryIDs()
	playerID, otherID := ids[0], ids[1]
	player := engine.Countries[playerID]
	other := engine.Countries[otherID]
	playerName, playerColor := player.Name, player.Color

	// Ставим ферму на первый гекс страны игрока: здание и очередь стройки
	// тоже должны пережить сохранение/загрузку.
	homeTile := engine.World.TilesByOwner(playerID)[0]
	player.Resources["wood"] = &simulation.Resource{Name: "Дерево", Price: 15, Quantity: 100}
	if err := engine.QueueBuilding(playerID, homeTile.Q, homeTile.R, "farm"); err != nil {
		t.Fatalf("QueueBuilding: %v", err)
	}
	for i := 0; i < 120; i++ {
		engine.Tick()
	}
	if len(homeTile.Buildings) == 0 {
		t.Fatal("farm was not built before saving")
	}
	want := player.Resources["wheat"].Quantity

	// Отмечаем торговый договор с первым племенем — он тоже должен пережить сохранение.
	for _, tile := range engine.World.Tiles {
		if tile.Tribe != nil {
			tile.Tribe.Trade = map[string]bool{playerID: true}
			break
		}
	}
	// Наука, мутации, эпоха и характер страны тоже сохраняются.
	player.Techs = []string{"fire", "stone_tools"}
	player.Mutations = []string{"dense_bones"}
	player.Research = "pottery"
	player.ResearchPoints = 17.5
	player.Era = simulation.EraBronze
	// Форма правления, сословия и привилегии тоже сохраняются.
	player.Privileges = append(player.Privileges, "church_schools")
	if len(player.Estates) > 0 {
		player.Estates[0].Loyalty = 77
	}
	// Атмосфера: смех, дилемма с отложенным эхом, веяние и дары племён.
	player.LaughPoints = 321.5
	player.PendingDilemma = "peasant_land"
	player.PendingEchoes = append(player.PendingEchoes, simulation.PendingEcho{Due: 999, ID: "communal_harvest"})
	player.TribeGifts = append(player.TribeGifts, "forest_ear")
	for _, def := range simulation.MemeCatalog() {
		if engine.StartMeme(playerID, def.ID) {
			break
		}
	}
	if len(engine.ActiveMemes(playerID)) == 0 {
		t.Fatal("no active meme before saving")
	}
	memesBefore := append([]*simulation.MemeState(nil), engine.Memes...)
	// Новые системы: законы, идеи, великие люди, дипломатия, кризисы, достижения.
	player.Laws = append(player.Laws, "law_free_trade")
	player.EnactingLaw = "law_war_tax"
	player.LawDaysLeft = 7
	player.Ideas = append(player.Ideas, "bronze_caravans")
	player.GreatPeople = append(player.GreatPeople, &simulation.GreatPerson{
		DefID: "gp_eureka", Name: "Архимед Изобретательный", Role: "Учёный", TicksLeft: 55,
	})
	player.Crises = append(player.Crises, &simulation.CrisisState{ID: "epidemic", Step: 1, Due: 500})
	player.Achievements = append(player.Achievements, "first_knowledge")
	player.Allies = append(player.Allies, otherID)
	player.TradePartners = append(player.TradePartners, otherID)
	player.Truces = map[string]int{otherID: 77}
	player.Relations = map[string]int{otherID: 42}
	player.CapitalQ, player.CapitalR, player.HasCapital = homeTile.Q, homeTile.R, true
	homeTile.Road = true
	homeTile.City = 2
	other.Allies = append(other.Allies, playerID)
	other.TradePartners = append(other.TradePartners, playerID)
	other.Truces = map[string]int{playerID: 77}
	other.Relations = map[string]int{playerID: 42}
	engine.Wars = []*simulation.WarState{{Attacker: playerID, Defender: otherID, StartedAt: 1, EndsAt: 50, Score: 12}}
	engine.WorldNews = append(engine.WorldNews, simulation.WorldNewsItem{Time: 3, Text: "Тестовая новость"})
	// Армии, их приказы и оккупация гексов тоже переживают сохранение.
	if len(engine.Armies) == 0 {
		t.Fatal("expected starting armies before saving")
	}
	engine.Armies[0].Q, engine.Armies[0].R = homeTile.Q, homeTile.R
	engine.Armies[0].Moving = true
	engine.Armies[0].Path = []simulation.TileCoord{{Q: homeTile.Q, R: homeTile.R}}
	engine.Armies[0].MoveDaysLeft = 2
	engine.Armies[0].Morale = 77
	occupiedTile := engine.World.TilesByOwner(otherID)[0]
	occupiedTile.Occupier = playerID
	occupiedTile.Occupation = 1
	occupiedTile.OccupationNeed = 3
	occupiedTile.Unrest = 65
	occupiedTile.UnrestStage = 1
	occupiedTile.FormerOwner = playerID
	// Война по-экохихински: бурчание, наглость, гусь, дань и гвардейский полк.
	player.WarWeariness = 42
	player.KitchenStage = 2
	player.Aggression = 17
	player.GooseDays = 9
	if player.Ruler != nil {
		player.Ruler.Epithet = "Дважды битый"
	}
	engine.Armies[0].Wins = 3
	engine.Tributes = []*simulation.Tribute{{From: playerID, To: otherID, Daily: 5.5, DaysLeft: 30}}
	// Живой рынок: настройки автоторговли, стакан, торговые пути и лента сделок.
	player.AutoTrade["wheat"] = false
	player.TradeTarget = map[string]float64{"wheat": 321}
	engine.Market["wheat"] = &simulation.MarketState{
		BuyVolume: 12, SellVolume: 7, Matched: 5, WorldBought: 7, WorldSold: 2,
		RouteVolume: 3, TradeValue: 123.5, Pressure: 0.4, PrevPrice: 9.5,
	}
	engine.TradeRoutes = []*simulation.TradeRoute{{
		ID: "R001", Owner: playerID, From: playerID, To: otherID, Good: "wheat",
		Volume: 4.5, Days: 7, Revenue: 42, LastQty: 4, LastPrice: 10,
	}}
	engine.TradeDeals = []simulation.TradeDeal{{Time: 1, Kind: "deal", From: playerID, To: otherID, Good: "wheat", Qty: 5, Price: 10}}
	engine.RouteSeq = 1
	// Игрок, рыночные цены и казна тоже переживают сохранение.
	engine.PlayerCountry = playerID
	other.Treasury = 1234.5
	pricesBefore := make(map[string]float64, len(engine.Prices))
	for key, value := range engine.Prices {
		pricesBefore[key] = value
	}

	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}

	loaded, err := store.LoadGame(name)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	if loaded.Time != engine.Time {
		t.Errorf("time: got %d, want %d", loaded.Time, engine.Time)
	}
	if len(loaded.Countries) != len(engine.Countries) {
		t.Fatalf("countries: got %d, want %d", len(loaded.Countries), len(engine.Countries))
	}
	loadedPlayer := loaded.Countries[playerID]
	if got := loadedPlayer.Resources["wheat"].Quantity; got != want {
		t.Errorf("wheat: got %v, want %v", got, want)
	}
	if loadedPlayer.Name != playerName {
		t.Errorf("name: got %q, want %q", loadedPlayer.Name, playerName)
	}
	if loadedPlayer.Color != playerColor {
		t.Errorf("color: got %q, want %q", loadedPlayer.Color, playerColor)
	}
	if loadedPlayer.Era != simulation.EraBronze {
		t.Errorf("era: got %v, want bronze", loadedPlayer.Era)
	}
	if loadedPlayer.Government != player.Government {
		t.Errorf("government: got %q, want %q", loadedPlayer.Government, player.Government)
	}
	if !reflect.DeepEqual(loadedPlayer.Estates, player.Estates) {
		t.Errorf("estates were not restored: got %+v, want %+v", loadedPlayer.Estates, player.Estates)
	}
	if !reflect.DeepEqual(loadedPlayer.Privileges, player.Privileges) {
		t.Errorf("privileges: got %v, want %v", loadedPlayer.Privileges, player.Privileges)
	}
	if !reflect.DeepEqual(loaded.World, engine.World) {
		t.Errorf("world map was not restored: got %d tiles, want %d", len(loaded.World.Tiles), len(engine.World.Tiles))
	}
	if !reflect.DeepEqual(loadedPlayer.Techs, player.Techs) {
		t.Errorf("techs: got %v, want %v", loadedPlayer.Techs, player.Techs)
	}
	if !reflect.DeepEqual(loadedPlayer.Mutations, player.Mutations) {
		t.Errorf("mutations: got %v, want %v", loadedPlayer.Mutations, player.Mutations)
	}
	if loadedPlayer.Research != player.Research || loadedPlayer.ResearchPoints != player.ResearchPoints {
		t.Errorf("research: got %q %.1f, want %q %.1f", loadedPlayer.Research, loadedPlayer.ResearchPoints, player.Research, player.ResearchPoints)
	}
	if loaded.PlayerCountry != playerID {
		t.Errorf("player country = %q, want %q", loaded.PlayerCountry, playerID)
	}
	if loaded.Countries[otherID].Treasury != 1234.5 {
		t.Errorf("other treasury = %v, want 1234.5", loaded.Countries[otherID].Treasury)
	}
	if loadedPlayer.LaughPoints != 321.5 {
		t.Errorf("laugh points = %v, want 321.5", loadedPlayer.LaughPoints)
	}
	if loadedPlayer.PendingDilemma != "peasant_land" {
		t.Errorf("pending dilemma = %q", loadedPlayer.PendingDilemma)
	}
	if !reflect.DeepEqual(loadedPlayer.PendingEchoes, player.PendingEchoes) {
		t.Errorf("pending echoes: got %+v, want %+v", loadedPlayer.PendingEchoes, player.PendingEchoes)
	}
	if !reflect.DeepEqual(loadedPlayer.TribeGifts, player.TribeGifts) {
		t.Errorf("tribe gifts: got %v, want %v", loadedPlayer.TribeGifts, player.TribeGifts)
	}
	if !reflect.DeepEqual(loaded.Memes, memesBefore) {
		t.Errorf("memes were not restored: got %+v, want %+v", loaded.Memes, memesBefore)
	}
	if len(loaded.Chronicle) == 0 {
		t.Error("chronicle was not restored")
	}
	if loadedPlayer.Ruler == nil || player.Ruler == nil || *loadedPlayer.Ruler != *player.Ruler {
		t.Errorf("ruler: got %+v, want %+v", loadedPlayer.Ruler, player.Ruler)
	}
	if !reflect.DeepEqual(loadedPlayer.Laws, player.Laws) || loadedPlayer.EnactingLaw != "law_war_tax" || loadedPlayer.LawDaysLeft != 7 {
		t.Errorf("laws not restored: %v enacting=%q days=%d", loadedPlayer.Laws, loadedPlayer.EnactingLaw, loadedPlayer.LawDaysLeft)
	}
	if !reflect.DeepEqual(loadedPlayer.Ideas, player.Ideas) {
		t.Errorf("ideas not restored: %v", loadedPlayer.Ideas)
	}
	if !reflect.DeepEqual(loadedPlayer.GreatPeople, player.GreatPeople) {
		t.Errorf("great people not restored: %+v", loadedPlayer.GreatPeople)
	}
	if !reflect.DeepEqual(loadedPlayer.Crises, player.Crises) {
		t.Errorf("crises not restored: %+v", loadedPlayer.Crises)
	}
	if !reflect.DeepEqual(loadedPlayer.Achievements, player.Achievements) {
		t.Errorf("achievements not restored: %v", loadedPlayer.Achievements)
	}
	if !reflect.DeepEqual(loadedPlayer.Allies, player.Allies) || !reflect.DeepEqual(loadedPlayer.TradePartners, player.TradePartners) {
		t.Errorf("diplomacy lists not restored: allies=%v partners=%v", loadedPlayer.Allies, loadedPlayer.TradePartners)
	}
	if loadedPlayer.Truces[otherID] != 77 || loadedPlayer.Relations[otherID] != 42 {
		t.Errorf("diplomacy maps not restored: truces=%v relations=%v", loadedPlayer.Truces, loadedPlayer.Relations)
	}
	if !loadedPlayer.HasCapital || loadedPlayer.CapitalQ != homeTile.Q || loadedPlayer.CapitalR != homeTile.R {
		t.Errorf("capital not restored: %+v", loadedPlayer)
	}
	loadedTile := loaded.World.TileAt(homeTile.Q, homeTile.R)
	if loadedTile == nil || !loadedTile.Road || loadedTile.City != 2 {
		t.Errorf("road/city not restored: %+v", loadedTile)
	}
	if len(loaded.Wars) != 1 || loaded.Wars[0].Score != 12 || len(loaded.WorldNews) != len(engine.WorldNews) {
		t.Errorf("wars/world news not restored: wars=%+v news=%d want %d", loaded.Wars, len(loaded.WorldNews), len(engine.WorldNews))
	}
	if len(loaded.WorldNews) == 0 || loaded.WorldNews[len(loaded.WorldNews)-1].Text != "Тестовая новость" {
		t.Errorf("world news content not restored: %+v", loaded.WorldNews)
	}
	if loaded.ArmySeq != engine.ArmySeq || !reflect.DeepEqual(loaded.Armies, engine.Armies) {
		t.Errorf("armies not restored: got %d (seq %d), want %d (seq %d)", len(loaded.Armies), loaded.ArmySeq, len(engine.Armies), engine.ArmySeq)
	}
	if loadedOcc := loaded.World.TileAt(occupiedTile.Q, occupiedTile.R); loadedOcc == nil ||
		loadedOcc.Occupier != playerID || loadedOcc.Occupation != 1 || loadedOcc.OccupationNeed != 3 ||
		loadedOcc.Unrest != 65 || loadedOcc.UnrestStage != 1 || loadedOcc.FormerOwner != playerID {
		t.Errorf("occupation/unrest not restored: %+v", loadedOcc)
	}
	if loadedPlayer.WarWeariness != 42 || loadedPlayer.KitchenStage != 2 || loadedPlayer.Aggression != 17 || loadedPlayer.GooseDays != 9 {
		t.Errorf("kitchen state not restored: weariness=%d stage=%d aggression=%d goose=%d",
			loadedPlayer.WarWeariness, loadedPlayer.KitchenStage, loadedPlayer.Aggression, loadedPlayer.GooseDays)
	}
	if loadedPlayer.Ruler == nil || loadedPlayer.Ruler.Epithet != "Дважды битый" {
		t.Errorf("ruler epithet not restored: %+v", loadedPlayer.Ruler)
	}
	if len(loaded.Tributes) != 1 || loaded.Tributes[0] == nil ||
		loaded.Tributes[0].From != playerID || loaded.Tributes[0].To != otherID ||
		loaded.Tributes[0].Daily != 5.5 || loaded.Tributes[0].DaysLeft != 30 {
		t.Errorf("tributes not restored: %+v", loaded.Tributes)
	}
	if len(loaded.Armies) == 0 || loaded.Armies[0].Wins != 3 {
		t.Errorf("army wins not restored: %+v", loaded.Armies)
	}
	if loadedPlayer.AutoTrade == nil || loadedPlayer.AutoTrade["wheat"] != false {
		t.Errorf("auto trade settings not restored: %+v", loadedPlayer.AutoTrade)
	}
	if loadedPlayer.TradeTarget["wheat"] != 321 {
		t.Errorf("trade target not restored: %+v", loadedPlayer.TradeTarget)
	}
	if st := loaded.Market["wheat"]; st == nil || st.BuyVolume != 12 || st.Matched != 5 || st.TradeValue != 123.5 || st.Pressure != 0.4 || st.PrevPrice != 9.5 {
		t.Errorf("market state not restored: %+v", st)
	}
	if len(loaded.TradeRoutes) != 1 || loaded.TradeRoutes[0] == nil || loaded.TradeRoutes[0].ID != "R001" ||
		loaded.TradeRoutes[0].Volume != 4.5 || loaded.TradeRoutes[0].Days != 7 || loaded.RouteSeq != 1 {
		t.Errorf("trade routes not restored: %+v seq=%d", loaded.TradeRoutes, loaded.RouteSeq)
	}
	if len(loaded.TradeDeals) != 1 || loaded.TradeDeals[0].From != playerID || loaded.TradeDeals[0].Qty != 5 || loaded.TradeDeals[0].Kind != "deal" {
		t.Errorf("trade deals not restored: %+v", loaded.TradeDeals)
	}
	// Сохранение под фиксированным именем (автосохранение).
	if err := store.SaveGameNamed(engine, "ecosim_autosave.json"); err != nil {
		t.Fatalf("SaveGameNamed: %v", err)
	}
	auto, err := store.LoadGame("ecosim_autosave.json")
	if err != nil || auto.Time != engine.Time {
		t.Errorf("autosave load: engine=%v err=%v", auto, err)
	}
	if err := store.SaveGameNamed(engine, "../evil.json"); err == nil {
		t.Error("SaveGameNamed must reject path traversal")
	}
	if !reflect.DeepEqual(loaded.Prices, pricesBefore) {
		t.Errorf("prices were not restored: got %v, want %v", loaded.Prices, pricesBefore)
	}
	// После загрузки события должны быть снова зарегистрированы.
	if len(loaded.EventsByEra[simulation.EraStone]) == 0 {
		t.Error("events were not initialized after load")
	}
	// Индекс владения пересобран: гексы страны на месте.
	if len(loaded.World.TilesByOwner(playerID)) == 0 {
		t.Error("owner index was not rebuilt after load")
	}
	// И загруженный движок должен спокойно тикать дальше.
	loaded.Tick()
}

func TestListSaveInfosAndDeleteSave(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(5)
	ids := engine.CountryIDs()
	engine.PlayerCountry = ids[0]
	engine.Time = 42
	engine.Countries[ids[0]].GDP = 123456
	if _, err := store.SaveGame(engine); err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	if err := store.SaveGameNamed(engine, "ecosim_autosave.json"); err != nil {
		t.Fatalf("SaveGameNamed: %v", err)
	}
	metas, err := store.ListSaveInfos()
	if err != nil {
		t.Fatalf("ListSaveInfos: %v", err)
	}
	if len(metas) != 2 {
		t.Fatalf("expected 2 save metas, got %d", len(metas))
	}
	foundAuto := false
	for _, meta := range metas {
		if !meta.Valid || meta.Version != CurrentVersion {
			t.Errorf("meta %q must be valid, got version %q", meta.FileName, meta.Version)
		}
		if meta.FileName == "ecosim_autosave.json" {
			foundAuto = true
			if meta.Time != 42 || meta.PlayerName == "" || meta.Era != "stone" || meta.GDP != 123456 {
				t.Errorf("unexpected autosave meta: %+v", meta)
			}
		}
	}
	if !foundAuto {
		t.Error("autosave meta not found")
	}
	if err := store.DeleteSave("ecosim_autosave.json"); err != nil {
		t.Fatalf("DeleteSave: %v", err)
	}
	if metas, _ := store.ListSaveInfos(); len(metas) != 1 {
		t.Errorf("after delete expected 1 save, got %d", len(metas))
	}
	for _, bad := range []string{"../evil.json", "sub/a.json", "notes.txt"} {
		if err := store.DeleteSave(bad); err == nil {
			t.Errorf("DeleteSave(%q) should fail", bad)
		}
	}
}

func TestLoadRejectsPathTraversal(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for _, name := range []string{"../secret.json", `..\secret.json`, "/etc/passwd", "sub/dir.json", "file.txt"} {
		if _, err := store.LoadGame(name); err == nil {
			t.Errorf("LoadGame(%q) should fail", name)
		}
	}
}

func TestLoadRejectsUnknownVersion(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	old := `{"version":"1.0","time":5,"countries":{"RUS":{"Name":"Россия","GDP":1}}}`
	if err := os.WriteFile(filepath.Join(dir, "ecosim_old.json"), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := store.LoadGame("ecosim_old.json"); err == nil || !strings.Contains(err.Error(), "version") {
		t.Fatalf("expected version error, got %v", err)
	}
}

func TestLoadMigratesLegacy12Save(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(5)
	engine.PlayerCountry = engine.CountryIDs()[0]
	engine.Time = 77
	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	// Превращаем свежий сейв в «старый» 12.0: без полей 0.5.
	path := filepath.Join(dir, name)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatal(err)
	}
	obj["version"] = LegacySaveVersion
	legacyRaw, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	legacyName := "ecosim_legacy12.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatal(err)
	}
	metas, err := store.ListSaveInfos()
	if err != nil {
		t.Fatalf("ListSaveInfos: %v", err)
	}
	found := false
	for _, m := range metas {
		if m.FileName != legacyName {
			continue
		}
		found = true
		if !m.Valid || !m.Legacy || m.Version != LegacySaveVersion {
			t.Errorf("legacy meta wrong: %+v", m)
		}
	}
	if !found {
		t.Fatal("legacy save meta not found")
	}
	loaded, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy 12.0: %v", err)
	}
	if loaded.Time != 77 || loaded.PlayerCountry != engine.PlayerCountry {
		t.Errorf("legacy load lost state: time=%d player=%q", loaded.Time, loaded.PlayerCountry)
	}
	c := loaded.Countries[loaded.PlayerCountry]
	if c == nil {
		t.Fatal("legacy load lost player country")
	}
	if len(c.Inventions) != 0 || c.Festival != "" || c.WonderOrder != nil {
		t.Errorf("legacy country must start with empty 0.5 fields: %+v", c)
	}
	// После миграции сохранение снова пишется в актуальной версии.
	saved, err := store.SaveGame(loaded)
	if err != nil {
		t.Fatalf("SaveGame after migration: %v", err)
	}
	raw, _ = os.ReadFile(filepath.Join(dir, saved))
	var check struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(raw, &check); err != nil || check.Version != CurrentVersion {
		t.Errorf("resaved version = %q (err %v), want %q", check.Version, err, CurrentVersion)
	}
}

func TestLoadMigratesLegacy13Save(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(7)
	engine.PlayerCountry = engine.CountryIDs()[0]
	engine.Time = 55
	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatal(err)
	}
	obj["version"] = "13.0"
	legacyRaw, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	legacyName := "ecosim_legacy13.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatal(err)
	}
	metas, err := store.ListSaveInfos()
	if err != nil {
		t.Fatalf("ListSaveInfos: %v", err)
	}
	for _, m := range metas {
		if m.FileName == legacyName && (!m.Valid || !m.Legacy || m.Version != "13.0") {
			t.Errorf("legacy 13 meta wrong: %+v", m)
		}
	}
	loaded, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy 13.0: %v", err)
	}
	if loaded.Time != 55 {
		t.Errorf("legacy 13 load lost time: %d", loaded.Time)
	}
	c := loaded.Countries[loaded.PlayerCountry]
	if c == nil || c.Loan != nil || c.CouncilApproved != 0 {
		t.Errorf("legacy 13 country must start with empty 0.6 fields: %+v", c)
	}
}

func TestLoadMigratesLegacy14Save(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(9)
	engine.PlayerCountry = engine.CountryIDs()[0]
	engine.Time = 111
	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatal(err)
	}
	obj["version"] = "14.0"
	legacyRaw, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	legacyName := "ecosim_legacy14.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatal(err)
	}
	metas, err := store.ListSaveInfos()
	if err != nil {
		t.Fatalf("ListSaveInfos: %v", err)
	}
	for _, m := range metas {
		if m.FileName == legacyName && (!m.Valid || !m.Legacy || m.Version != "14.0") {
			t.Errorf("legacy 14 meta wrong: %+v", m)
		}
	}
	loaded, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy 14.0: %v", err)
	}
	c := loaded.Countries[loaded.PlayerCountry]
	if c == nil || c.Court != nil || c.Expedition != nil || len(c.Relics) != 0 || c.SpySuccesses != 0 {
		t.Errorf("legacy 14 country must start with empty 0.7 fields: %+v", c)
	}
}

func TestLoadMigratesLegacy15Save(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(15)
	engine.PlayerCountry = engine.CountryIDs()[0]
	engine.Time = 140
	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatal(err)
	}
	obj["version"] = "15.0"
	// 15.0 ещё не знала о Великом конгрессе, вассалах и браках.
	for _, key := range []string{"congress", "congress_next", "congress_number", "congress_resolutions", "congress_history"} {
		delete(obj, key)
	}
	if countries, ok := obj["countries"].(map[string]any); ok {
		for _, rawC := range countries {
			c, ok := rawC.(map[string]any)
			if !ok {
				continue
			}
			for _, key := range []string{"overlord", "vassal_integration", "royal_ties", "marriage_cooldown", "congress_votes", "congress_wins", "annexed_vassals"} {
				delete(c, key)
			}
		}
	}
	legacyRaw, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	legacyName := "ecosim_legacy15.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatal(err)
	}
	metas, err := store.ListSaveInfos()
	if err != nil {
		t.Fatalf("ListSaveInfos: %v", err)
	}
	for _, m := range metas {
		if m.FileName == legacyName && (!m.Valid || !m.Legacy || m.Version != "15.0") {
			t.Errorf("legacy 15 meta wrong: %+v", m)
		}
	}
	loaded, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy 15.0: %v", err)
	}
	if loaded.Time != 140 || loaded.Congress != nil || len(loaded.CongressResolutions) != 0 || len(loaded.CongressHistory) != 0 {
		t.Errorf("legacy 15 must start with empty 0.8 congress state: time=%d congress=%+v", loaded.Time, loaded.Congress)
	}
	if loaded.CongressNext != loaded.Time+30 {
		t.Errorf("legacy 15 congress_next = %d, want %d", loaded.CongressNext, loaded.Time+30)
	}
	c := loaded.Countries[loaded.PlayerCountry]
	if c == nil || c.Overlord != "" || len(c.RoyalTies) != 0 || c.MarriageCooldown != 0 || c.CongressVotes != 0 || c.AnnexedVassals != 0 {
		t.Errorf("legacy 15 country must start with empty 0.8 fields: %+v", c)
	}
	// Тик после загрузки не должен падать на пустом состоянии 0.8.
	loaded.Tick()
	if _, err := store.SaveGame(loaded); err != nil {
		t.Fatalf("resave legacy 15: %v", err)
	}
	saves, err := store.ListGameSaves()
	if err != nil {
		t.Fatalf("ListGameSaves: %v", err)
	}
	upgraded := false
	for _, s := range saves {
		rawSave, err := os.ReadFile(filepath.Join(dir, s))
		if err != nil {
			continue
		}
		var check struct {
			Version string `json:"version"`
		}
		if json.Unmarshal(rawSave, &check) == nil && check.Version == CurrentVersion {
			upgraded = true
			break
		}
	}
	if !upgraded {
		t.Errorf("legacy 15 resave must upgrade to %q, saves=%v", CurrentVersion, saves)
	}
}

func TestLoadMigratesLegacy16Save(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(16)
	engine.PlayerCountry = engine.CountryIDs()[0]
	engine.Time = 88
	owner := engine.Countries[engine.PlayerCountry]
	var cityTile *simulation.Tile
	for _, tile := range engine.World.TilesByOwner(owner.ID) {
		if tile.Terrain != simulation.TerrainSea {
			cityTile = tile
			break
		}
	}
	if cityTile == nil {
		t.Fatal("player has no land tile")
	}
	cityTile.City = 2
	cityTile.CityName = ""
	cityTile.CityProsperity = 0
	cityTile.CitySpecialty = ""
	cityTile.CityBuildings = nil
	cityTile.CityBuilding = ""
	cityTile.CityBuildingDays = 0
	q, r := cityTile.Q, cityTile.R
	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatal(err)
	}
	obj["version"] = "16.0"
	if world, ok := obj["world"].(map[string]any); ok {
		if tiles, ok := world["tiles"].([]any); ok {
			for _, rawTile := range tiles {
				m, ok := rawTile.(map[string]any)
				if !ok {
					continue
				}
				for _, key := range []string{"city_name", "city_prosperity", "city_specialty", "city_buildings", "city_building", "city_building_days"} {
					delete(m, key)
				}
			}
		}
	}
	legacyRaw, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	legacyName := "ecosim_legacy16.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatal(err)
	}
	metas, err := store.ListSaveInfos()
	if err != nil {
		t.Fatalf("ListSaveInfos: %v", err)
	}
	for _, m := range metas {
		if m.FileName == legacyName && (!m.Valid || !m.Legacy || m.Version != "16.0") {
			t.Errorf("legacy 16 meta wrong: %+v", m)
		}
	}
	loaded, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy 16.0: %v", err)
	}
	loadedCity := loaded.World.TileAt(q, r)
	if loadedCity == nil || loadedCity.City != 2 {
		t.Fatalf("legacy 16 city lost: %+v", loadedCity)
	}
	if loadedCity.CityName == "" {
		t.Error("legacy 16 city must receive a name on load")
	}
	if loadedCity.CityProsperity != simulation.CityProsperityDefault {
		t.Errorf("legacy 16 city prosperity = %d, want %d", loadedCity.CityProsperity, simulation.CityProsperityDefault)
	}
	if loadedCity.CitySpecialty != "" || len(loadedCity.CityBuildings) != 0 {
		t.Errorf("legacy 16 city must start without 0.9 specialty/buildings: %+v", loadedCity)
	}
	if _, err := store.SaveGame(loaded); err != nil {
		t.Fatalf("resave legacy 16: %v", err)
	}
	upgraded := false
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		rawSave, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		var check struct {
			Version string `json:"version"`
		}
		if json.Unmarshal(rawSave, &check) == nil && check.Version == CurrentVersion {
			upgraded = true
			break
		}
	}
	if !upgraded {
		t.Errorf("legacy 16 resave must upgrade to %q", CurrentVersion)
	}
}

func TestLoadMigratesLegacy17Save(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(17)
	engine.PlayerCountry = engine.CountryIDs()[0]
	engine.Time = 150
	owner := engine.Countries[engine.PlayerCountry]
	owner.Treasury = 500
	engine.EnsureCouncilProposals(owner)
	if len(owner.CouncilProposals) == 0 {
		t.Fatal("test setup: expected active council proposals before saving")
	}
	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatal(err)
	}
	obj["version"] = "17.0"
	if countries, ok := obj["countries"].(map[string]any); ok {
		for _, rawC := range countries {
			c, ok := rawC.(map[string]any)
			if !ok {
				continue
			}
			for _, key := range []string{"council_petitions", "council_proposals", "council_proposal_seq"} {
				delete(c, key)
			}
		}
	}
	// 17.0 ещё не знала рек — убираем маску рек у гексов.
	if world, ok := obj["world"].(map[string]any); ok {
		if tiles, ok := world["tiles"].([]any); ok {
			for _, rawTile := range tiles {
				if m, ok := rawTile.(map[string]any); ok {
					delete(m, "river_mask")
				}
			}
		}
	}
	legacyRaw, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	legacyName := "ecosim_legacy17.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatal(err)
	}
	metas, err := store.ListSaveInfos()
	if err != nil {
		t.Fatalf("ListSaveInfos: %v", err)
	}
	for _, m := range metas {
		if m.FileName == legacyName && (!m.Valid || !m.Legacy || m.Version != "17.0") {
			t.Errorf("legacy 17 meta wrong: %+v", m)
		}
	}
	loaded, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy 17.0: %v", err)
	}
	c := loaded.Countries[loaded.PlayerCountry]
	if c == nil {
		t.Fatal("legacy 17 lost player country")
	}
	if len(c.CouncilProposals) != 0 || c.CouncilPetitions != 0 || c.CouncilProposalSeq != 0 {
		t.Errorf("legacy 17 must start with empty 0.10 petition state: %+v", c.CouncilProposals)
	}
	// В живой партии петиции должны появиться при первом же тике/запросе.
	c.Treasury = 500
	loaded.EnsureCouncilProposals(c)
	if len(c.CouncilProposals) == 0 {
		t.Error("legacy 17 must receive council petitions in a live game")
	}
	// Старый сейв без рек получает реки по рельефу при загрузке.
	loadedRivers := 0
	for _, tile := range loaded.World.Tiles {
		if tile.RiverMask != 0 {
			loadedRivers++
		}
	}
	if loadedRivers == 0 {
		t.Error("legacy 17 world must receive rivers on load")
	}
	if _, err := store.SaveGame(loaded); err != nil {
		t.Fatalf("resave legacy 17: %v", err)
	}
	upgraded := false
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		rawSave, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		var check struct {
			Version string `json:"version"`
		}
		if json.Unmarshal(rawSave, &check) == nil && check.Version == CurrentVersion {
			upgraded = true
			break
		}
	}
	if !upgraded {
		t.Errorf("legacy 17 resave must upgrade to %q", CurrentVersion)
	}
}

func TestLoadMigratesLegacy18Save(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(18)
	engine.PlayerCountry = engine.CountryIDs()[0]
	engine.Time = 210
	ids := engine.CountryIDs()
	owner := engine.Countries[engine.PlayerCountry]
	owner.BattlesWon, owner.GooseShouts, owner.PyrrhicWins, owner.OutnumberedWins = 2, 1, 1, 2
	engine.BattleSeq = 3
	engine.Battles = []*simulation.Battle{{
		ID: "battle-3", Q: 0, R: 0, AttackerID: ids[0], DefenderID: ids[1],
		StartedAt: 200, Days: 2, Round: 2, MaxDays: 7,
		AttackerTactic: simulation.BattleTacticAssault, DefenderTactic: simulation.BattleTacticEntrench,
	}}
	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatal(err)
	}
	obj["version"] = "18.0"
	delete(obj, "battles")
	delete(obj, "battle_seq")
	if countries, ok := obj["countries"].(map[string]any); ok {
		for _, rawC := range countries {
			c, ok := rawC.(map[string]any)
			if !ok {
				continue
			}
			for _, key := range []string{"battles_won", "goose_shouts", "pyrrhic_wins", "outnumbered_wins"} {
				delete(c, key)
			}
		}
	}
	legacyRaw, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	legacyName := "ecosim_legacy18.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatal(err)
	}
	metas, err := store.ListSaveInfos()
	if err != nil {
		t.Fatalf("ListSaveInfos: %v", err)
	}
	for _, m := range metas {
		if m.FileName == legacyName && (!m.Valid || !m.Legacy || m.Version != "18.0") {
			t.Errorf("legacy 18 meta wrong: %+v", m)
		}
	}
	loaded, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy 18.0: %v", err)
	}
	if len(loaded.Battles) != 0 || loaded.BattleSeq != 0 {
		t.Errorf("legacy 18 must start without active battles: %+v seq=%d", loaded.Battles, loaded.BattleSeq)
	}
	c := loaded.Countries[loaded.PlayerCountry]
	if c == nil || c.BattlesWon != 0 || c.GooseShouts != 0 || c.PyrrhicWins != 0 || c.OutnumberedWins != 0 {
		t.Errorf("legacy 18 country battle counters must be zero: %+v", c)
	}
	if _, err := store.SaveGame(loaded); err != nil {
		t.Fatalf("resave legacy 18: %v", err)
	}
	upgraded := false
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		rawSave, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		var check struct {
			Version string `json:"version"`
		}
		if json.Unmarshal(rawSave, &check) == nil && check.Version == CurrentVersion {
			upgraded = true
			break
		}
	}
	if !upgraded {
		t.Errorf("legacy 18 resave must upgrade to %q", CurrentVersion)
	}
}

func TestLoadToleratesUTF8BOM(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	name, err := store.SaveGame(simulation.NewEngine(5))
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	bomName := "ecosim_bom.json"
	if err := os.WriteFile(filepath.Join(dir, bomName), append([]byte{0xEF, 0xBB, 0xBF}, raw...), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.LoadGame(bomName)
	if err != nil {
		t.Fatalf("LoadGame with BOM: %v", err)
	}
	if loaded.Time != 0 || len(loaded.World.Tiles) == 0 {
		t.Errorf("unexpected loaded engine: time=%d tiles=%d", loaded.Time, len(loaded.World.Tiles))
	}
}

func TestLoadRejectsSaveWithoutWorld(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	noWorld := `{"version":"12.0","time":5,"countries":{}}`
	if err := os.WriteFile(filepath.Join(dir, "ecosim_noworld.json"), []byte(noWorld), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := store.LoadGame("ecosim_noworld.json"); err == nil || !strings.Contains(err.Error(), "world") {
		t.Fatalf("expected world error, got %v", err)
	}
}

func TestSaveLeavesNoTempFiles(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := store.SaveGame(simulation.NewEngine(1)); err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected exactly 1 file, got %d", len(entries))
	}
}

func TestListGameSavesFiltersAndSortsNewestFirst(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for _, name := range []string{"ecosim_2026-01-01_10-00-00.json", "ecosim_2026-02-01_10-00-00.json", "country_RUS.json", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	saves, err := store.ListGameSaves()
	if err != nil {
		t.Fatalf("ListGameSaves: %v", err)
	}
	if len(saves) != 2 {
		t.Fatalf("expected 2 game saves, got %v", saves)
	}
	if saves[0] != "ecosim_2026-02-01_10-00-00.json" || saves[1] != "ecosim_2026-01-01_10-00-00.json" {
		t.Errorf("saves not sorted newest first: %v", saves)
	}
}

func TestListSavesSorted(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for _, name := range []string{"b.json", "a.json", "note.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	saves, err := store.ListSaves()
	if err != nil {
		t.Fatalf("ListSaves: %v", err)
	}
	if len(saves) != 2 || saves[0] != "a.json" || saves[1] != "b.json" {
		t.Fatalf("unexpected saves: %v", saves)
	}
}
