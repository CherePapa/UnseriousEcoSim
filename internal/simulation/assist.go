package simulation

import (
	"fmt"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// Параметры «Гусиного советника» (0.18).
const (
	// eventCooldownBase — через сколько дней при обычной частоте событий
	// может повториться то же самое событие в той же стране.
	eventCooldownBase = 45
	// AutoResearchMaxPicks — сколько технологий «Гусиный советник» может
	// выбрать за игрока в живой партии, пока тот сам не открыл «Науку».
	// Это помощь на старте, а не автопилот до победы: после трёх подсказок
	// (или первого ручного выбора) наука переходит в руки игрока.
	AutoResearchMaxPicks = 3
)

// eventCooldown возвращает кулдаун повторного события с учётом частоты:
// редкие события (50%) повторяются через 90 дней, хаотичные (250%) — через 18.
func eventCooldown(rate int) int {
	if rate <= 0 {
		rate = RateNormal
	}
	days := eventCooldownBase * RateNormal / rate
	if days < 8 {
		days = 8
	}
	return days
}

// processPlayerAssist — «Гусиный советник» (0.18): если игрок ещё не выбрал
// исследование, советник сам подставляет доступную технологию. Игрок в любой
// момент может выбрать другую тему в окне «Наука» или отключить автовыбор
// в настройках.
func (e *Engine) processPlayerAssist() {
	if e.GodMode || !e.PlayerAssist || e.PlayerCountry == "" {
		return
	}
	c := e.Countries[e.PlayerCountry]
	if c == nil || c.Research != "" {
		return
	}
	// В живой партии (Soften) советник — только стартовая помощь: он
	// останавливается после первого ручного выбора игрока или трёх своих
	// подсказок, чтобы игра не проходила себя сама. В точных тестах движка
	// без Soften поведение прежнее.
	if e.Soften && (c.PlayerResearchManual || c.AutoResearchPicks >= AutoResearchMaxPicks) {
		return
	}
	tech, ok := e.PickAutoResearch(c)
	if !ok {
		return
	}
	c.Research = tech.ID
	c.ResearchPoints = 0
	c.AutoResearchPicks++
	// В летопись пишем только первый выбор и вехи смены эпох, чтобы не
	// засорять хронику одинаковыми записями каждые несколько дней.
	if len(c.Techs) == 0 || tech.SetsEra != "" {
		e.addPlayersChronicle(fmt.Sprintf("Гусиный советник выбрал исследование «%s» в стране %s. Откройте «Науку» (3), чтобы выбрать другое", tech.Name, c.Name), c.ID)
	}
	if e.Soften && c.AutoResearchPicks == AutoResearchMaxPicks {
		e.addPlayersChronicle(fmt.Sprintf("Гусиный советник подсказал первые %d технологии; дальше выбирайте исследование сами в «Науке» (3) — или включите автовыбор заново в настройках", AutoResearchMaxPicks), c.ID)
	}
}

// PickAutoResearch выбирает технологию для «Гусиного советника»: сначала
// доступные вехи смены эпох, затем — в живой партии (Soften) — технологии
// текущей эпохи (они двигают стадии), и только потом самые дешёвые обычные
// (не мутированные) технологии. Детерминирован: при равной цене побеждает
// порядок в каталоге.
func (e *Engine) PickAutoResearch(c *Country) (gamedata.Tech, bool) {
	if c == nil {
		return gamedata.Tech{}, false
	}
	avail := e.AvailableTechs(c.ID)
	if len(avail) == 0 {
		return gamedata.Tech{}, false
	}
	// 0.35: в живой партии советник ведёт страну по эпохам: без этого он
	// разменивался на дешёвые технологии старых эпох, и до Индустриальной
	// эры можно было не дойти за всю партию.
	eraKey := c.Era.Key()
	eraBest := gamedata.Tech{}
	eraFound := false
	// 0.35: в живой партии, если технологии текущей эпохи кончились
	// (например, в Индустриальной эре остались только ветви b_*_14/15,
	// закрытые цепочкой b_*_12 → b_*_13 из Раннего Нового времени), советник
	// берёт самую позднюю из доступных эпох, а не самые дешёвые древние
	// объедки: иначе он навсегда застревал на b_*_5…b_*_7 и до технологий
	// Индустриальной эры было не добраться.
	newestBest := gamedata.Tech{}
	newestRank := -1
	newestFound := false
	best := gamedata.Tech{}
	found := false
	for _, tech := range avail {
		if tech.SetsEra != "" {
			// Веха смены эпохи важнее всего — даже если требует мутацию
			// (как «Паровой двигатель» и «Доменные лёгкие»).
			return tech, true // Technologies() идёт в стабильном порядке каталога
		}
		if len(tech.RequiresMutations) > 0 {
			continue // прочие мутированные технологии оставляем на выбор игроку
		}
		if e.Soften {
			era, ok := ParseEra(tech.Era)
			if ok {
				if tech.Era == eraKey && (!eraFound || tech.Cost < eraBest.Cost) {
					eraBest = tech
					eraFound = true
				}
				if !newestFound || era.Rank() > newestRank || (era.Rank() == newestRank && tech.Cost < newestBest.Cost) {
					newestBest = tech
					newestRank = era.Rank()
					newestFound = true
				}
			}
		}
		if !found || tech.Cost < best.Cost {
			best = tech
			found = true
		}
	}
	if eraFound {
		return eraBest, true
	}
	if e.Soften && newestFound {
		return newestBest, true
	}
	if found {
		return best, true
	}
	// Редкий случай: доступны только мутированные технологии — берём самую дешёвую.
	best = avail[0]
	for _, tech := range avail[1:] {
		if tech.Cost < best.Cost {
			best = tech
		}
	}
	return best, true
}
