package usecases

import (
	"math"
	"reflect"
	"testing"
)

func checkLayout(t *testing.T, dates []map[int]sector) float64 {
	t.Helper()
	positions, scale := layoutTimeline(dates)
	for i, sectors := range dates {
		if len(positions[i]) != len(sectors) {
			t.Fatalf("date %d: got %d positions, want %d", i, len(positions[i]), len(sectors))
		}
		for id, s := range sectors {
			p := positions[i][id]

			// Inside the sector
			radius := math.Hypot(p.X, p.Y)
			inner := 0.0
			if s.Ring > 0 {
				inner = timelineRadii[s.Ring-1]
			}
			angle := math.Mod(math.Atan2(p.Y, p.X)+2*math.Pi, 2*math.Pi)
			if radius <= inner || radius >= timelineRadii[s.Ring] || int(angle/(math.Pi/2)) != s.Quadrant {
				t.Errorf("date %d: technology %d is outside of %+v: %+v", i, id, s, p)
			}

			// No overlaps
			for other, otherPosition := range positions[i] {
				if other != id && p.distance(otherPosition) < blipSpacing*scale-1e-6 {
					t.Errorf("date %d: technologies %d and %d overlap", i, id, other)
				}
			}

			// Same position in the same sector
			if i > 0 {
				if previous, exists := dates[i-1][id]; exists && previous == s && positions[i-1][id] != p {
					t.Errorf("date %d: technology %d changed its position", i, id)
				}
			}
		}
	}
	return scale
}

func TestLayoutTimeline(t *testing.T) {
	// 80 technologies, on each date some of them are moved, deleted or returned
	var dates []map[int]sector
	for date := 0; date < 6; date++ {
		sectors := make(map[int]sector)
		for id := 0; id < 80; id++ {
			if (id+date)%7 == 0 {
				continue
			}
			ring := id / 4 % 4
			if id%5 == 0 {
				ring = (ring + date) % 4
			}
			sectors[id] = sector{Quadrant: id % 4, Ring: ring}
		}
		dates = append(dates, sectors)
	}

	if scale := checkLayout(t, dates); scale != 1 {
		t.Errorf("got scale %v, want 1", scale)
	}

	first, _ := layoutTimeline(dates)
	second, _ := layoutTimeline(dates)
	if !reflect.DeepEqual(first, second) {
		t.Error("layout is not deterministic")
	}
}

func TestLayoutTimelineDecreasesBlips(t *testing.T) {
	sectors := make(map[int]sector)
	for id := 0; id < 60; id++ {
		sectors[id] = sector{Quadrant: 2, Ring: 0}
	}
	if scale := checkLayout(t, []map[int]sector{sectors}); scale >= 1 {
		t.Errorf("got scale %v, want less than 1", scale)
	}
}
