package usecases

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ekalinin/terago/pkg/core"
)

// readTimelineFiles writes YAML files and reads them back with calculated changes
func readTimelineFiles(t *testing.T, contents map[string]string) []core.TechnologiesFile {
	t.Helper()
	dir := t.TempDir()
	for name, content := range contents {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	files, err := ReadTechnologiesFiles(dir, core.DefaultMeta())
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func timelineTech(name, ring, previousName string) string {
	return "  - {name: " + name + ", ring: " + ring + ", quadrant: Languages, description: d, previous_name: \"" + previousName + "\"}\n"
}

func TestBuildTimeline(t *testing.T) {
	files := readTimelineFiles(t, map[string]string{
		"20240101.yaml": "technologies:\n" + timelineTech("Go", "Trial", "") + timelineTech("Old", "Adopt", "") + timelineTech("Perl", "Hold", ""),
		"20240102.yaml": "technologies:\n" + timelineTech("Go", "Adopt", "") + timelineTech("New", "Trial", "Old"),
		// Perl returned, the ring of Go is written as an alias
		"20240103.yaml": "technologies:\n" + timelineTech("Go", "adopt", "") + timelineTech("New", "Trial", "Old") + timelineTech("Perl", "Hold", ""),
	})
	data := buildTimeline(files, core.DefaultMeta())

	type state struct {
		id, moved int
		label     string
	}
	wantStates := [][]state{
		{{1, 0, "Go"}, {2, 0, "Old"}, {3, 0, "Perl"}},
		{{1, MovedValueImproved, "Go"}, {2, MovedValueDeprecated, "New"}},
		{{1, 0, "Go"}, {2, 0, "New"}, {3, MovedValueNew, "Perl"}},
	}
	wantChanges := [][]timelineChange{
		{},
		{{"Go", "Trial → Adopt"}, {"New", "renamed: Old → New, Adopt → Trial"}, {"Perl", "deleted from Hold"}},
		{{"Perl", "new in Hold"}},
	}
	for i, date := range data.Dates {
		var states []state
		for _, e := range date.Entries {
			states = append(states, state{e.ID, e.Moved, e.Label})
		}
		if !reflect.DeepEqual(states, wantStates[i]) {
			t.Errorf("%s: got entries %v, want %v", date.Date, states, wantStates[i])
		}
		if !reflect.DeepEqual(date.Changes, wantChanges[i]) {
			t.Errorf("%s: got changes %v, want %v", date.Date, date.Changes, wantChanges[i])
		}
	}
}

func TestTrackTechnologiesWithSameName(t *testing.T) {
	content := "technologies:\n" + timelineTech("Go", "Trial", "") + timelineTech("Go", "Adopt", "")
	files := readTimelineFiles(t, map[string]string{"20240101.yaml": content, "20240102.yaml": content})
	want := [][]int{{0, 1}, {0, 1}}
	if got := trackTechnologies(files); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestGenerateTimeline(t *testing.T) {
	files := readTimelineFiles(t, map[string]string{
		"20240101.yaml": "technologies:\n" + timelineTech("\"</script><b>\"", "Trial", ""),
	})
	g := GenerateTimeline{OutputDir: filepath.Join(t.TempDir(), "output"), Files: files, Meta: core.DefaultMeta()}
	output := filepath.Join(g.OutputDir, timelineFileName)

	// The second run overwrites the page
	for i := 0; i < 2; i++ {
		if err := g.Do(); err != nil {
			t.Fatal(err)
		}
		content, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		html := string(content)
		if !strings.Contains(html, `"date":"2024-01-01"`) {
			t.Error("the page doesn't contain the date")
		}
		if strings.Contains(html, "</script><b>") {
			t.Error("the name is not escaped")
		}
		if strings.Contains(html, "<script src") {
			t.Error("the page uses external scripts")
		}
		if err := os.WriteFile(output, nil, 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestGenerateTimelineErrors(t *testing.T) {
	files := readTimelineFiles(t, map[string]string{"20240101.yaml": "technologies:\n" + timelineTech("Go", "Trial", "")})
	meta := core.DefaultMeta()
	meta.Rings = meta.Rings[:3]
	for name, g := range map[string]GenerateTimeline{
		"no files": {Meta: core.DefaultMeta()},
		"3 rings":  {Files: files, Meta: meta},
	} {
		g.OutputDir = t.TempDir()
		if err := g.Do(); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}
