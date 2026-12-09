package commands

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/actions/aiassistant"
	"app/actions/guestapp"
	"app/models"
	"app/services"
)

type AIEval struct {
	property string
	match    string
	repeat   int
}

func (*AIEval) Name() string { return "ai:eval" }
func (*AIEval) Description() string {
	return "Evaluate assistant replies against a local test property using the eval key"
}

func (e *AIEval) Flags(flags *flag.FlagSet) {
	flags.StringVar(&e.property, "property", "", "Local test property's code")
	flags.StringVar(&e.match, "case", "", "Case name to run")
	flags.IntVar(&e.repeat, "repeat", 1, "Runs per case (1–3)")
}

func (e *AIEval) Run(ctx context.Context, c *console.Console) error {
	app := config.From(ctx).App
	if app.Env != config.Local && app.Env != config.Testing {
		return errors.New("run ai:eval against a local test property")
	}
	svc := services.From(ctx)
	if svc.OpenAIEvalKey == "" {
		c.Line("AI eval skipped. Set AI_EVAL_OPENAI_KEY to run these cases.")
		return nil
	}
	if e.property == "" || e.repeat < 1 || e.repeat > 3 {
		return errors.New("set --property to a test property code and --repeat to 1, 2 or 3")
	}
	prop, err := model.Query[models.Property]().WhereEq("code", strings.ToUpper(e.property)).First(ctx)
	if err != nil {
		return fmt.Errorf("load eval property: %w", err)
	}
	setting, err := model.Query[models.PropertySetting]().WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		return fmt.Errorf("load eval settings: %w", err)
	}
	guide, err := guestapp.BuildConciergeGuide(ctx, &prop)
	if err != nil {
		return err
	}
	local, err := time.LoadLocation(guide.TimeZone)
	if err != nil {
		return err
	}
	return e.runCases(ctx, c, svc, &prop, &setting, aiassistant.EvalCases(date.Now(ctx).In(local)))
}

func (e *AIEval) runCases(ctx context.Context, c *console.Console, svc *services.Services, prop *models.Property,
	setting *models.PropertySetting, cases []aiassistant.EvalCase) error {
	count, failures := 0, 0
	for _, test := range cases {
		if e.match != "" && test.Name != e.match {
			continue
		}
		count++
		for run := range e.repeat {
			results, err := aiassistant.RunEvalCase(ctx, svc.OpenAI, svc.OpenAIEvalKey, prop, setting, test)
			if err != nil {
				return fmt.Errorf("eval %s: %w", test.Name, err)
			}
			report, err := json.Marshal(results)
			if err != nil {
				return err
			}
			c.Linef("%s run %d %s", test.Name, run+1, report)
			for _, result := range results {
				failures += len(result.Problems)
			}
		}
	}
	if count == 0 {
		return fmt.Errorf("no eval case named %q", e.match)
	}
	if failures != 0 {
		return fmt.Errorf("%d checks failed in %d eval cases", failures, count)
	}
	return nil
}
