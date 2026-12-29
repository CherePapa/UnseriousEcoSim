package main

import (
	"fmt"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// ---------- Битвы и действия с полками (0.11) ----------

type BattleArmyView struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Display     string  `json:"display"`
	Strength    float64 `json:"strength"`
	MaxStrength float64 `json:"maxStrength"`
	Morale      float64 `json:"morale"`
	Front       bool    `json:"front"`
	Wins        int     `json:"wins"`
}

type BattleTacticOptionView struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Effect      string `json:"effect"`
	Available   bool   `json:"available"`
	Used        bool   `json:"used,omitempty"`
	Reason      string `json:"reason,omitempty"`
	Selected    bool   `json:"selected,omitempty"`
}

type BattleView struct {
	ID        string `json:"id"`
	Q         int    `json:"q"`
	R         int    `json:"r"`
	TileTitle string `json:"tileTitle"`
	StartedAt int    `json:"startedAt"`
	Days      int    `json:"days"`
	MaxDays   int    `json:"maxDays"`
	Round     int    `json:"round"`
	Frontage  int    `json:"frontage"`

	AttackerID         string `json:"attackerId"`
	AttackerName       string `json:"attackerName"`
	AttackerColor      string `json:"attackerColor"`
	AttackerTactic     string `json:"attackerTactic"`
	AttackerTacticName string `json:"attackerTacticName"`
	AttackerGooseUsed  bool   `json:"attackerGooseUsed"`
	AttackerLosses     int    `json:"attackerLosses"`

	DefenderID         string `json:"defenderId"`
	DefenderName       string `json:"defenderName"`
	DefenderColor      string `json:"defenderColor"`
	DefenderTactic     string `json:"defenderTactic"`
	DefenderTacticName string `json:"defenderTacticName"`
	DefenderGooseUsed  bool   `json:"defenderGooseUsed"`
	DefenderLosses     int    `json:"defenderLosses"`

	PlayerSide     string  `json:"playerSide,omitempty"` // attacker | defender
	PlayerTactic   string  `json:"playerTactic,omitempty"`
	AttackerPower  float64 `json:"attackerPower"`
	DefenderPower  float64 `json:"defenderPower"`
	AttackerMorale float64 `json:"attackerMorale"`
	DefenderMorale float64 `json:"defenderMorale"`

	AttackerArmies []BattleArmyView         `json:"attackerArmies"`
	DefenderArmies []BattleArmyView         `json:"defenderArmies"`
	TacticOptions  []BattleTacticOptionView `json:"tacticOptions,omitempty"`
	Log            []string                 `json:"log"`
	Hint           string                   `json:"hint"`
}

func angleArmyViews(e *simulation.Engine, b *simulation.Battle, countryID string) []BattleArmyView {
	front, reserve := e.BattleSideArmies(b, countryID)
	out := make([]BattleArmyView, 0, len(front)+len(reserve))
	add := func(a *simulation.Army, isFront bool) {
		if a == nil {
			return
		}
		out = append(out, BattleArmyView{
			ID: a.ID, Name: a.Name, Display: simulation.ArmyTitle(a),
			Strength: a.Strength, MaxStrength: a.MaxStrength, Morale: a.Morale,
			Front: isFront, Wins: a.Wins,
		})
	}
	for _, a := range front {
		add(a, true)
	}
	for _, a := range reserve {
		add(a, false)
	}
	return out
}

