package main

import (
	"fmt"
	"io"
	"strings"
)

func report(w io.Writer, prices pricing, rows []result, plannedCount int, b budget, stop error) error {
	type total struct {
		Audience, AudiencePass, Draft, DraftPass, First, Attempts, Unknown int
		Millis, Input, Output, Cost                                        int64
	}
	totals := map[model]*total{}
	var order []model
	var knownCost int64
	for _, r := range rows {
		if totals[r.model] == nil {
			totals[r.model] = new(total)
			order = append(order, r.model)
		}
		t := totals[r.model]
		if r.Outcome != "budget_stop" {
			if r.Operation == "audience" {
				t.Audience++
				if r.Pass {
					t.AudiencePass++
				}
			} else {
				t.Draft++
				if r.Pass {
					t.DraftPass++
				}
			}
		}
		if r.FirstPass {
			t.First++
		}
		for _, a := range r.Attempts {
			t.Attempts++
			t.Millis += a.Duration
			t.Input += a.Input
			t.Output += a.Output
			if a.UsageKnown {
				t.Cost += a.Cost
				knownCost += a.Cost
			} else {
				t.Unknown++
			}
		}
	}
	var s strings.Builder
	fmt.Fprintf(&s, "# Claude katalog eval’i\n\n%d / %d işlem kaydı. Fiyat: <%s> (%s).\n\nÖlçülen token maliyeti: **$%.6f**. Kullanımı bilinmeyen çağrılara ayrılan pay: **$%.6f**. Bütçe: **$%.6f**. Bunlar fatura tutarı değildir.\n\n", len(rows), plannedCount, prices.Source, prices.Accessed, usdValue(knownCost), usdValue(b.Used-knownCost), usdValue(b.Max))
	if stop != nil {
		fmt.Fprintf(&s, "Koşu tamamlanmadı: %s.\n\n", stop)
	}
	s.WriteString("| Model | Effort | Kitle | Taslak | İlk geçiş (toplam) | Çağrı | Kullanımı belirsiz | Girdi/çıktı token | Çağrı süresi (ms toplam) | Ölçülen USD |\n|---|---|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, m := range order {
		t := totals[m]
		fmt.Fprintf(&s, "| %s | %s | %d/%d | %d/%d | %d | %d | %d | %d/%d | %d | %.6f |\n", m.ID, m.Effort, t.AudiencePass, t.Audience, t.DraftPass, t.Draft, t.First, t.Attempts, t.Unknown, t.Input, t.Output, t.Millis, usdValue(t.Cost))
	}
	s.WriteString("\n## Vaka sonuçları\n\n| Model / effort | Vaka | İşlem | Sonuç | Geçti | İlk denemede geçti |\n|---|---|---|---|---|---|\n")
	for _, r := range rows {
		fmt.Fprintf(&s, "| %s / %s | %s | %s | %s | %t | %t |\n", r.model.ID, r.model.Effort, r.ID, r.Operation, r.Outcome, r.Pass, r.FirstPass)
	}
	s.WriteString("\nTek sentetik katalog koşusu; genel model kalitesi veya gerçek alıcı verisi hakkında güvence vermez.\n")
	_, err := io.WriteString(w, s.String())
	return err
}
