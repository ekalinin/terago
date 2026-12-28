package usecases

import (
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"log"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ekalinin/terago/pkg/core"
	"github.com/ekalinin/terago/pkg/radar"
)

// timelineFileName is the name of the page with all radars
const timelineFileName = "timeline.html"

// timelineEntry is a technology on the radar of a single date.
// ID is the same for all dates, it's also the number shown on the blip.
type timelineEntry struct {
	ID          int     `json:"id"`
	Quadrant    int     `json:"quadrant"`
	Ring        int     `json:"ring"`
	Moved       int     `json:"moved"`
	Label       string  `json:"label"`
	Description string  `json:"description"`
	X           float64 `json:"x"`
	Y           float64 `json:"y"`
}

// timelineChange is a difference from the previous date
type timelineChange struct {
	Label  string `json:"label"`
	Status string `json:"status"`
}

// timelineDate is the radar of a single date
type timelineDate struct {
	Date    string           `json:"date"`
	Entries []timelineEntry  `json:"entries"`
	Changes []timelineChange `json:"changes"`
}

// timelineData is the data of the whole page
type timelineData struct {
	Scale float64        `json:"scale"`
	Radii []float64      `json:"radii"`
	Dates []timelineDate `json:"dates"`
}

// timelinePage is the data for the HTML template
type timelinePage struct {
	core.RadarData
	TimelineJSON template.JS
	TimelineJS   template.JS
}

// technologyKey identifies a technology within a single file.
// Index distinguishes technologies with the same name.
type technologyKey struct {
	Name  string
	Index int
}

// trackTechnologies returns IDs of the technologies for each file.
// The ID stays the same if a technology was moved, renamed, or deleted and then returned.
func trackTechnologies(files []core.TechnologiesFile) [][]int {
	result := make([][]int, len(files))
	known := make(map[technologyKey]int) // last known name -> ID
	nextID := 0

	for i, file := range files {
		result[i] = make([]int, len(file.Technologies))
		counts := make(map[string]int)

		for j, tech := range file.Technologies {
			key := technologyKey{Name: tech.Name, Index: counts[tech.Name]}
			counts[tech.Name]++

			id, exists := known[key]
			if tech.IsRenamed {
				previousKey := technologyKey{Name: tech.PreviousName}
				id, exists = known[previousKey]
				delete(known, previousKey)
			}
			if !exists {
				id = nextID
				nextID++
			}
			known[key] = id
			result[i][j] = id
		}
	}

	return result
}

// numberTechnologies replaces IDs with numbers starting from 1.
// Technologies are ordered by their last state in the same way as on the regular page:
// by quadrant (clockwise from the top left), ring and name.
func numberTechnologies(files []core.TechnologiesFile, ids [][]int, meta core.Meta) {
	last := make(map[int]core.Technology)
	for i, file := range files {
		for j, tech := range file.Technologies {
			last[ids[i][j]] = tech
		}
	}

	order := make([]int, 0, len(last))
	for id := range last {
		order = append(order, id)
	}
	sort.Slice(order, func(i, j int) bool {
		a, b := last[order[i]], last[order[j]]
		quadrantOrder := []int{3, 2, 0, 1}
		quadrantA := quadrantOrder[getQuadrantIndex(a.Quadrant, meta.Quadrants)]
		quadrantB := quadrantOrder[getQuadrantIndex(b.Quadrant, meta.Quadrants)]
		if quadrantA != quadrantB {
			return quadrantA < quadrantB
		}
		ringA, ringB := getRingIndex(a.Ring, meta.Rings), getRingIndex(b.Ring, meta.Rings)
		if ringA != ringB {
			return ringA < ringB
		}
		nameA, nameB := strings.ToLower(a.Name), strings.ToLower(b.Name)
		if nameA != nameB {
			return nameA < nameB
		}
		return order[i] < order[j]
	})

	numbers := make(map[int]int, len(order))
	for i, id := range order {
		numbers[id] = i + 1
	}
	for i := range ids {
		for j := range ids[i] {
			ids[i][j] = numbers[ids[i][j]]
		}
	}
}

