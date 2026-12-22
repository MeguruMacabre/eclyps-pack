package java

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func (i Info) MajorVersion() (int, error) {
	version := i.Version

	if strings.HasPrefix(version, "1.") {
		version = strings.TrimPrefix(version, "1.")
	}

	end := strings.IndexAny(version, ".-+_")

	if end != -1 {
		version = version[:end]
	}

	major, err := strconv.Atoi(version)
	if err != nil {
		return 0, fmt.Errorf("invalid java version: %w", err)
	}

	if major <= 0 {
		return 0, fmt.Errorf("invalid java major version: %d", major)
	}

	return major, nil
}

func (i Info) IsCompatible(requiredMajor int) (bool, error) {
	version, err := i.MajorVersion()
	if err != nil {
		return false, err
	}

	return version == requiredMajor, nil
}

func parseVersion(version string) ([]int, int, error) {
	base, buildText, hasBuild := strings.Cut(version, "+")

	var numbers []int

	for _, part := range strings.Split(base, ".") {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return nil, 0, fmt.Errorf("invalid java version: %s", version)
		}

		numbers = append(numbers, n)
	}

	var build int

	if hasBuild {
		buildText, _, _ = strings.Cut(buildText, "-")

		n, err := strconv.Atoi(buildText)
		if err != nil || n < 0 {
			return nil, 0, fmt.Errorf("invalid java build: %s", version)
		}

		build = n
	}

	return numbers, build, nil
}

func CompareVersions(a, b string) (int, error) {
	aNumbers, aBuild, err := parseVersion(a)
	if err != nil {
		return 0, err
	}

	bNumbers, bBuild, err := parseVersion(b)
	if err != nil {
		return 0, err
	}

	result := slices.Compare(aNumbers, bNumbers)

	if result != 0 {
		return result, nil
	}

	return cmp.Compare(aBuild, bBuild), nil
}
