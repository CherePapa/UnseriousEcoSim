// Package gamedata содержит встроенные (вшитые в бинарник) игровые данные:
// стартовые страны и, в дальнейшем, товары, постройки и технологии.
package gamedata

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"
)

//go:embed countries/*.json
var embeddedCountries embed.FS

//go:embed tribes/tribes.json
var embeddedTribes embed.FS

//go:embed goods/goods.json
var embeddedGoods embed.FS

//go:embed buildings/buildings.json
var embeddedBuildings embed.FS

//go:embed techs/techs.json
var embeddedTechs embed.FS

//go:embed mutations/mutations.json
var embeddedMutations embed.FS

//go:embed estates/estates.json
var embeddedEstates embed.FS

//go:embed laws/laws.json
var embeddedLaws embed.FS

// validEraKeys — допустимые машинные имена эпох во всех данных.
var validEraKeys = map[string]bool{
	"stone": true, "bronze": true, "antiquity": true,
	"medieval": true, "early_modern": true, "industrial": true,
}

// Resource — стартовый запас ресурса в стране.
type Resource struct {
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Quantity float64 `json:"quantity"`
}

// CountryTemplate — шаблон (архетип), по которому генерируется случайная страна.
type CountryTemplate struct {
	ID              string             `json:"id"`
	Title           string             `json:"title"`
	Description     string             `json:"description"`
	Weight          int                `json:"weight"`
	StartTilesMin   int                `json:"start_tiles_min"`
	StartTilesMax   int                `json:"start_tiles_max"`
	PopulationMin   int                `json:"population_min"`
	PopulationMax   int                `json:"population_max"`
	GDPPerCapitaMin float64            `json:"gdp_per_capita_min"`
	GDPPerCapitaMax float64            `json:"gdp_per_capita_max"`
	TreasuryMin     float64            `json:"treasury_min"`
	TreasuryMax     float64            `json:"treasury_max"`
	Resources       map[string]float64 `json:"resources"`
}

// WorldGenData — данные для генерации случайных стран: склады слогов имён
// и шаблоны-архетипы.
type WorldGenData struct {
	NameStems   []string          `json:"name_stems"`
	NameEndings []string          `json:"name_endings"`
	Templates   []CountryTemplate `json:"templates"`
}

// LoadWorldGen загружает встроенные данные генерации мира.
func LoadWorldGen() (WorldGenData, error) {
	return LoadWorldGenFS(embeddedCountries, "countries/templates.json")
}

// LoadWorldGenFS читает и валидирует данные генерации мира.
func LoadWorldGenFS(fsys fs.FS, filename string) (WorldGenData, error) {
	raw, err := fs.ReadFile(fsys, filename)
	if err != nil {
		return WorldGenData{}, fmt.Errorf("%s: %w", filename, err)
	}
	var data WorldGenData
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&data); err != nil {
		return WorldGenData{}, fmt.Errorf("%s: parse: %w", filename, err)
	}
	if err := data.Validate(); err != nil {
		return WorldGenData{}, fmt.Errorf("%s: %w", filename, err)
	}
	return data, nil
}

