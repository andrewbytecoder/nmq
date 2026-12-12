package versionmng

import (
	"fmt"
	"strconv"
	"strings"
)

type CompareResult int

const (
	NoChange CompareResult = iota
	Upgradeable
	Rollbackable
)

func (r CompareResult) String() string {
	switch r {
	case Upgradeable:
		return "1"
	case Rollbackable:
		return "2"
	default:
		return "0"
	}
}

// CompareVersion compares two version strings and returns whether the new
// version is upgradeable, rollbackable, or unchanged relative to the old one.
func CompareVersion(newVersion, oldVersion string) (CompareResult, error) {
	newParts, err := splitVersion(newVersion)
	if err != nil {
		return NoChange, fmt.Errorf("invalid new version %q: %w", newVersion, err)
	}

	oldParts, err := splitVersion(oldVersion)
	if err != nil {
		return NoChange, fmt.Errorf("invalid old version %q: %w", oldVersion, err)
	}

	compare := compareVersionParts(newParts, oldParts)
	switch {
	case compare > 0:
		return Upgradeable, nil
	case compare < 0:
		return Rollbackable, nil
	default:
		return NoChange, nil
	}
}

func CompareVersionDisplay(newVersion, oldVersion string) (string, error) {
	result, err := CompareVersion(newVersion, oldVersion)
	if err != nil {
		return "", err
	}

	return result.String(), nil
}

func splitVersion(version string) ([]string, error) {
	version = strings.TrimSpace(version)
	if version == "" {
		return nil, fmt.Errorf("version is empty")
	}

	rawParts := strings.Split(version, "_")
	parts := make([]string, 0, len(rawParts))
	for _, part := range rawParts {
		part = normalizeVersionPart(part)
		if part == "" {
			return nil, fmt.Errorf("version contains empty section")
		}
		parts = append(parts, part)
	}

	return parts, nil
}

func normalizeVersionPart(part string) string {
	part = strings.TrimSpace(part)
	part = strings.TrimLeft(part, "Vv")
	return strings.TrimSpace(part)
}

func compareVersionParts(newParts, oldParts []string) int {
	maxLen := len(newParts)
	if len(oldParts) > maxLen {
		maxLen = len(oldParts)
	}

	for i := 0; i < maxLen; i++ {
		switch {
		case i >= len(newParts):
			return -1
		case i >= len(oldParts):
			return 1
		}

		compare := compareDotVersion(newParts[i], oldParts[i])
		if compare != 0 {
			return compare
		}
	}

	return 0
}

func compareDotVersion(newVersion, oldVersion string) int {
	newSegments := strings.Split(newVersion, ".")
	oldSegments := strings.Split(oldVersion, ".")

	maxLen := len(newSegments)
	if len(oldSegments) > maxLen {
		maxLen = len(oldSegments)
	}

	for i := 0; i < maxLen; i++ {
		switch {
		case i >= len(newSegments):
			return -1
		case i >= len(oldSegments):
			return 1
		}

		compare := compareSegment(newSegments[i], oldSegments[i])
		if compare != 0 {
			return compare
		}
	}

	return 0
}

func compareSegment(newSegment, oldSegment string) int {
	newSegment = strings.TrimSpace(newSegment)
	oldSegment = strings.TrimSpace(oldSegment)

	newInt, newErr := strconv.Atoi(newSegment)
	oldInt, oldErr := strconv.Atoi(oldSegment)
	if newErr == nil && oldErr == nil {
		switch {
		case newInt > oldInt:
			return 1
		case newInt < oldInt:
			return -1
		default:
			return 0
		}
	}

	switch strings.Compare(newSegment, oldSegment) {
	case 1:
		return 1
	case -1:
		return -1
	default:
		return 0
	}
}
