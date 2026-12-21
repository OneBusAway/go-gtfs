package gtfs

import "testing"

func TestNormalisePolygonsRequiresClosedRings(t *testing.T) {
	closed2D := [][]float64{
		{0, 0},
		{1, 0},
		{1, 1},
		{0, 1},
		{0, 0},
	}

	open2D := [][]float64{
		{0, 0},
		{1, 0},
		{1, 1},
		{0, 1},
	}

	closed3D := [][]float64{
		{0, 0, 5},
		{1, 0, 5},
		{1, 1, 5},
		{0, 1, 5},
		{0, 0, 5},
	}

	altitudeMismatch := [][]float64{
		{0, 0, 5},
		{1, 0, 5},
		{1, 1, 5},
		{0, 1, 5},
		{0, 0, 9},
	}

	dimensionMismatch := [][]float64{
		{0, 0},
		{1, 0},
		{1, 1},
		{0, 1},
		{0, 0, 0},
	}

	openHole := [][]float64{
		{0.2, 0.2},
		{0.8, 0.2},
		{0.8, 0.8},
		{0.2, 0.8},
	}

	shortHole := [][]float64{
		{0.2, 0.2},
		{0.8, 0.8},
	}

	tests := []struct {
		name             string
		polygons         [][][][]float64
		wantErr          bool
		wantDroppedHoles int
	}{
		{
			name:     "closed exterior ring",
			polygons: [][][][]float64{{closed2D}},
		},
		{
			name:     "unclosed exterior ring",
			polygons: [][][][]float64{{open2D}},
			wantErr:  true,
		},
		{
			name:     "unclosed interior ring",
			polygons: [][][][]float64{{closed2D, openHole}},
			wantErr:  true,
		},
		{
			name:     "closed three-dimensional ring",
			polygons: [][][][]float64{{closed3D}},
		},
		{
			name:     "different endpoint altitude",
			polygons: [][][][]float64{{altitudeMismatch}},
			wantErr:  true,
		},
		{
			name:     "different endpoint dimensions",
			polygons: [][][][]float64{{dimensionMismatch}},
			wantErr:  true,
		},
		{
			name:     "unclosed multipolygon ring",
			polygons: [][][][]float64{{closed2D}, {open2D}},
			wantErr:  true,
		},
		{
			name:             "short hole remains dropped",
			polygons:         [][][][]float64{{closed2D, shortHole}},
			wantDroppedHoles: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, droppedHoles, err := normalisePolygons(tt.polygons)

			if tt.wantErr {
				if err == nil {
					t.Fatal("normalisePolygons() error = nil, want an error")
				}
				return
			}

			if err != nil {
				t.Fatalf("normalisePolygons() error = %v", err)
			}

			if len(droppedHoles) != tt.wantDroppedHoles {
				t.Errorf(
					"dropped holes = %d, want %d",
					len(droppedHoles),
					tt.wantDroppedHoles,
				)
			}
		})
	}
}