// Validate проверяет корректность данных генерации мира.
func (d WorldGenData) Validate() error {
	var errs []error
	if len(d.NameStems) == 0 {
		errs = append(errs, errors.New("name_stems must not be empty"))
	}
	if len(d.NameEndings) == 0 {
		errs = append(errs, errors.New("name_endings must not be empty"))
	}
	for _, part := range d.NameStems {
		if strings.TrimSpace(part) == "" {
			errs = append(errs, errors.New("name_stems must not contain empty parts"))
			break
		}
	}
	for _, part := range d.NameEndings {
		if strings.TrimSpace(part) == "" {
			errs = append(errs, errors.New("name_endings must not contain empty parts"))
			break
		}
	}
	if len(d.Templates) == 0 {
		errs = append(errs, errors.New("templates must not be empty"))
	}
	seen := make(map[string]bool, len(d.Templates))
	for i, tpl := range d.Templates {
		owner := "template " + tpl.ID
		if strings.TrimSpace(tpl.ID) == "" {
			errs = append(errs, fmt.Errorf("template[%d]: id is required", i))
		} else if seen[tpl.ID] {
			errs = append(errs, fmt.Errorf("template[%d]: duplicate id %q", i, tpl.ID))
		} else {
			seen[tpl.ID] = true
		}
		if strings.TrimSpace(tpl.Title) == "" {
			errs = append(errs, fmt.Errorf("%s: title is required", owner))
		}
		if strings.TrimSpace(tpl.Description) == "" {
			errs = append(errs, fmt.Errorf("%s: description is required", owner))
		}
		if tpl.Weight <= 0 {
			errs = append(errs, fmt.Errorf("%s: weight must be > 0, got %d", owner, tpl.Weight))
		}
		if tpl.StartTilesMin < 1 || tpl.StartTilesMax > 3 || tpl.StartTilesMin > tpl.StartTilesMax {
			errs = append(errs, fmt.Errorf("%s: invalid start tiles range %d..%d", owner, tpl.StartTilesMin, tpl.StartTilesMax))
		}
		if tpl.PopulationMin < 100 || tpl.PopulationMin > tpl.PopulationMax {
			errs = append(errs, fmt.Errorf("%s: invalid population range %d..%d", owner, tpl.PopulationMin, tpl.PopulationMax))
		}
		if tpl.GDPPerCapitaMin <= 0 || tpl.GDPPerCapitaMin > tpl.GDPPerCapitaMax {
			errs = append(errs, fmt.Errorf("%s: invalid gdp per capita range %g..%g", owner, tpl.GDPPerCapitaMin, tpl.GDPPerCapitaMax))
		}
		if tpl.TreasuryMin < 0 || tpl.TreasuryMin > tpl.TreasuryMax {
			errs = append(errs, fmt.Errorf("%s: invalid treasury range %g..%g", owner, tpl.TreasuryMin, tpl.TreasuryMax))
		}
		if len(tpl.Resources) == 0 {
			errs = append(errs, fmt.Errorf("%s: at least one resource is required", owner))
		}
		for key, amount := range tpl.Resources {
			if strings.TrimSpace(key) == "" || amount <= 0 {
				errs = append(errs, fmt.Errorf("%s: invalid resource %q=%v", owner, key, amount))
			}
		}
	}
	return errors.Join(errs...)
}

// Good — товар/ресурс из реестра. Порядок в goods.json задаёт порядок
// отображения в интерфейсе.
type Good struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Category string  `json:"category"`
	// ReferenceStock — эталонный суммарный запас всех стран: при нём цена
	// равна базовой, меньше запаса — дороже, больше — дешевле.
	ReferenceStock float64 `json:"reference_stock"`
}

type goodsFile struct {
	Goods []Good `json:"goods"`
}

// LoadGoods загружает встроенный реестр товаров.
func LoadGoods() ([]Good, error) {
	return LoadGoodsFS(embeddedGoods, "goods/goods.json")
}

// LoadGoodsFS читает и валидирует реестр товаров.
func LoadGoodsFS(fsys fs.FS, filename string) ([]Good, error) {
	raw, err := fs.ReadFile(fsys, filename)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filename, err)
	}
	var data goodsFile
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&data); err != nil {
		return nil, fmt.Errorf("%s: parse: %w", filename, err)
	}
	if err := validateGoods(data.Goods); err != nil {
		return nil, fmt.Errorf("%s: %w", filename, err)
	}
	return data.Goods, nil
}

func validateGoods(goods []Good) error {
	if len(goods) == 0 {
		return errors.New("goods must not be empty")
	}
	var errs []error
	seen := make(map[string]bool, len(goods))
	for i, good := range goods {
		if strings.TrimSpace(good.ID) == "" {
			errs = append(errs, fmt.Errorf("good[%d]: id is required", i))
		} else if seen[good.ID] {
			errs = append(errs, fmt.Errorf("good[%d]: duplicate id %q", i, good.ID))
		} else {
			seen[good.ID] = true
		}
		if strings.TrimSpace(good.Name) == "" {
			errs = append(errs, fmt.Errorf("good %q: name is required", good.ID))
		}
		if good.Price <= 0 {
			errs = append(errs, fmt.Errorf("good %q: price must be > 0, got %v", good.ID, good.Price))
		}
		if good.ReferenceStock <= 0 {
			errs = append(errs, fmt.Errorf("good %q: reference_stock must be > 0, got %v", good.ID, good.ReferenceStock))
		}
	}
	return errors.Join(errs...)
}

// Building — описание постройки из buildings.json.
// Inputs/Outputs — сколько товаров постройка потребляет и производит за тик.
// Era — минимальная эпоха ("" или "stone" — доступна сразу).
type Building struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Era         string             `json:"era,omitempty"`
	Level       int                `json:"level,omitempty"`      // 1 — базовая, 2–3 — улучшения
	UpgradeTo   string             `json:"upgrade_to,omitempty"` // ID следующего уровня
	Cost        map[string]float64 `json:"cost"`
	BuildDays   int                `json:"build_days"`
	Inputs      map[string]float64 `json:"inputs,omitempty"`
	Outputs     map[string]float64 `json:"outputs"`
}

