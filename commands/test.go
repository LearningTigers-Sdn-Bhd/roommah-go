package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	laravel "go.laravel.com"
	"go.laravel.com/console"
)

// Test checks the code. The runner lives in scripts/test, so it stays out of the
// production binary.
type Test struct {
	run string
}

func (*Test) Name() string { return "test" }
func (*Test) Description() string {
	return "Run every test, or only what you changed with `test simple`"
}

func (t *Test) Flags(flags *flag.FlagSet) {
	flags.StringVar(&t.run, "run", "", "Run only tests whose name matches this `pattern`")
}

func (*Test) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "WHAT", Description: "`simple` for what you changed, `full` to add lint and build checks, or test domains such as ledger", Many: true},
	}
}

func (t *Test) Run(ctx context.Context, c *console.Console) error {
	dir, err := os.MkdirTemp("", "roommah-test")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	// `go run` would print "exit status 1" under the results of a failed run.
	runner := filepath.Join(dir, "runner.exe")
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", runner, "./scripts/test").CombinedOutput(); err != nil {
		return fmt.Errorf("build the test runner: %w\n%s", err, out)
	}

	// Not bound to ctx: Ctrl+C reaches the runner too, and it cleans up the screen.
	cmd := exec.Command(runner, append([]string{"-run", t.run}, c.Args...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err = cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return console.Exit(max(exit.ExitCode(), 1))
	}
	return err
}
