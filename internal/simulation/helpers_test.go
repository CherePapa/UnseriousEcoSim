package simulation

// Вспомогательные функции для тестов: страны теперь генерируются случайно,
// поэтому тесты не привязаны к конкретным ID, а берут их из движка.

func firstID(e *Engine) string  { return e.CountryIDs()[0] }
func secondID(e *Engine) string { return e.CountryIDs()[1] }
func thirdID(e *Engine) string  { return e.CountryIDs()[2] }

func firstCountry(e *Engine) *Country  { return e.Countries[firstID(e)] }
func secondCountry(e *Engine) *Country { return e.Countries[secondID(e)] }
func thirdCountry(e *Engine) *Country  { return e.Countries[thirdID(e)] }

// neutralModifiers убирает политические, «настроенческие» и правительственные
// бонусы страны, чтобы тест проверял чистую механику.
func neutralModifiers(c *Country) {
	c.Government = ""
	c.Ruler = &Ruler{Name: "Тест", Quirk: "none", TicksLeft: 1 << 30}
	c.Privileges = nil
	c.TribeGifts = nil
	c.Estates = nil
}