type buildingsFile struct {
	Buildings []Building `json:"buildings"`
}

// LoadBuildings загружает встроенный реестр построек.
func LoadBuildings() ([]Building, error) {
	return LoadBuildingsFS(embeddedBuildings, "buildings/buildings.json")
}

// LoadBuildingsFS читает и валидирует реестр построек.
func LoadBuildingsFS(fsys fs.FS, filename string) ([]Building, error) {
	raw, err := fs.ReadFile(fsys, filename)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filename, err)
	}
	var data buildingsFile
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&data); err != nil {
		return nil, fmt.Errorf("%s: parse: %w", filename, err)
	}
	if err := validateBuildings(data.Buildings); err != nil {
		return nil, fmt.Errorf("%s: %w", filename, err)
	}
	return data.Buildings, nil
}

func validBuildingEra(era string) bool {
	return era == "" || validEraKeys[era]
}

func validateQuantities(field string, values map[string]float64) []error {
	var errs []error
	for key, value := range values {
		if strings.TrimSpace(key) == "" {
			errs = append(errs, fmt.Errorf("%s: good id must not be empty", field))
		}
		if value <= 0 {
			errs = append(errs, fmt.Errorf("%s %q: amount must be > 0, got %v", field, key, value))
		}
	}
	return errs
}

func validateBuildings(buildings []Building) error {
	if len(buildings) == 0 {
		return errors.New("buildings must not be empty")
	}
	var errs []error
	seen := make(map[string]bool, len(buildings))
	for i, b := range buildings {
		if strings.TrimSpace(b.ID) == "" {
			errs = append(errs, fmt.Errorf("building[%d]: id is required", i))
		} else if seen[b.ID] {
			errs = append(errs, fmt.Errorf("building[%d]: duplicate id %q", i, b.ID))
		} else {
			seen[b.ID] = true
		}
		if strings.TrimSpace(b.Name) == "" {
			errs = append(errs, fmt.Errorf("building %q: name is required", b.ID))
		}
		if !validBuildingEra(b.Era) {
			errs = append(errs, fmt.Errorf("building %q: unknown era %q", b.ID, b.Era))
		}
		if b.BuildDays < 1 {
			errs = append(errs, fmt.Errorf("building %q: build_days must be >= 1, got %d", b.ID, b.BuildDays))
		}
		if b.Level < 0 || b.Level > 3 {
			errs = append(errs, fmt.Errorf("building %q: level must be 0..3, got %d", b.ID, b.Level))
		}
		if len(b.Cost) == 0 {
			errs = append(errs, fmt.Errorf("building %q: cost must not be empty", b.ID))
		}
		if len(b.Outputs) == 0 {
			errs = append(errs, fmt.Errorf("building %q: outputs must not be empty", b.ID))
		}
		errs = append(errs, validateQuantities("building "+b.ID+" cost", b.Cost)...)
		errs = append(errs, validateQuantities("building "+b.ID+" inputs", b.Inputs)...)
		errs = append(errs, validateQuantities("building "+b.ID+" outputs", b.Outputs)...)
	}
	return errors.Join(errs...)
}

// Modifiers — бонусы технологии, мутации, привилегии или формы правления
// (доли: 0.1 = +10%).
type Modifiers struct {
	Production   map[string]float64 `json:"production,omitempty"`
	ArmyMult     float64            `json:"army_mult,omitempty"`
	ResearchMult float64            `json:"research_mult,omitempty"`
	TradeMult    float64            `json:"trade_mult,omitempty"`
}

func validateModifiers(owner string, m Modifiers) []error {
	var errs []error
	for key, value := range m.Production {
		if strings.TrimSpace(key) == "" {
			errs = append(errs, fmt.Errorf("%s: production key must not be empty", owner))
		}
		if value == 0 || value <= -1 {
			errs = append(errs, fmt.Errorf("%s: production %q modifier %v out of range", owner, key, value))
		}
	}
	if m.ArmyMult <= -1 {
		errs = append(errs, fmt.Errorf("%s: army_mult %v out of range", owner, m.ArmyMult))
	}
	if m.ResearchMult <= -1 {
		errs = append(errs, fmt.Errorf("%s: research_mult %v out of range", owner, m.ResearchMult))
	}
	if m.TradeMult <= -1 {
		errs = append(errs, fmt.Errorf("%s: trade_mult %v out of range", owner, m.TradeMult))
	}
	return errs
}

