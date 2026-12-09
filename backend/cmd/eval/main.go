package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"smart-campaign-composer/backend/internal/audience"
)

const defaultModels = "claude-haiku-5-5:low,claude-haiku-5-5:medium,claude-sonnet-5-5:low"
const defaultProvider = "https://api.anthropic.com/"

var safeLabel = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

type pricing struct {
	Source   string           `json:"source"`
	Accessed string           `json:"accessed"`
	Models   map[string]price `json:"models"`
}
type planned struct {
	Model     model
	Case      fixture
	Operation string
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Stdout, os.Getenv, defaultProvider, "/results"); err != nil {
		fmt.Fprintln(os.Stderr, "Eval:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, out io.Writer, env func(string) string, base, dir string) error {
	var prices pricing
	if err := readJSON("cmd/eval/testdata/prices.json", &prices); err != nil {
		return err
	}
	var fixtures []fixture
	seen := map[string]bool{}
	for _, path := range []string{"internal/audience/testdata/briefs.json", "cmd/eval/testdata/briefs.json"} {
		var rows []fixture
		if err := readJSON(path, &rows); err != nil {
			return err
		}
		for _, f := range rows {
			if !safeLabel.MatchString(f.ID) || seen[f.ID] || strings.TrimSpace(f.Brief) == "" || len(f.Brief) > 4000 {
				return errors.New("invalid eval fixture")
			}
			seen[f.ID] = true
			switch f.Outcome {
			case "accepted":
				if _, err := audience.ParseSegment(f.Segment); err != nil {
					return fmt.Errorf("invalid expected rule for %s", f.ID)
				}
			case "clarify":
				if len(f.Segment) != 0 {
					return fmt.Errorf("unexpected rule for %s", f.ID)
				}
			default:
				return fmt.Errorf("unknown expected outcome for %s", f.ID)
			}
			fixtures = append(fixtures, f)
		}
	}
	models := env("EVAL_MODELS")
	if models == "" {
		models = defaultModels
	}
	var plan []planned
	seen = map[string]bool{}
	var estimate int64
	for _, entry := range strings.Split(models, ",") {
		id, effort, ok := strings.Cut(strings.TrimSpace(entry), ":")
		p, priced := prices.Models[id]
		if !ok || !priced || seen[id+":"+effort] || (effort != "low" && effort != "medium" && effort != "high") {
			return errors.New("EVAL_MODELS requires unique priced model:effort pairs")
		}
		seen[id+":"+effort] = true
		m := model{id, effort}
		start := len(plan)
		for _, f := range fixtures {
			plan = append(plan, planned{m, f, "audience"})
			if f.Outcome == "accepted" {
				plan = append(plan, planned{m, f, "draft"})
			}
		}
		estimate += int64(len(plan)-start) * p.cost(1024, 512)
	}
	amount := env("EVAL_MAX_USD")
	if amount == "" {
		amount = "1"
	}
	usd, err := strconv.ParseFloat(amount, 64)
	if err != nil || !(usd >= 0.000001 && usd <= 1000) {
		return errors.New("invalid EVAL_MAX_USD (expected 0.000001 to 1000)")
	}
	b := budget{Max: int64(math.Floor(usd * 1_000_000))}
	label := env("EVAL_LABEL")
	if label == "" {
		label = "catalog"
	}
	if !safeLabel.MatchString(label) {
		return errors.New("invalid EVAL_LABEL")
	}
	fmt.Fprintf(out, "Eval: %s\n%d sentetik brief, %d işlem, en çok %d üretim çağrısı.\nTahmin: $%.6f (işlem başına tek çağrı, 1.024 girdi / 512 çıktı token varsayımı). Bütçe: $%.6f.\nFiyat: %s (erişim %s).\n", models, len(fixtures), len(plan), 3*len(plan), usdValue(estimate), usdValue(b.Max), prices.Source, prices.Accessed)
	if env("YES") != "1" {
		fmt.Fprintln(out, "Kuru plan: API çağrısı yapılmadı.")
		return nil
	}
	key := env("ANTHROPIC_API_KEY")
	if key == "" {
		return errors.New("ANTHROPIC_API_KEY is required for a live eval")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	stem := filepath.Join(dir, time.Now().UTC().Format("2006-01-02")+"-"+label)
	data, err := os.OpenFile(stem+".jsonl", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	defer data.Close()
	md, err := os.OpenFile(stem+".md", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	defer md.Close()
	enc := json.NewEncoder(data)
	var rows []result
	var stop error
	for _, item := range plan {
		if ctx.Err() != nil {
			stop = ctx.Err()
			break
		}
		r, err := evaluate(ctx, base, key, item.Model, prices.Models[item.Model.ID], &b, item.Case, item.Operation)
		if writeErr := enc.Encode(r); writeErr != nil {
			return writeErr
		}
		rows = append(rows, r)
		if err != nil {
			stop = err
			break
		}
	}
	if err := report(md, prices, rows, len(plan), b, stop); err != nil {
		return err
	}
	if err := data.Close(); err != nil {
		return err
	}
	if err := md.Close(); err != nil {
		return err
	}
	fmt.Fprintf(out, "Sonuç: %s.{md,jsonl}\n", stem)
	return stop
}

func readJSON(path string, target any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}
func usdValue(micros int64) float64 { return float64(micros) / 1_000_000 }
