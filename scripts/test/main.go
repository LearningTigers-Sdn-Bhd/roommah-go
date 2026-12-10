// Command test runs the project's tests. Start it with
// `laravel test`, or with `go run ./scripts/test` when the app does not compile.
//
//	laravel test                        every test
//	laravel test simple                 only the tests your changes need
//	laravel test full                   every check, then every test
//	laravel test ledger --run TestFolio one domain, or one test
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path"
	"slices"
	"strings"

	"go.laravel.com/console"

	"app/scripts/heavylock"
)

func main() {
	pattern := flag.String("run", "", "run only tests whose name matches")
	part := flag.String("shard", "", "run one part of the tests, such as 1/8, to share them between machines")
	flag.Parse()

	work, err := choose(flag.Args(), *pattern)
	if err == nil && *part != "" {
		work, err = work.shard(*part)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if len(work.steps) == 0 && len(work.packages) == 0 {
		fmt.Println("\n  " + amber("( -_-)zzZ") + "  Nothing changed that needs testing. The night manager goes back to sleep.")
		fmt.Println("             " + dim("Run every test with: laravel test") + "\n")
		return
	}
	heavylock.Wait()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(stay(ctx, work))
}

// stay runs the work, and offers another go when something fails on a terminal.
func stay(ctx context.Context, work plan) int {
	for {
		result := newRun(work)
		result.start(ctx)
		if ctx.Err() != nil {
			fmt.Println("\n  " + amber("( o_o)/") + "  Early check-out. Nothing else will run.")
			return 130
		}
		result.printCard()
		if !result.failed() {
			return 0
		}
		again := false
		for interactive() && !again {
			choice, err := console.New(os.Stdin, os.Stdout, os.Stderr).Select(ctx, "What next?", []console.Item[string]{
				{Value: "again", Label: "Knock again", Hint: "Rerun what failed"},
				{Value: "output", Label: "Read the guest book", Hint: "Show the full output"},
				{Value: "leave", Label: "Check out", Hint: "Stop here"},
			})
			if err != nil || choice == "leave" {
				return 1
			}
			if choice == "output" {
				result.printFullOutput()
			}
			again = choice == "again"
		}
		if !again {
			return 1
		}
		work = result.retry()
	}
}

// plan is what to run: the steps in order, then the test packages.
type plan struct {
	title    string
	steps    []*step
	packages []string
	total    int // Test packages in the project.
	pattern  string
	skip     string // Tests that another machine runs.
}

func choose(args []string, pattern string) (plan, error) {
	all := testPackages(".")
	work := plan{total: len(all), pattern: pattern}
	if slices.Contains(args, "full") {
		work.title, work.packages, work.steps = "the full hotel", all, fullSteps()
		return work, nil
	}
	switch {
	case slices.Contains(args, "simple"):
		changed, err := changedFiles()
		if err != nil {
			return work, fmt.Errorf("list changed files: %w", err)
		}
		work.title, work.packages = "only what you changed", affected(".", changed, all)
	case len(args) > 0:
		work.title = "by request"
		work.packages = slices.DeleteFunc(slices.Clone(all), func(pkg string) bool { return !wanted(pkg, args) })
		if len(work.packages) == 0 {
			return work, fmt.Errorf("no tests match %s. Domains: %s", strings.Join(args, " "), roomNames(all))
		}
	default:
		work.title, work.packages = "every room", all
	}
	if len(work.packages) > 0 {
		work.steps = assetSteps()
	}
	return work, nil
}

func wanted(pkg string, args []string) bool {
	return slices.ContainsFunc(args, func(arg string) bool {
		arg = strings.TrimSuffix(path.Clean(strings.ReplaceAll(arg, `\`, "/")), "/...")
		return pkg == arg || path.Base(pkg) == arg || strings.HasPrefix(pkg, arg+"/")
	})
}

func roomNames(packages []string) string {
	names := make([]string, len(packages))
	for i, pkg := range packages {
		names[i] = path.Base(pkg)
	}
	return strings.Join(names, ", ")
}