// EstateWant — «хотелка» сословия: условие, выполнение которого повышает
// целевую лояльность. Все заданные поля должны выполняться одновременно.
type EstateWant struct {
	Description string   `json:"description"`
	Government  []string `json:"government,omitempty"` // одна из перечисленных форм правления
	Privilege   string   `json:"privilege,omitempty"`  // привилегия должна быть выдана
	Resource    string   `json:"resource,omitempty"`   // запас ресурса не ниже Amount
	Amount      float64  `json:"amount,omitempty"`
	Tech        string   `json:"tech,omitempty"`     // технология изучена
	Building    string   `json:"building,omitempty"` // есть хотя бы одна такая постройка
	Law         string   `json:"law,omitempty"`      // принят закон
	// Хотелка появляется только с указанной эпохи и/или после изучения технологии:
	// предпочтения людей меняются по мере развития.
	MinEra       string `json:"min_era,omitempty"`
	RequiresTech string `json:"requires_tech,omitempty"`
}

func (w EstateWant) hasCondition() bool {
	return len(w.Government) > 0 || w.Privilege != "" || w.Resource != "" || w.Tech != "" || w.Building != "" || w.Law != ""
}

// Estate — сословие страны.
type Estate struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	Description  string       `json:"description"`
	BaseShare    float64      `json:"base_share"`    // стартовая доля населения (0..1)
	LoyaltyStart float64      `json:"loyalty_start"` // стартовая лояльность (0..100)
	Wants        []EstateWant `json:"wants"`
}

// Privilege — привилегия, которую можно выдать сословию.
type Privilege struct {
	ID                 string             `json:"id"`
	Name               string             `json:"name"`
	Description        string             `json:"description"`
	Estate             string             `json:"estate"`
	AllowedGovernments []string           `json:"allowed_governments,omitempty"` // пусто — при любой форме правления
	Loyalty            map[string]float64 `json:"loyalty,omitempty"`             // сдвиги лояльности сословий
	Modifiers          Modifiers          `json:"modifiers,omitempty"`
}

// Government — форма правления.
type Government struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Weight      int                `json:"weight"` // вес при случайном выборе при генерации страны
	Modifiers   Modifiers          `json:"modifiers,omitempty"`
	EstateBias  map[string]float64 `json:"estate_bias,omitempty"` // сдвиг целевой лояльности сословий
}

// EstatesData — сословия, привилегии и формы правления.
type EstatesData struct {
	Estates     []Estate     `json:"estates"`
	Privileges  []Privilege  `json:"privileges"`
	Governments []Government `json:"governments"`
}

// LoadEstates загружает встроенные данные сословий и форм правления.
func LoadEstates() (EstatesData, error) {
	return LoadEstatesFS(embeddedEstates, "estates/estates.json")
}

// LoadEstatesFS читает и валидирует данные сословий и форм правления.
func LoadEstatesFS(fsys fs.FS, filename string) (EstatesData, error) {
	raw, err := fs.ReadFile(fsys, filename)
	if err != nil {
		return EstatesData{}, fmt.Errorf("%s: %w", filename, err)
	}
	var data EstatesData
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&data); err != nil {
		return EstatesData{}, fmt.Errorf("%s: parse: %w", filename, err)
	}
	if err := data.Validate(); err != nil {
		return EstatesData{}, fmt.Errorf("%s: %w", filename, err)
	}
	return data, nil
}

