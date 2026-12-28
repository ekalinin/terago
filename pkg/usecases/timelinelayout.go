package usecases

import (
	"math"
	"sort"
)

const (
	// Distance between the centers of neighbouring blips at scale 1
	blipSpacing = 24.0
	// Distance from the center of a blip to the borders of its sector at scale 1
	blipPadding = 15.0
	// Radius of the empty area in the center of the radar
	centerRadius = 15.0
)

// timelineRadii are outer radii of the rings (same as in the Zalando radar)
var timelineRadii = []float64{130, 220, 310, 400}

// point is a position on the radar relative to its center (Y goes down, as in SVG)
type point struct {
	X, Y float64
}

func (p point) distance(other point) float64 {
	return math.Hypot(p.X-other.X, p.Y-other.Y)
}

// sector is an intersection of a quadrant and a ring
type sector struct {
	Quadrant, Ring int
}

// buildSlots returns non-overlapping positions for blips inside the sector.
// Quadrants go clockwise from the bottom right, as in the Zalando radar.
func buildSlots(s sector, scale float64) []point {
	spacing := blipSpacing * scale
	padding := blipPadding * scale

	inner := centerRadius
	if s.Ring > 0 {
		inner = timelineRadii[s.Ring-1]
	}
	inner += padding
	outer := timelineRadii[s.Ring] - padding

	var slots []point
	arcs := int((outer-inner)/spacing) + 1
	for i := 0; i < arcs; i++ {
		radius := (inner + outer) / 2
		if arcs > 1 {
			radius = inner + (outer-inner)*float64(i)/float64(arcs-1)
		}

		// Keep the padding from the axes
		margin := math.Asin(padding / radius)
		available := math.Pi/2 - 2*margin
		if available < 0 {
			continue
		}
		count := int(available/(2*math.Asin(spacing/2/radius))) + 1
		for j := 0; j < count; j++ {
			angle := math.Pi / 4
			if count > 1 {
				angle = margin + available*float64(j)/float64(count-1)
			}
			angle += float64(s.Quadrant) * math.Pi / 2
			slots = append(slots, point{X: radius * math.Cos(angle), Y: radius * math.Sin(angle)})
		}
	}

	return slots
}

// layoutTimeline returns positions of the blips for each date and the scale of the blips.
// The input contains sectors of the technologies (by technology ID) for each date.
// A technology keeps its position until it leaves the sector.
func layoutTimeline(dates []map[int]sector) ([]map[int]point, float64) {
	// The number of required slots is the maximum number of simultaneous technologies
	required := make(map[sector]int)
	for _, sectors := range dates {
		counts := make(map[sector]int)
		for _, s := range sectors {
			counts[s]++
			required[s] = max(required[s], counts[s])
		}
	}

	// Decrease the blips until all of them fit
	scale := 1.0
	for !fitsScale(required, scale) {
		scale *= 0.95
	}

	slots := make(map[sector][]point)
	taken := make(map[sector]map[int]int) // slot index -> technology ID
	for s := range required {
		slots[s] = buildSlots(s, scale)
		taken[s] = make(map[int]int)
	}

	result := make([]map[int]point, len(dates))
	for i, sectors := range dates {
		result[i] = make(map[int]point, len(sectors))

		// Release slots of the technologies that left their sectors
		for s, ids := range taken {
			for slot, id := range ids {
				if current, exists := sectors[id]; !exists || current != s {
					delete(ids, slot)
					continue
				}
				result[i][id] = slots[s][slot]
			}
		}

		// Sort IDs to get the same layout on each run
		var pending []int
		for id := range sectors {
			if _, placed := result[i][id]; !placed {
				pending = append(pending, id)
			}
		}
		sort.Ints(pending)

		for _, id := range pending {
			s := sectors[id]
			var from *point
			if i > 0 && dates[i-1][id].Quadrant == s.Quadrant {
				if previous, exists := result[i-1][id]; exists {
					from = &previous
				}
			}
			slot := chooseSlot(slots[s], taken[s], from)
			taken[s][slot] = id
			result[i][id] = slots[s][slot]
		}
	}

	return result, scale
}

// fitsScale checks that all sectors have enough slots at the given scale
func fitsScale(required map[sector]int, scale float64) bool {
	for s, count := range required {
		if len(buildSlots(s, scale)) < count {
			return false
		}
	}
	return true
}

// chooseSlot returns the index of the best free slot.
// A technology moved from another ring gets the slot closest to its previous position,
// the others get the slot farthest from the taken ones.
func chooseSlot(slots []point, taken map[int]int, from *point) int {
	best := -1
	bestScore := math.Inf(-1)
	for i, slot := range slots {
		if _, isTaken := taken[i]; isTaken {
			continue
		}

		score := math.Inf(1)
		if from != nil {
			score = -slot.distance(*from)
		} else {
			for j := range taken {
				score = math.Min(score, slot.distance(slots[j]))
			}
			if len(taken) == 0 {
				// Start from the middle of the sector
				first, last := slots[0], slots[len(slots)-1]
				score = -math.Abs(slot.distance(first) - slot.distance(last))
			}
		}
		if score > bestScore {
			best, bestScore = i, score
		}
	}
	return best
}