// buildTimeline converts radars of all dates to the data of the timeline page
func buildTimeline(files []core.TechnologiesFile, meta core.Meta) timelineData {
	ids := trackTechnologies(files)
	numberTechnologies(files, ids, meta)

	sectors := make([]map[int]sector, len(files))
	for i, file := range files {
		sectors[i] = make(map[int]sector)
		for j, tech := range file.Technologies {
			if !tech.IsDeleted {
				sectors[i][ids[i][j]] = sector{
					Quadrant: getQuadrantIndex(tech.Quadrant, meta.Quadrants),
					Ring:     getRingIndex(tech.Ring, meta.Rings),
				}
			}
		}
	}
	positions, scale := layoutTimeline(sectors)

	data := timelineData{Scale: scale, Radii: timelineRadii}
	for i, file := range files {
		// Empty slices instead of nil, to get [] in JSON
		date := timelineDate{
			Date:    formatDate(file.Date),
			Entries: []timelineEntry{},
			Changes: []timelineChange{},
		}

		for j, tech := range file.Technologies {
			id := ids[i][j]
			if tech.IsDeleted {
				date.Changes = append(date.Changes, timelineChange{
					Label:  tech.Name,
					Status: "deleted from " + tech.Ring,
				})
				continue
			}

			current := sectors[i][id]
			moved := MovedValueUnchanged
			// There is nothing to compare the first radar with
			if i > 0 {
				var status string
				previous, exists := sectors[i-1][id]
				moved, status = compareWithPrevious(tech, current, previous, exists, meta)
				if status != "" {
					date.Changes = append(date.Changes, timelineChange{Label: tech.Name, Status: status})
				}
			}

			position := positions[i][id]
			date.Entries = append(date.Entries, timelineEntry{
				ID:          id,
				Quadrant:    current.Quadrant,
				Ring:        current.Ring,
				Moved:       moved,
				Label:       tech.Name,
				Description: tech.Description,
				X:           math.Round(position.X*100) / 100,
				Y:           math.Round(position.Y*100) / 100,
			})
		}
		sort.Slice(date.Entries, func(a, b int) bool {
			return date.Entries[a].ID < date.Entries[b].ID
		})

		data.Dates = append(data.Dates, date)
	}

	return data
}

// compareWithPrevious returns the moved value and the description of the changes
func compareWithPrevious(tech core.Technology, current, previous sector, exists bool, meta core.Meta) (int, string) {
	if !exists {
		return MovedValueNew, "new in " + meta.Rings[current.Ring].Name
	}

	moved := MovedValueUnchanged
	var changes []string
	if tech.IsRenamed {
		changes = append(changes, "renamed: "+tech.PreviousName+" → "+tech.Name)
	}
	if current.Ring != previous.Ring {
		moved = MovedValueDeprecated
		if current.Ring < previous.Ring {
			moved = MovedValueImproved
		}
		changes = append(changes, meta.Rings[previous.Ring].Name+" → "+meta.Rings[current.Ring].Name)
	}
	if current.Quadrant != previous.Quadrant {
		changes = append(changes, meta.Quadrants[previous.Quadrant].Name+" → "+meta.Quadrants[current.Quadrant].Name)
	}
	return moved, strings.Join(changes, ", ")
}

// GenerateTimeline represents the generation of a single page with radars of all dates.
type GenerateTimeline struct {
	OutputDir string
	Files     []core.TechnologiesFile
	Meta      core.Meta
	Verbose   bool
}

// Do generates the page. An existing page is always overwritten,
// because it has to contain all dates.
func (g *GenerateTimeline) Do() error {
	if len(g.Files) == 0 {
		return errors.New("no radars found for the timeline")
	}
	if len(g.Meta.Quadrants) != 4 || len(g.Meta.Rings) != len(timelineRadii) {
		return fmt.Errorf("timeline requires 4 quadrants and %d rings, got %d and %d",
			len(timelineRadii), len(g.Meta.Quadrants), len(g.Meta.Rings))
	}

	tmpl, err := template.New("timeline").Parse(radar.TimelineHTML)
	if err != nil {
		return err
	}

	timelineJSON, err := json.Marshal(buildTimeline(g.Files, g.Meta))
	if err != nil {
		return err
	}
	page := timelinePage{
		RadarData: core.RadarData{
			Title:       g.Meta.Title,
			Version:     core.Version,
			GeneratedAt: time.Now().Format("2006-01-02 15:04:05"),
			Quadrants:   g.Meta.Quadrants,
			Rings:       g.Meta.Rings,
		},
		TimelineJSON: template.JS(timelineJSON),
		TimelineJS:   template.JS(radar.TimelineJS),
	}
	if err := page.UpdateJSON(); err != nil {
		return err
	}

	if err := os.MkdirAll(g.OutputDir, 0755); err != nil {
		return err
	}
	f, err := os.Create(filepath.Join(g.OutputDir, timelineFileName))
	if err != nil {
		return err
	}
	if err := tmpl.Execute(f, page); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}

	if g.Verbose {
		log.Printf("Generated %s", timelineFileName)
	}
	return nil
}
