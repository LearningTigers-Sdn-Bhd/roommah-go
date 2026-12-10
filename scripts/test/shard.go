package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// packageCost is how many tests' time it takes to build one test package and its database.
const packageCost = 15

var testFunc = regexp.MustCompile(`(?m)^func (Test\w+)\(`)

// piece is a test package, or part of the tests of a big one.
type piece struct {
	pkg   string
	tests []string
	part  bool
}

func (p piece) cost() int { return packageCost + len(p.tests) }

// shard keeps one machine's share of the tests. Every machine works out the same
// split by itself, from the number of tests in each package.
func (p plan) shard(part string) (plan, error) {
	var index, total int
	if _, err := fmt.Sscanf(part, "%d/%d", &index, &total); err != nil || index < 1 || index > total {
		return p, fmt.Errorf("-shard is %q, want a part such as 1/8", part)
	}
	tests := map[string][]string{}
	for _, pkg := range p.packages {
		names, err := testNames(pkg)
		if err != nil {
			return p, err
		}
		tests[pkg] = names
	}
	p.title += " " + part
	var skip []string
	p.packages, skip = share(tests, total, index-1)
	if len(skip) > 0 {
		p.skip = "^(" + strings.Join(skip, "|") + ")$"
	}
	return p, nil
}

func testNames(pkg string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(pkg, "*_test.go"))
	if err != nil {
		return nil, err
	}
	var names []string
	for _, file := range files {
		src, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		for _, match := range testFunc.FindAllSubmatch(src, -1) {
			names = append(names, string(match[1]))
		}
	}
	slices.Sort(names)
	return names, nil
}

// share returns the packages of one machine, and the tests in them that other
// machines run.
func share(tests map[string][]string, machines, index int) (packages, skip []string) {
	var mine []string // Tests of split packages that run here.
	total := 0
	for _, names := range tests {
		total += piece{tests: names}.cost()
	}
	pieces := split(tests, total/machines+1)

	// Give the biggest piece left to the machine with the least to do.
	load := make([]int, machines)
	for _, p := range pieces {
		lightest := slices.Index(load, slices.Min(load))
		load[lightest] += p.cost()
		if lightest != index {
			continue
		}
		if !slices.Contains(packages, p.pkg) {
			packages = append(packages, p.pkg)
		}
		if p.part {
			mine = append(mine, p.tests...)
		}
	}
	slices.Sort(packages)

	for _, p := range pieces {
		if p.part && slices.Contains(packages, p.pkg) {
			for _, name := range p.tests {
				if !slices.Contains(mine, name) {
					skip = append(skip, name)
				}
			}
		}
	}
	slices.Sort(skip)
	return packages, skip
}

// split cuts packages bigger than most into parts, and sorts the pieces biggest first.
func split(tests map[string][]string, most int) []piece {
	var pieces []piece
	for pkg, names := range tests {
		whole := piece{pkg: pkg, tests: names}
		parts := min((whole.cost()+most-1)/most, max(len(names), 1))
		if parts == 1 {
			pieces = append(pieces, whole)
			continue
		}
		cut := make([]piece, parts)
		for i, name := range names {
			cut[i%parts].tests = append(cut[i%parts].tests, name)
		}
		for i := range cut {
			cut[i].pkg, cut[i].part = pkg, true
		}
		pieces = append(pieces, cut...)
	}
	slices.SortFunc(pieces, func(a, b piece) int {
		if a.cost() != b.cost() {
			return b.cost() - a.cost()
		}
		return strings.Compare(a.pkg+strings.Join(a.tests, ""), b.pkg+strings.Join(b.tests, ""))
	})
	return pieces
}