func sideAverageMorale(e *simulation.Engine, b *simulation.Battle, countryID string) float64 {
	armies := e.CountryArmies(countryID)
	total, count := 0.0, 0
	for _, a := range armies {
		if a != nil && a.Strength > 0 && a.Q == b.Q && a.R == b.R {
			total += a.Morale
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return total / float64(count)
}

func (a *App) battleViewLocked(player *simulation.Country, b *simulation.Battle) *BattleView {
	if player == nil || b == nil {
		return nil
	}
	e := a.game.Engine
	bv := &BattleView{
		ID: b.ID, Q: b.Q, R: b.R, StartedAt: b.StartedAt, Days: b.Days, MaxDays: b.MaxDays,
		Round: b.Round, Frontage: e.BattleFrontage(b),
		AttackerID: b.AttackerID, AttackerTactic: b.AttackerTactic, AttackerTacticName: simulation.BattleTacticTitle(b.AttackerTactic),
		AttackerGooseUsed: b.AttackerGooseUsed, AttackerLosses: b.AttackerLosses,
		DefenderID: b.DefenderID, DefenderTactic: b.DefenderTactic, DefenderTacticName: simulation.BattleTacticTitle(b.DefenderTactic),
		DefenderGooseUsed: b.DefenderGooseUsed, DefenderLosses: b.DefenderLosses,
		AttackerArmies: []BattleArmyView{}, DefenderArmies: []BattleArmyView{},
		Log:  append([]string(nil), b.Log...),
		Hint: "Битва идёт по дням и не останавливает игру: тактику можно менять в любой момент. Ширина фронта зависит от рельефа и города; остальные полки ждут в резерве. «Натиск» бьёт «Обход», «Обход» — «Окоп», «Окоп» — «Натиск».",
	}
	if c := e.Countries[b.AttackerID]; c != nil {
		bv.AttackerName, bv.AttackerColor = c.Name, c.Color
	}
	if c := e.Countries[b.DefenderID]; c != nil {
		bv.DefenderName, bv.DefenderColor = c.Name, c.Color
	}
	if tile := e.World.TileAt(b.Q, b.R); tile != nil {
		bv.TileTitle = tile.Terrain.Title()
		if tile.City > 0 {
			bv.TileTitle += fmt.Sprintf(" · город %d", tile.City)
		}
	}
	bv.AttackerPower = round1(e.BattleSidePower(b, b.AttackerID))
	bv.DefenderPower = round1(e.BattleSidePower(b, b.DefenderID))
	bv.AttackerMorale = round1(sideAverageMorale(e, b, b.AttackerID))
	bv.DefenderMorale = round1(sideAverageMorale(e, b, b.DefenderID))
	bv.AttackerArmies = angleArmyViews(e, b, b.AttackerID)
	bv.DefenderArmies = angleArmyViews(e, b, b.DefenderID)

	switch player.ID {
	case b.AttackerID:
		bv.PlayerSide = "attacker"
		bv.PlayerTactic = b.AttackerTactic
	case b.DefenderID:
		bv.PlayerSide = "defender"
		bv.PlayerTactic = b.DefenderTactic
	}
	if bv.PlayerSide != "" {
		usedGoose := b.AttackerGooseUsed
		if bv.PlayerSide == "defender" {
			usedGoose = b.DefenderGooseUsed
		}
		for _, def := range simulation.BattleTactics() {
			opt := BattleTacticOptionView{
				ID: def.ID, Title: def.Title, Description: def.Description, Effect: def.Effect,
				Available: true, Selected: bv.PlayerTactic == def.ID,
			}
			if def.ID == simulation.BattleTacticGoose {
				opt.Used = usedGoose
				if usedGoose {
					opt.Available = false
					opt.Reason = "гусиный клич уже звучал в этой битве"
				} else if !e.BattleGooseAvailable(player) {
					opt.Available = false
					opt.Reason = "нужен трофейный гусь или Воевода при дворе"
				}
			}
			bv.TacticOptions = append(bv.TacticOptions, opt)
		}
	}
	return bv
}

// SetBattleTactic — игрок меняет тактику в битве в любой момент.
func (a *App) SetBattleTactic(battleID, tactic string) CommandResult {
	a.mu.Lock()
	err := a.game.Engine.SetBattleTactic(a.playerID, battleID, tactic)
	if err == nil {
		a.worldSeq++
	}
	res := a.resultLocked(err, "Тактика «"+simulation.BattleTacticTitle(tactic)+"» выбрана")
	a.mu.Unlock()
	a.emit()
	return res
}

// RetreatFromBattle — игрок отводит полки с поля боя.
func (a *App) RetreatFromBattle(battleID string) CommandResult {
	a.mu.Lock()
	err := a.game.Engine.RetreatFromBattle(a.playerID, battleID)
	if err == nil {
		a.worldSeq++
		a.selectedArmyID = ""
	}
	res := a.resultLocked(err, "Полки отведены с поля боя: генералы называют это плановым перестроением")
	a.mu.Unlock()
	a.emit()
	return res
}

// ReinforceArmy — пополнить полк в своём городе или столице.
func (a *App) ReinforceArmy(armyID string) CommandResult {
	a.mu.Lock()
	err := a.game.Engine.ReinforceArmy(a.playerID, armyID)
	if err == nil {
		a.worldSeq++
	}
	res := a.resultLocked(err, "Полк пополнен: новобранцы уже учатся маршировать в ногу")
	a.mu.Unlock()
	a.emit()
	return res
}

// MergeArmies — объединить все стоящие на гексе полки в один.
func (a *App) MergeArmies(armyID string) CommandResult {
	a.mu.Lock()
	err := a.game.Engine.MergeArmies(a.playerID, armyID)
	if err == nil {
		a.worldSeq++
	}
	res := a.resultLocked(err, "Полки объединены под одним знаменем")
	a.mu.Unlock()
	a.emit()
	return res
}

// SplitArmy — разделить полк на два.
func (a *App) SplitArmy(armyID string) CommandResult {
	a.mu.Lock()
	err := a.game.Engine.SplitArmy(a.playerID, armyID)
	if err == nil {
		a.worldSeq++
	}
	res := a.resultLocked(err, "Полк разделён на два отряда")
	a.mu.Unlock()
	a.emit()
	return res
}
