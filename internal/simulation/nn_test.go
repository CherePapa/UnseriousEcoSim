package simulation

import (
	"math"
	"testing"
)

// TestAINNModelShapeAndForward проверяет, что веса нейросети ИИ соответствуют
// архитектуре (70→24→23) и что сеть обучена (ненулевые веса), а прямой проход
// даёт конечные оценки.
func TestAINNModelShapeAndForward(t *testing.T) {
	if aiNNModel.In != aiNNInputDim() || aiNNModel.Hidden != aiNNHidden || aiNNModel.Out != aiNNOutputDim() {
		t.Fatalf("net shape %d→%d→%d does not match model %d→%d→%d",
			aiNNModel.In, aiNNModel.Hidden, aiNNModel.Out, aiNNInputDim(), aiNNHidden, aiNNOutputDim())
	}
	if len(aiNNModel.W1) != aiNNModel.Hidden*aiNNModel.In || len(aiNNModel.B1) != aiNNModel.Hidden ||
		len(aiNNModel.W2) != aiNNModel.Out*aiNNModel.Hidden || len(aiNNModel.B2) != aiNNModel.Out {
		t.Fatalf("weight slices lengths mismatch: W1=%d B1=%d W2=%d B2=%d",
			len(aiNNModel.W1), len(aiNNModel.B1), len(aiNNModel.W2), len(aiNNModel.B2))
	}
	nonZero := 0
	for _, v := range aiNNModel.W1 {
		if v != 0 {
			nonZero++
		}
	}
	if nonZero < len(aiNNModel.W1)/2 {
		t.Errorf("aiNNModel weights look untrained: only %d/%d non-zero W1", nonZero, len(aiNNModel.W1))
	}
	e := newTestEngine(t)
	c := e.Countries[firstID(e)]
	x := e.aiBuildingFeatures(c)
	if len(x) != aiNNInputDim() {
		t.Fatalf("features length = %d, want %d", len(x), aiNNInputDim())
	}
	for i, v := range x {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("feature %d is not finite: %v", i, v)
		}
	}
	y := aiNNForward(&aiNNModel, x)
	if len(y) != aiNNOutputDim() {
		t.Fatalf("forward output length = %d, want %d", len(y), aiNNOutputDim())
	}
	for i, v := range y {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("output %d is not finite: %v", i, v)
		}
	}
}

// TestAINNBuilds() проверяет, что ИИ с нейросетевым советником реально строит.
func TestAINNBuilds(t *testing.T) {
	e := NewEngine(42)
	ids := e.CountryIDs()
	e.PlayerCountry = ids[0]
	for i := 0; i < 40; i++ {
		e.Tick()
	}
	built := 0
	for _, id := range ids {
		if id == e.PlayerCountry {
			continue
		}
		for _, tile := range e.World.TilesByOwner(id) {
			built += len(tile.Buildings)
		}
	}
	if built == 0 {
		t.Error("AI with neural advisor built nothing in 40 ticks")
	}
}
