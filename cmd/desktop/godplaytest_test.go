package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGodHeadlessPlaytest (0.23) — отдельный плейтест режима бога: несколько
// божеств живут 320 дней, каждый день творят доступные чудеса, проверяют
// отсутствие отказов команд, конечность показателей и прогресс заповедей.
// Запускается только с ECOSIM_GOD_PLAYTEST=1 (как и обычный плейтест).
func TestGodHeadlessPlaytest(t *testing.T) {
	if os.Getenv("ECOSIM_GOD_PLAYTEST") != "1" {
		t.Skip("set ECOSIM_GOD_PLAYTEST=1 to run the god-mode playtest")
	}
	outPath := os.Getenv("ECOSIM_GOD_PLAYTEST_OUT")
	if outPath == "" {
		outPath = filepath.Join(os.TempDir(), "god_playtest_report.txt")
	}
	var log strings.Builder
	logf := func(format string, args ...any) {
		log.WriteString(fmt.Sprintf(format, args...))
		log.WriteByte('\n')
	}

	type scenario struct {
		deity    string
		days     int
		seed     int64
		chosen   bool
		campaign string
	}
	scenarios := []scenario{
		{"great_goose", 320, 42, false, "sandbox"},
		{"thunderer", 320, 43, false, "sandbox"},
		{"chaos", 320, 44, false, "sandbox"},
		{"ancient", 320, 45, false, "sandbox"},
		{"sea", 320, 46, true, "rivalry"},
		{"sun", 320, 47, false, "golden_path"},
		{"death", 320, 48, false, "doomsday"},
		{"sun", 330, 49, false, "second_coming"},
	}
	failures := 0

	for _, sc := range scenarios {
		app := NewApp(t.TempDir(), sc.seed, "")
		app.settingsPath = filepath.Join(t.TempDir(), "settings.json")
		if res := app.StartGodModeWithOptions(sc.deity, sc.chosen, sc.campaign); !res.OK {
			t.Fatalf("StartGodModeWithOptions(%s): %+v", sc.deity, res)
		}
		st := app.GetState()
		if st.God == nil {
			t.Fatalf("god view nil after StartGodModeWithOptions")
		}
		logf("======================================================================")
		logf("СЦЕНАРИЙ РЕЖИМА БОГА: %s (seed %d, дней: %d, сценарий «%s», избранный народ: %v)",
			st.God.DeityTitle, sc.seed, sc.days, st.God.ScenarioTitle, sc.chosen)
		logf("======================================================================")
		logf("Старт: стран %d, населения %d, вера %.0f, ранг «%s», пассивка «%s»; соперник «%s» (влияние %.0f), сценарий: %s",
			st.God.Countries, st.God.WorldPopulation, st.God.Faith, st.God.RankTitle, st.God.PassiveTitle,
			st.God.RivalTitle, st.God.RivalFavor, st.God.ScenarioGoal)
		if st.God.ChosenPeopleEnabled {
			first := st.God.CountriesList[0]
			if res := app.GodChoosePeople(first.ID); !res.OK {
				t.Fatalf("GodChoosePeople(%s): %+v", first.Name, res)
			}
			st = app.GetState()
			logf("Избранный народ: %s (благочестие %.0f)", st.God.ChosenCountryName, first.Piety)
		}

		rejects, casts, invalid := 0, 0, 0
		prayersAnswered := 0
		endingsSeen := map[string]bool{}
		actionIdx := 0
		seenPowers := map[string]bool{}
		avatarDescents, avatarMoves, avatarAscents := 0, 0, 0
		covenantsSealed, prodigiesSent, renames, peoplesCreated := 0, 0, 0, 0

		for day := 1; day <= sc.days; day++ {
			app.mu.Lock()
			app.game.Tick()
			app.mu.Unlock()

			st = app.GetState()
			if st.God == nil {
				t.Fatalf("day %d: god view disappeared", day)
			}
			if st.God.Ending != "" {
				endingsSeen[st.God.Ending] = true
				logf("  [день %d] ✦ Финал: %s — %s", st.God.EndingDay, st.God.EndingTitle, st.God.Ending)
				if res := app.DismissDivineEnding(); !res.OK {
					rejects++
					logf("  [день %d] ⚠ Не удалось закрыть финал: %s", day, res.Message)
				}
				st = app.GetState()
			}
			if st.God != nil && st.God.ScenarioResult != "" && !st.God.ScenarioResultDismissed {
				logf("  [день %d] 🎯 Сценарий «%s»: %s — %s", day, st.God.ScenarioTitle, st.God.ScenarioResultTitle, st.God.ScenarioResult)
				if res := app.GodDismissScenario(); !res.OK {
					rejects++
					logf("  [день %d] ⚠ Не удалось закрыть сценарий: %s", day, res.Message)
				}
				st = app.GetState()
			}

			// 0.25: сначала отвечаем на доступные молитвы смертных (до двух в день).
			for attempt := 0; attempt < 2; attempt++ {
				if st.God == nil {
					break
				}
				answered := false
				for _, pr := range st.God.Prayers {
					if !pr.CanAnswer {
						continue
					}
					res := app.GodAnswerPrayer(pr.ID)
					if !res.OK {
						rejects++
						logf("  [день %d] ⚠ Отказ ответа на молитву: %s (сила %s, страна %s)", day, res.Message, pr.PowerID, pr.CountryName)
					} else {
						prayersAnswered++
						casts++
						seenPowers[pr.PowerID] = true
						answered = true
					}
					st = app.GetState()
					break
				}
				if !answered || st.God == nil {
					break
				}
			}

			// До двух божественных действий в день, если хватает веры и кулдаунов.
			for attempt := 0; attempt < 2; attempt++ {
				if st.God == nil || len(st.God.CountriesList) == 0 {
					break
				}
				target := st.God.CountriesList[(actionIdx+day+attempt)%len(st.God.CountriesList)]
				if res := app.SelectTile(target.CapitalQ, target.CapitalR); !res.OK {
					rejects++
					logf("  [день %d] ⚠ Не удалось выбрать гекс (%d;%d): %s", day, target.CapitalQ, target.CapitalR, res.Message)
					break
				}
				st = app.GetState()
				var castable []GodPowerView
				for _, p := range st.God.Powers {
					if p.CanCast {
						castable = append(castable, p)
					}
				}
				if len(castable) == 0 {
					break
				}
				p := castable[actionIdx%len(castable)]
				res := app.GodAction(p.ID)
				if !res.OK {
					rejects++
					logf("  [день %d] ⚠ Отказ команды: %s (сила %s, цель %s)", day, res.Message, p.ID, target.Name)
					break
				}
				casts++
				seenPowers[p.ID] = true
				actionIdx++
				st = app.GetState()
				if st.God != nil && st.God.Ending != "" {
					break
				}
			}

			// 0.38 «Бог во плоти»: аватар, заветы, Небесный суд, наречение и творение.
			if st.God != nil && st.God.Ending == "" {
				g := st.God
				// Аватар: сойти, направить, вознестись (только когда интерфейс разрешает).
				if g.Avatar != nil && day%4 == 0 && len(g.CountriesList) > 0 {
					target := g.CountriesList[(day/4+actionIdx)%len(g.CountriesList)]
					if res := app.SelectTile(target.CapitalQ, target.CapitalR); res.OK {
						st = app.GetState()
						g = st.God
						if g.Avatar.Active && g.Avatar.CountryID != target.ID && g.AvatarMoveCan && g.Avatar.DaysInWorld >= 5 && g.Avatar.Visited < 3 {
							if res := app.GodMoveAvatar(target.ID); res.OK {
								avatarMoves++
								logf("  [день %d] 🪿 Аватар направлен в страну %s (%s)", day, target.Name, res.Message)
							} else {
								rejects++
								logf("  [день %d] ⚠ Отказ «Направить аватара»: %s", day, res.Message)
							}
							st = app.GetState()
							g = st.God
						} else if !g.Avatar.Active && g.AvatarDescendCan && day >= 8 && day%8 == 0 {
							if res := app.GodDescendAvatar(target.ID); res.OK {
								avatarDescents++
								logf("  [день %d] 🪿 Сошествие в страну %s (%s)", day, target.Name, res.Message)
							} else {
								rejects++
								logf("  [день %d] ⚠ Отказ «Сойти в мир»: %s (причина в интерфейсе: %s)", day, res.Message, g.AvatarDescendReason)
							}
							st = app.GetState()
							g = st.God
						}
						if g != nil && g.Avatar != nil && g.Avatar.Active && g.Avatar.DaysInWorld >= 22 {
							if res := app.GodAscendAvatar(); res.OK {
								avatarAscents++
								logf("  [день %d] 🪿 Аватар вознёсся (%s)", day, res.Message)
							} else {
								rejects++
								logf("  [день %d] ⚠ Отказ «Вознестись»: %s", day, res.Message)
							}
							st = app.GetState()
							g = st.God
						}
					}
				}
				// Заветы: заключаем, если есть свободный слот и предложение доступно.
				if g != nil && len(g.Covenants) < g.CovenantSlots && len(g.CountriesList) > 0 && day >= 15 && day%6 == 0 {
					target := g.CountriesList[(day+3)%len(g.CountriesList)]
					if res := app.SelectTile(target.CapitalQ, target.CapitalR); res.OK {
						st = app.GetState()
						g = st.God
						for _, off := range g.CovenantOffers {
							if !off.CanSeal {
								continue
							}
							if res := app.GodSealCovenant(target.ID, off.Kind); res.OK {
								covenantsSealed++
								logf("  [день %d] 📜 Завет заключён: %s — «%s» (%s)", day, target.Name, off.Title, off.Condition)
							} else {
								rejects++
								logf("  [день %d] ⚠ Отказ «Заключить завет»: %s", day, res.Message)
							}
							st = app.GetState()
							g = st.God
							break
						}
					}
				}
				// Небесный суд: посылаем великого человека, когда души и кулдаун позволяют.
				if g != nil && day%5 == 0 && len(g.CountriesList) > 0 {
					target := g.CountriesList[(day/5)%len(g.CountriesList)]
					if res := app.SelectTile(target.CapitalQ, target.CapitalR); res.OK {
						st = app.GetState()
						g = st.God
						for _, pr := range g.Prodigies {
							if !pr.CanSend {
								continue
							}
							if res := app.GodSendProdigy(pr.ID, target.ID); res.OK {
								prodigiesSent++
								logf("  [день %d] ⚖ Небесный суд: %s — %s", day, pr.Title, res.Message)
							} else {
								rejects++
								logf("  [день %d] ⚠ Отказ «Небесный суд»: %s", day, res.Message)
							}
							st = app.GetState()
							g = st.God
							break
						}
					}
				}
				// Наречение — один раз за партию.
				if g != nil && g.RenamesDone == 0 && day == 45 && g.Faith >= 30 && len(g.CountriesList) > 0 {
					target := g.CountriesList[0]
					if res := app.SelectTile(target.CapitalQ, target.CapitalR); res.OK {
						if res := app.GodRenameCountry(target.ID, "Гусиная Земля"); res.OK {
							renames++
							logf("  [день %d] ✍ Наречение: %s → «Гусиная Земля»", day, target.Name)
						} else {
							rejects++
							logf("  [день %d] ⚠ Отказ «Наречь»: %s", day, res.Message)
						}
						st = app.GetState()
					}
				}
				// Творение: новый народ на ничейной земле.
				if g != nil && g.PeoplesCreated < g.PeoplesMax && day >= 30 && day%35 == 0 {
					w := app.GetWorld()
					if len(w.Tiles) > 0 {
						for i := range w.Tiles {
							tl := w.Tiles[i]
							if tl.Owner != "" || tl.Terrain == "sea" {
								continue
							}
							if res := app.SelectTile(tl.Q, tl.R); !res.OK {
								continue
							}
							st = app.GetState()
							g = st.God
							for _, p := range g.Powers {
								if p.ID == "create_people" && p.CanCast {
									if res := app.GodAction("create_people"); res.OK {
										peoplesCreated++
										logf("  [день %d] 🌱 Сотворён народ: %s", day, res.Message)
									} else {
										rejects++
										logf("  [день %d] ⚠ Отказ «Сотворить народ»: %s", day, res.Message)
									}
									st = app.GetState()
									g = st.God
									break
								}
							}
							break
						}
					}
				}
			}

			// Проверка здравия мира каждые 10 дней.
			if day%10 == 0 {
				st = app.GetState()
				if st.God == nil {
					t.Fatalf("day %d: god view nil", day)
				}
				if math.IsNaN(st.God.Faith) || math.IsInf(st.God.Faith, 0) || st.God.Faith < 0 {
					invalid++
					logf("  [день %d] ⚠ Некорректная вера: %v", day, st.God.Faith)
				}
				alive := 0
				for _, c := range st.God.CountriesList {
					if c.Population > 0 {
						alive++
					}
					if c.Population < 0 || math.IsNaN(c.GDP) || math.IsInf(c.GDP, 0) ||
						math.IsNaN(c.Treasury) || math.IsInf(c.Treasury, 0) || math.IsNaN(c.Piety) {
						invalid++
						logf("  [день %d] ⚠ Некорректные показатели страны %s: pop=%d gdp=%v treasury=%v piety=%v",
							day, c.Name, c.Population, c.GDP, c.Treasury, c.Piety)
					}
				}
				if alive == 0 {
					invalid++
					logf("  [день %d] ⚠ В мире не осталось живых стран", day)
				}
				if math.IsNaN(st.God.Wrath) || math.IsInf(st.God.Wrath, 0) || st.God.Wrath < 0 || st.God.Wrath > 100 {
					invalid++
					logf("  [день %d] ⚠ Некорректный ропот: %v", day, st.God.Wrath)
				}
				if st.God.WrathTitle == "" {
					invalid++
					logf("  [день %d] ⚠ Пустое описание ропота", day)
				}
				if st.God.PrayerSlots < 3 || st.God.PrayerSlots > 4 {
					invalid++
					logf("  [день %d] ⚠ Некорректные слоты молитв: %d", day, st.God.PrayerSlots)
				}
			}
			if day%40 == 0 && st.God != nil {
				done := 0
				for _, cm := range st.God.Commandments {
					if cm.Done {
						done++
					}
				}
				logf("  [день %d] вера %.0f (+%.1f/д), всего %.0f, ранг «%s», чудес %d, войн %d, населения %d, заповедей %d/%d, молитв %d/%d, ропот %.0f (%s), заслуг %d/%d",
					day, st.God.Faith, st.God.FaithPerDay, st.God.FaithEarned, st.God.RankTitle,
					st.God.MiraclesCast, st.God.WorldWars, st.God.WorldPopulation, done, len(st.God.Commandments),
					st.God.PrayersAnswered, st.God.PrayersAnswered+len(st.God.Prayers)+st.God.PrayersIgnored,
					st.God.Wrath, st.God.WrathTitle, st.God.FeatsDone, st.God.FeatsTotal)
			}
		}

		st = app.GetState()
		fin := st.God
		if fin == nil {
			t.Fatalf("god state nil at end of scenario")
		}
		doneList := make([]string, 0)
		for _, cm := range fin.Commandments {
			if cm.Done {
				doneList = append(doneList, cm.Title)
			}
		}
		endList := make([]string, 0)
		for e := range endingsSeen {
			endList = append(endList, e)
		}
		featList := make([]string, 0)
		for _, f := range fin.Feats {
			if f.Done {
				featList = append(featList, f.Title)
			}
		}
		logf("  Итог: вера %.0f (всего %.0f), ранг «%s», чудес %d, разных сил %d, кара %d, миров %d, войн %d",
			fin.Faith, fin.FaithEarned, fin.RankTitle, fin.MiraclesCast, len(seenPowers), fin.CursesCast, fin.Countries, fin.WorldWars)
		logf("  Молитвы: отвечено %d, проигнорировано %d, слотов %d; ропот %.0f (пик %d); чума исцелена %d раз",
			fin.PrayersAnswered, fin.PrayersIgnored, fin.PrayerSlots, fin.Wrath, fin.WrathPeak, fin.PlaguesHealed)
		chosenName := "—"
		if fin.ChosenCountryName != "" {
			chosenName = fin.ChosenCountryName
		}
		logf("  Пантеон: соперник «%s» (влияние %.0f, «%s», штраф к вере %d%%); избранный народ: %s; сценарий «%s»: %s (%s)",
			fin.RivalTitle, fin.RivalFavor, fin.RivalStatus, fin.RivalPenaltyPct, chosenName, fin.ScenarioTitle, fin.ScenarioText, fin.ScenarioResult)
		logf("  0.38 «Бог во плоти»: воплощений %d (направлений %d, вознесений %d), заветов заключено %d (исполнено %d, нарушено %d, активно %d), великих людей %d, народов сотворено %d, святых земель %d, лжепророки изобличены %d, наречений %d",
			avatarDescents, avatarMoves, avatarAscents, fin.CovenantsSealed, fin.CovenantsFulfilled, fin.CovenantsBroken, len(fin.Covenants), fin.ProdigiesSent, fin.PeoplesCreated, fin.LandConsecrated, fin.RivalChampionsExposed, fin.RenamesDone)
		logf("  Заповеди: %s", strings.Join(doneList, ", "))
		logf("  Заслуги (%d/%d): %s", fin.FeatsDone, fin.FeatsTotal, strings.Join(featList, ", "))
		logf("  Финалы: %v", endList)
		logf("  Отказы и ошибки команд: %d", rejects)
		logf("  Некорректные показатели: %d", invalid)
		logf("")

		if rejects > 0 {
			failures++
			t.Errorf("%s: %d rejected god commands", sc.deity, rejects)
		}
		if invalid > 0 {
			failures++
			t.Errorf("%s: %d invalid world stats", sc.deity, invalid)
		}
		if casts == 0 {
			failures++
			t.Errorf("%s: god bot cast no powers", sc.deity)
		}
		if len(seenPowers) < 5 {
			failures++
			t.Errorf("%s: god bot used only %d distinct powers: %v", sc.deity, len(seenPowers), seenPowers)
		}
		if len(doneList) == 0 {
			failures++
			t.Errorf("%s: god bot completed no commandments", sc.deity)
		}
		if fin.PrayersAnswered == 0 {
			failures++
			t.Errorf("%s: god bot answered no prayers", sc.deity)
		}
		if fin.FeatsDone == 0 {
			failures++
			t.Errorf("%s: god bot unlocked no feats", sc.deity)
		}
		if fin.Wrath < 0 || fin.Wrath > 100 {
			failures++
			t.Errorf("%s: wrath out of range: %v", sc.deity, fin.Wrath)
		}
		if fin.RivalDeity == "" || fin.RivalDeity == fin.Deity {
			failures++
			t.Errorf("%s: rival deity not set: rival=%q deity=%q", sc.deity, fin.RivalDeity, fin.Deity)
		}
		if sc.chosen && fin.ChosenCountryID == "" {
			failures++
			t.Errorf("%s: chosen people enabled but not picked", sc.deity)
		}
		if sc.campaign != "sandbox" && fin.ScenarioResult == "" {
			failures++
			t.Errorf("%s: scenario %q has no result after %d days", sc.deity, sc.campaign, sc.days)
		}
		if len(app.game.Engine.Countries) == 0 {
			failures++
			t.Errorf("%s: world lost all countries", sc.deity)
		}
		if avatarDescents == 0 {
			failures++
			t.Errorf("%s: god bot never descended as an avatar", sc.deity)
		}
		if prodigiesSent == 0 {
			failures++
			t.Errorf("%s: god bot sent no heavenly prodigies", sc.deity)
		}
		if fin.FeatsDone < 5 {
			failures++
			t.Errorf("%s: too few feats unlocked: %d", sc.deity, fin.FeatsDone)
		}
	}

	if err := os.WriteFile(outPath, []byte(log.String()), 0o644); err != nil {
		t.Fatalf("write god playtest report: %v", err)
	}
	t.Logf("god playtest report written to %s (%d bytes)", outPath, len(log.String()))
	if failures > 0 {
		t.Fatalf("god playtest failed with %d problems", failures)
	}
}