// Validate проверяет корректность данных сословий, привилегий и правлений.
func (d EstatesData) Validate() error {
	var errs []error
	if len(d.Estates) == 0 {
		errs = append(errs, errors.New("estates must not be empty"))
	}
	if len(d.Governments) == 0 {
		errs = append(errs, errors.New("governments must not be empty"))
	}

	estateIDs := make(map[string]bool, len(d.Estates))
	shareSum := 0.0
	for i, est := range d.Estates {
		if strings.TrimSpace(est.ID) == "" {
			errs = append(errs, fmt.Errorf("estate[%d]: id is required", i))
		} else if estateIDs[est.ID] {
			errs = append(errs, fmt.Errorf("estate[%d]: duplicate id %q", i, est.ID))
		} else {
			estateIDs[est.ID] = true
		}
		owner := "estate " + est.ID
		if strings.TrimSpace(est.Name) == "" {
			errs = append(errs, fmt.Errorf("%s: name is required", owner))
		}
		if strings.TrimSpace(est.Description) == "" {
			errs = append(errs, fmt.Errorf("%s: description is required", owner))
		}
		if est.BaseShare <= 0 {
			errs = append(errs, fmt.Errorf("%s: base_share must be > 0, got %v", owner, est.BaseShare))
		}
		shareSum += est.BaseShare
		if est.LoyaltyStart < 0 || est.LoyaltyStart > 100 {
			errs = append(errs, fmt.Errorf("%s: loyalty_start %v out of 0..100", owner, est.LoyaltyStart))
		}
		for j, want := range est.Wants {
			if strings.TrimSpace(want.Description) == "" {
				errs = append(errs, fmt.Errorf("%s: want[%d] description is required", owner, j))
			}
			if !want.hasCondition() {
				errs = append(errs, fmt.Errorf("%s: want[%d] has no condition", owner, j))
			}
			if want.Resource != "" && want.Amount <= 0 {
				errs = append(errs, fmt.Errorf("%s: want[%d] resource amount must be > 0", owner, j))
			}
			if want.MinEra != "" && !validEraKeys[want.MinEra] {
				errs = append(errs, fmt.Errorf("%s: want[%d] unknown min_era %q", owner, j, want.MinEra))
			}
		}
	}
	if len(d.Estates) > 0 && (shareSum < 0.99 || shareSum > 1.01) {
		errs = append(errs, fmt.Errorf("estate base shares must sum to 1, got %v", shareSum))
	}

	govIDs := make(map[string]bool, len(d.Governments))
	for i, gov := range d.Governments {
		if strings.TrimSpace(gov.ID) == "" {
			errs = append(errs, fmt.Errorf("government[%d]: id is required", i))
		} else if govIDs[gov.ID] {
			errs = append(errs, fmt.Errorf("government[%d]: duplicate id %q", i, gov.ID))
		} else {
			govIDs[gov.ID] = true
		}
		owner := "government " + gov.ID
		if strings.TrimSpace(gov.Name) == "" {
			errs = append(errs, fmt.Errorf("%s: name is required", owner))
		}
		if strings.TrimSpace(gov.Description) == "" {
			errs = append(errs, fmt.Errorf("%s: description is required", owner))
		}
		if gov.Weight <= 0 {
			errs = append(errs, fmt.Errorf("%s: weight must be > 0, got %d", owner, gov.Weight))
		}
		errs = append(errs, validateModifiers(owner, gov.Modifiers)...)
		for key := range gov.EstateBias {
			if !estateIDs[key] {
				errs = append(errs, fmt.Errorf("%s: estate_bias for unknown estate %q", owner, key))
			}
		}
	}

	privilegeIDs := make(map[string]bool, len(d.Privileges))
	for i, p := range d.Privileges {
		if strings.TrimSpace(p.ID) == "" {
			errs = append(errs, fmt.Errorf("privilege[%d]: id is required", i))
		} else if privilegeIDs[p.ID] {
			errs = append(errs, fmt.Errorf("privilege[%d]: duplicate id %q", i, p.ID))
		} else {
			privilegeIDs[p.ID] = true
		}
		owner := "privilege " + p.ID
		if strings.TrimSpace(p.Name) == "" {
			errs = append(errs, fmt.Errorf("%s: name is required", owner))
		}
		if strings.TrimSpace(p.Description) == "" {
			errs = append(errs, fmt.Errorf("%s: description is required", owner))
		}
		if !estateIDs[p.Estate] {
			errs = append(errs, fmt.Errorf("%s: unknown estate %q", owner, p.Estate))
		}
		for _, gov := range p.AllowedGovernments {
			if !govIDs[gov] {
				errs = append(errs, fmt.Errorf("%s: unknown allowed government %q", owner, gov))
			}
		}
		for key := range p.Loyalty {
			if !estateIDs[key] {
				errs = append(errs, fmt.Errorf("%s: loyalty for unknown estate %q", owner, key))
			}
		}
		errs = append(errs, validateModifiers(owner, p.Modifiers)...)
	}

	// Хотелки ссылаются только на существующие сущности.
	for _, est := range d.Estates {
		for j, want := range est.Wants {
			for _, gov := range want.Government {
				if !govIDs[gov] {
					errs = append(errs, fmt.Errorf("estate %s: want[%d] unknown government %q", est.ID, j, gov))
				}
			}
			if want.Privilege != "" && !privilegeIDs[want.Privilege] {
				errs = append(errs, fmt.Errorf("estate %s: want[%d] unknown privilege %q", est.ID, j, want.Privilege))
			}
		}
	}
	return errors.Join(errs...)
}

