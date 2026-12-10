package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestSharesRunEveryTestOnce(t *testing.T) {
	tests := map[string][]string{}
	for pkg, count := range map[string]int{"ledger": 200, "booking": 60, "owners": 20, "pages": 3, "empty": 0} {
		tests[pkg] = nil
		for i := range count {
			tests[pkg] = append(tests[pkg], fmt.Sprintf("Test%s%d", pkg, i))
		}
	}

	for _, machines := range []int{1, 3, 8, 12} {
		ran := map[string]int{}
		for index := range machines {
			packages, skip := share(tests, machines, index)
			for _, pkg := range packages {
				ran[pkg]++
				for _, name := range tests[pkg] {
					if !slices.Contains(skip, name) {
						ran[name]++
					}
				}
			}
		}
		for pkg, names := range tests {
			if ran[pkg] == 0 {
				t.Errorf("%d machines: nobody runs %s", machines, pkg)
			}
			for _, name := range names {
				if ran[name] != 1 {
					t.Errorf("%d machines: %s runs %d times, want once", machines, name, ran[name])
				}
			}
		}
	}
}
