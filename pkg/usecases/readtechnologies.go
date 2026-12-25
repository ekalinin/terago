package usecases

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/ekalinin/terago/pkg/core"
	"gopkg.in/yaml.v3"
)

// GetRadarFiles returns a sorted list of YAML files that match the pattern from meta.
func GetRadarFiles(inputDir string, meta core.Meta) ([]string, error) {
	// Get all YAML files in the directory
	files, err := filepath.Glob(filepath.Join(inputDir, "*.yaml"))
	if err != nil {
		return nil, fmt.Errorf("error reading directory: %v", err)
	}

	// Get file name pattern from meta or use default YYYYMMDD.yaml pattern
	datePattern := regexp.MustCompile(meta.FileNamePattern)
	var validFiles []string
	for _, file := range files {
		baseName := filepath.Base(file)
		if datePattern.MatchString(baseName) {
			validFiles = append(validFiles, file)
		}
	}

	// Sort files by date (filename)
	sort.Slice(validFiles, func(i, j int) bool {
		fileNameI := filepath.Base(validFiles[i])
		fileNameJ := filepath.Base(validFiles[j])
		return strings.Compare(fileNameI, fileNameJ) < 0
	})

	return validFiles, nil
}

// ReadTechnologiesFiles reads all Technologies files in the specified directory.
func ReadTechnologiesFiles(inputDir string, meta core.Meta) ([]core.TechnologiesFile, error) {
	var technologiesFiles []core.TechnologiesFile

	// Get all valid YAML files
	validFiles, err := GetRadarFiles(inputDir, meta)
	if err != nil {
		return technologiesFiles, err
	}

	// Process each file in order
	var previousTechnologies []core.Technology
	for _, file := range validFiles {
		fileName := filepath.Base(file)
		// fmt.Printf("Processing file: %s\n", fileName)

		// Extract date from filename (without .yaml extension)
		dateStr := strings.TrimSuffix(fileName, ".yaml")

		// Parse YAML file
		technologiesFile, err := readTechnologiesFile(file, meta)
		if err != nil {
			return technologiesFiles, fmt.Errorf("error processing file %s: %v", file, err)
		}

		// Set the date in the file
		technologiesFile.Date = dateStr

		// Compare with previous period to identify changes
		if previousTechnologies != nil {
			markChanges(&technologiesFile.Technologies, previousTechnologies)
		} else {
			// If this is the first file, mark all as new
			for i := range technologiesFile.Technologies {
				technologiesFile.Technologies[i].IsNew = true
			}
		}

		// Save current technologies for next comparison
		previousTechnologies = technologiesFile.Technologies

		// Add to result
		technologiesFiles = append(technologiesFiles, technologiesFile)
	}

	return technologiesFiles, nil
}

// readTechnologiesFile reads and validates a single technologies YAML file.
func readTechnologiesFile(filePath string, meta core.Meta) (core.TechnologiesFile, error) {
	var technologiesFile core.TechnologiesFile

	// Read file content
	data, err := os.ReadFile(filePath)
	if err != nil {
		return technologiesFile, fmt.Errorf("error reading file: %v", err)
	}

	// Parse YAML content
	if err := yaml.Unmarshal(data, &technologiesFile); err != nil {
		return technologiesFile, fmt.Errorf("error parsing YAML: %v", err)
	}

	// Validate rings and quadrants
	if err := technologiesFile.ValidateRingsAndQuadrants(meta); err != nil {
		return technologiesFile, fmt.Errorf("validation error in file %s: %v", filePath, err)
	}

	return technologiesFile, nil
}

// markChanges compares current technologies with previous ones and marks changes.
// Technologies are matched by name, then by previous_name (renamed technologies).
// It also appends deleted technologies (present in previous but not in current) to the current slice.
func markChanges(current *[]core.Technology, previous []core.Technology) {
	// Create a map of previous technologies for quick lookup
	previousMap := make(map[string]core.Technology)
	for _, tech := range previous {
		// Skip technologies that were already deleted in the previous period
		if tech.IsDeleted {
			continue
		}
		previousMap[tech.Name] = tech
	}

	// Create a map of current technologies to track which ones were found
	currentMap := make(map[string]bool)
	for _, tech := range *current {
		currentMap[tech.Name] = true
	}

	// Old names of the renamed technologies
	renamedFrom := make(map[string]bool)

	// Check each current technology
	for i, tech := range *current {
		prevTech, exists := previousMap[tech.Name]
		// It's a rename only if the old name is gone and not claimed by another technology
		if !exists && !currentMap[tech.PreviousName] && !renamedFrom[tech.PreviousName] {
			prevTech, exists = previousMap[tech.PreviousName]
			if exists {
				(*current)[i].IsRenamed = true
				renamedFrom[tech.PreviousName] = true
			}
		}
		if exists {
			// Technology existed before, check if ring changed
			if prevTech.Ring != tech.Ring {
				(*current)[i].IsMoved = true
				(*current)[i].PreviousRing = prevTech.Ring
			}
			(*current)[i].IsNew = false
		} else {
			// New technology
			(*current)[i].IsNew = true
		}
	}

	// Find deleted technologies (in previous but not in current)
	for _, prevTech := range previous {
		if !prevTech.IsDeleted && !currentMap[prevTech.Name] && !renamedFrom[prevTech.Name] {
			// This technology was deleted
			deletedTech := prevTech
			deletedTech.IsDeleted = true
			deletedTech.IsNew = false
			deletedTech.IsMoved = false
			deletedTech.IsRenamed = false
			*current = append(*current, deletedTech)
		}
	}
}