// Tech — технология из techs.json.
// Requires — изученные технологии, RequiresMutations — найденные мутации.
// SetsEra — если задано, изучение технологии переводит мир в эту эпоху.
type Tech struct {
	ID                string    `json:"id"`
	Name              string    `json:"name"`
	Description       string    `json:"description"`
	Era               string    `json:"era"`
	Cost              float64   `json:"cost"`
	Requires          []string  `json:"requires,omitempty"`
	RequiresMutations []string  `json:"requires_mutations,omitempty"`
	SetsEra           string    `json:"sets_era,omitempty"`
	Modifiers         Modifiers `json:"modifiers,omitempty"`
}

type techsFile struct {
	Technologies []Tech `json:"technologies"`
}

// LoadTechs загружает встроенное дерево технологий.
func LoadTechs() ([]Tech, error) {
	return LoadTechsFS(embeddedTechs, "techs/techs.json")
}

// LoadTechsFS читает и валидирует дерево технологий.
func LoadTechsFS(fsys fs.FS, filename string) ([]Tech, error) {
	raw, err := fs.ReadFile(fsys, filename)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filename, err)
	}
	var data techsFile
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&data); err != nil {
		return nil, fmt.Errorf("%s: parse: %w", filename, err)
	}
	if err := validateTechs(data.Technologies); err != nil {
		return nil, fmt.Errorf("%s: %w", filename, err)
	}
	return data.Technologies, nil
}

func checkStringList(owner, field string, list []string) []error {
	var errs []error
	for _, item := range list {
		if strings.TrimSpace(item) == "" {
			errs = append(errs, fmt.Errorf("%s: %s contains an empty id", owner, field))
		}
	}
	return errs
}

func validateTechs(techs []Tech) error {
	if len(techs) == 0 {
		return errors.New("technologies must not be empty")
	}
	var errs []error
	seen := make(map[string]bool, len(techs))
	for i, t := range techs {
		if strings.TrimSpace(t.ID) == "" {
			errs = append(errs, fmt.Errorf("tech[%d]: id is required", i))
		} else if seen[t.ID] {
			errs = append(errs, fmt.Errorf("tech[%d]: duplicate id %q", i, t.ID))
		} else {
			seen[t.ID] = true
		}
		owner := "tech " + t.ID
		if strings.TrimSpace(t.Name) == "" {
			errs = append(errs, fmt.Errorf("%s: name is required", owner))
		}
		if !validEraKeys[t.Era] {
			errs = append(errs, fmt.Errorf("%s: unknown era %q", owner, t.Era))
		}
		if t.SetsEra != "" && !validEraKeys[t.SetsEra] {
			errs = append(errs, fmt.Errorf("%s: unknown sets_era %q", owner, t.SetsEra))
		}
		if t.Cost <= 0 {
			errs = append(errs, fmt.Errorf("%s: cost must be > 0, got %v", owner, t.Cost))
		}
		errs = append(errs, checkStringList(owner, "requires", t.Requires)...)
		errs = append(errs, checkStringList(owner, "requires_mutations", t.RequiresMutations)...)
		errs = append(errs, validateModifiers(owner, t.Modifiers)...)
	}
	return errors.Join(errs...)
}

// MutationRequirements — условия, при которых мутация может проявиться.
type MutationRequirements struct {
	Techs         []string           `json:"techs,omitempty"`
	Mutations     []string           `json:"mutations,omitempty"`
	Buildings     []string           `json:"buildings,omitempty"`
	Resources     map[string]float64 `json:"resources,omitempty"`
	MinPopulation int                `json:"min_population,omitempty"`
	Era           string             `json:"era,omitempty"`
}

// Mutation — серьёзная наследственная особенность народа из mutations.json.
// Проявляется со шансом Chance (% за тик) при выполненных условиях,
// даёт модификаторы и может открывать новые технологии (через requires_mutations).
type Mutation struct {
	ID          string               `json:"id"`
	Name        string               `json:"name"`
	Description string               `json:"description"`
	Chance      int                  `json:"chance"`
	Requires    MutationRequirements `json:"requires"`
	Modifiers   Modifiers            `json:"modifiers,omitempty"`
}

type mutationsFile struct {
	Mutations []Mutation `json:"mutations"`
}

// LoadMutations загружает встроенный реестр мутаций.
func LoadMutations() ([]Mutation, error) {
	return LoadMutationsFS(embeddedMutations, "mutations/mutations.json")
}

// LoadMutationsFS читает и валидирует реестр мутаций.
func LoadMutationsFS(fsys fs.FS, filename string) ([]Mutation, error) {
	raw, err := fs.ReadFile(fsys, filename)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filename, err)
	}
	var data mutationsFile
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&data); err != nil {
		return nil, fmt.Errorf("%s: parse: %w", filename, err)
	}
	if err := validateMutations(data.Mutations); err != nil {
		return nil, fmt.Errorf("%s: %w", filename, err)
	}
	return data.Mutations, nil
}

