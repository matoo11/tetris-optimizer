package solver

import (
	"testing"

	"tetris/internal/model"
)

func TestOrientations_UniqueCount(t *testing.T) {
	// A straight line (I): cells (0,0),(1,0),(2,0),(3,0)
	cells := []model.Point{{0, 0}, {1, 0}, {2, 0}, {3, 0}}
	outs := uniqueOrientations(cells)
	if len(outs) != 2 { // vertical & horizontal
		t.Fatalf("expected 2 orientations, got %d", len(outs))
	}
}
