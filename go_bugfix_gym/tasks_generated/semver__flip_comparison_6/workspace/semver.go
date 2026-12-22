// Package semver parses and orders semantic versions like 1.4.2-rc.1.
package semver

import (
	"fmt"
	"strconv"
	"strings"
)

// Version is MAJOR.MINOR.PATCH with optional dot-separated pre-release identifiers.
type Version struct {
	Major, Minor, Patch int
	Prerelease          []string
}

// Parse reads "1.2.3" or "v1.2.3-beta.2". Build metadata is not supported.
func Parse(text string) (Version, error) {
	text = strings.TrimPrefix(text, "v")
	core, prerelease, hasPrerelease := strings.Cut(text, "-")
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return Version{}, fmt.Errorf("semver: %q needs major.minor.patch", text)
	}
	var numbers [3]int
	for index, part := range parts {
		if part == "" || (len(part) >= 1 && part[0] == '0') {
			return Version{}, fmt.Errorf("semver: bad number %q", part)
		}
		value, err := strconv.Atoi(part)
		if err != nil || value < 0 {
			return Version{}, fmt.Errorf("semver: bad number %q", part)
		}
		numbers[index] = value
	}
	version := Version{Major: numbers[0], Minor: numbers[1], Patch: numbers[2]}
	if hasPrerelease {
		version.Prerelease = strings.Split(prerelease, ".")
		for _, identifier := range version.Prerelease {
			if identifier == "" {
				return Version{}, fmt.Errorf("semver: empty pre-release identifier in %q", text)
			}
		}
	}
	return version, nil
}

// String formats the version without a "v" prefix.
func (version Version) String() string {
	text := fmt.Sprintf("%d.%d.%d", version.Major, version.Minor, version.Patch)
	if len(version.Prerelease) > 0 {
		text += "-" + strings.Join(version.Prerelease, ".")
	}
	return text
}

// Compare returns -1, 0 or 1. A pre-release sorts before the same release.
func Compare(a, b Version) int {
	if a.Major != b.Major {
		return sign(a.Major - b.Major)
	}
	if a.Minor != b.Minor {
		return sign(a.Minor - b.Minor)
	}
	if a.Patch != b.Patch {
		return sign(a.Patch - b.Patch)
	}
	switch {
	case len(a.Prerelease) == 0 && len(b.Prerelease) == 0:
		return 0
	case len(a.Prerelease) == 0:
		return 1
	case len(b.Prerelease) == 0:
		return -1
	}
	for index := 0; index < len(a.Prerelease) && index < len(b.Prerelease); index++ {
		if result := compareIdentifier(a.Prerelease[index], b.Prerelease[index]); result != 0 {
			return result
		}
	}
	return sign(len(a.Prerelease) - len(b.Prerelease))
}

// Numeric identifiers compare as numbers and sort before alphanumeric ones.
func compareIdentifier(a, b string) int {
	numberA, errA := strconv.Atoi(a)
	numberB, errB := strconv.Atoi(b)
	switch {
	case errA == nil && errB == nil:
		return sign(numberA - numberB)
	case errA == nil:
		return -1
	case errB == nil:
		return 1
	}
	return strings.Compare(a, b)
}

func sign(value int) int {
	if value < 0 {
		return -1
	}
	if value > 0 {
		return 1
	}
	return 0
}