func validateMutations(mutations []Mutation) error {
	if len(mutations) == 0 {
		return errors.New("mutations must not be empty")
	}
	var errs []error
	seen := make(map[string]bool, len(mutations))
	for i, m := range mutations {
		if strings.TrimSpace(m.ID) == "" {
			errs = append(errs, fmt.Errorf("mutation[%d]: id is required", i))
		} else if seen[m.ID] {
			errs = append(errs, fmt.Errorf("mutation[%d]: duplicate id %q", i, m.ID))
		} else {
			seen[m.ID] = true
		}
		owner := "mutation " + m.ID
		if strings.TrimSpace(m.Name) == "" {
			errs = append(errs, fmt.Errorf("%s: name is required", owner))
		}
		if strings.TrimSpace(m.Description) == "" {
			errs = append(errs, fmt.Errorf("%s: description is required", owner))
		}
		if m.Chance < 1 || m.Chance > 100 {
			errs = append(errs, fmt.Errorf("%s: chance must be between 1 and 100, got %d", owner, m.Chance))
		}
		req := m.Requires
		errs = append(errs, checkStringList(owner, "requires.techs", req.Techs)...)
		errs = append(errs, checkStringList(owner, "requires.mutations", req.Mutations)...)
		errs = append(errs, checkStringList(owner, "requires.buildings", req.Buildings)...)
		for key, amount := range req.Resources {
			if strings.TrimSpace(key) == "" || amount <= 0 {
				errs = append(errs, fmt.Errorf("%s: invalid required resource %q=%v", owner, key, amount))
			}
		}
		if req.MinPopulation < 0 {
			errs = append(errs, fmt.Errorf("%s: min_population must be >= 0", owner))
		}
		if req.Era != "" && !validEraKeys[req.Era] {
			errs = append(errs, fmt.Errorf("%s: unknown required era %q", owner, req.Era))
		}
		if len(req.Techs) == 0 && len(req.Mutations) == 0 && len(req.Buildings) == 0 &&
			len(req.Resources) == 0 && req.MinPopulation == 0 && req.Era == "" {
			errs = append(errs, fmt.Errorf("%s: at least one condition is required", owner))
		}
		errs = append(errs, validateModifiers(owner, m.Modifiers)...)
	}
	return errors.Join(errs...)
}

// TribeTrait — характер племени (воинственные, торговые и т.д.).
type TribeTrait struct {
	ID             string  `json:"id"`
	Title          string  `json:"title"`
	Description    string  `json:"description"`
	Weight         int     `json:"weight"`
	StrengthMult   float64 `json:"strength_mult"`
	PopulationMult float64 `json:"population_mult"`
}

// TribeData — данные для генерации племён: имена, характеры.
type TribeData struct {
	Prefixes []string     `json:"prefixes"`
	Nouns    []string     `json:"nouns"`
	Traits   []TribeTrait `json:"traits"`
}

// LoadTribes загружает встроенные данные племён.
func LoadTribes() (TribeData, error) {
	return LoadTribesFS(embeddedTribes, "tribes/tribes.json")
}

// LoadTribesFS читает и валидирует файл с данными племён.
func LoadTribesFS(fsys fs.FS, filename string) (TribeData, error) {
	raw, err := fs.ReadFile(fsys, filename)
	if err != nil {
		return TribeData{}, fmt.Errorf("%s: %w", filename, err)
	}

	var data TribeData
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&data); err != nil {
		return TribeData{}, fmt.Errorf("%s: parse: %w", filename, err)
	}
	if err := data.Validate(); err != nil {
		return TribeData{}, fmt.Errorf("%s: %w", filename, err)
	}
	return data, nil
}

// Validate проверяет корректность данных племён.
func (d TribeData) Validate() error {
	var errs []error
	if len(d.Prefixes) == 0 {
		errs = append(errs, errors.New("prefixes must not be empty"))
	}
	if len(d.Nouns) == 0 {
		errs = append(errs, errors.New("nouns must not be empty"))
	}
	if len(d.Traits) == 0 {
		errs = append(errs, errors.New("traits must not be empty"))
	}
	seen := make(map[string]bool, len(d.Traits))
	for i, trait := range d.Traits {
		switch {
		case strings.TrimSpace(trait.ID) == "":
			errs = append(errs, fmt.Errorf("trait[%d]: id is required", i))
		case seen[trait.ID]:
			errs = append(errs, fmt.Errorf("trait[%d]: duplicate id %q", i, trait.ID))
		default:
			seen[trait.ID] = true
		}
		if strings.TrimSpace(trait.Title) == "" {
			errs = append(errs, fmt.Errorf("trait %q: title is required", trait.ID))
		}
		if trait.Weight <= 0 {
			errs = append(errs, fmt.Errorf("trait %q: weight must be > 0, got %d", trait.ID, trait.Weight))
		}
		if trait.StrengthMult <= 0 {
			errs = append(errs, fmt.Errorf("trait %q: strength_mult must be > 0, got %v", trait.ID, trait.StrengthMult))
		}
		if trait.PopulationMult <= 0 {
			errs = append(errs, fmt.Errorf("trait %q: population_mult must be > 0, got %v", trait.ID, trait.PopulationMult))
		}
	}
	return errors.Join(errs...)
}

// Law — закон (реформа), который страна может принять.
type Law struct {
	ID              string             `json:"id"`
	Name            string             `json:"name"`
	Description     string             `json:"description"`
	Group           string             `json:"group"` // законы одной группы взаимоисключающие
	Cost            float64            `json:"cost"`
	Days            int                `json:"days"`
	Cooldown        int                `json:"cooldown,omitempty"`
	MinEra          string             `json:"min_era,omitempty"`
	RequiresTech    string             `json:"requires_tech,omitempty"`
	TreasuryPerTick float64            `json:"treasury_per_tick,omitempty"`
	Loyalty         map[string]float64 `json:"loyalty,omitempty"`
	Modifiers       Modifiers          `json:"modifiers,omitempty"`
}

// LawsData — каталог законов.
type LawsData struct {
	Laws []Law `json:"laws"`
}

// LoadLaws загружает встроенный каталог законов.
func LoadLaws() (LawsData, error) {
	return LoadLawsFS(embeddedLaws, "laws/laws.json")
}

// LoadLawsFS читает и валидирует файл законов.
func LoadLawsFS(fsys fs.FS, filename string) (LawsData, error) {
	raw, err := fs.ReadFile(fsys, filename)
	if err != nil {
		return LawsData{}, fmt.Errorf("%s: %w", filename, err)
	}
	var data LawsData
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&data); err != nil {
		return LawsData{}, fmt.Errorf("%s: parse: %w", filename, err)
	}
	if err := data.Validate(); err != nil {
		return LawsData{}, fmt.Errorf("%s: %w", filename, err)
	}
	return data, nil
}

// Validate проверяет корректность каталога законов.
func (d LawsData) Validate() error {
	var errs []error
	if len(d.Laws) == 0 {
		errs = append(errs, errors.New("laws must not be empty"))
	}
	seen := make(map[string]bool, len(d.Laws))
	for i, law := range d.Laws {
		owner := fmt.Sprintf("law[%d]", i)
		if strings.TrimSpace(law.ID) == "" {
			errs = append(errs, fmt.Errorf("%s: id is required", owner))
		} else if seen[law.ID] {
			errs = append(errs, fmt.Errorf("%s: duplicate id %q", owner, law.ID))
		} else {
			seen[law.ID] = true
			owner = "law " + law.ID
		}
		if strings.TrimSpace(law.Name) == "" {
			errs = append(errs, fmt.Errorf("%s: name is required", owner))
		}
		if strings.TrimSpace(law.Description) == "" {
			errs = append(errs, fmt.Errorf("%s: description is required", owner))
		}
		if strings.TrimSpace(law.Group) == "" {
			errs = append(errs, fmt.Errorf("%s: group is required", owner))
		}
		if law.Cost < 0 {
			errs = append(errs, fmt.Errorf("%s: cost must be >= 0, got %v", owner, law.Cost))
		}
		if law.Days < 1 {
			errs = append(errs, fmt.Errorf("%s: days must be >= 1, got %d", owner, law.Days))
		}
		if law.Cooldown < 0 {
			errs = append(errs, fmt.Errorf("%s: cooldown must be >= 0, got %d", owner, law.Cooldown))
		}
		if law.MinEra != "" && !validEraKeys[law.MinEra] {
			errs = append(errs, fmt.Errorf("%s: unknown min_era %q", owner, law.MinEra))
		}
		if law.TreasuryPerTick < 0 {
			errs = append(errs, fmt.Errorf("%s: treasury_per_tick must be >= 0", owner))
		}
		for estate := range law.Loyalty {
			if strings.TrimSpace(estate) == "" {
				errs = append(errs, fmt.Errorf("%s: empty estate in loyalty", owner))
			}
		}
		errs = append(errs, validateModifiers(owner, law.Modifiers)...)
	}
	return errors.Join(errs...)
}
