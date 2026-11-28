// run_eval menjalankan sampel di samples.jsonl ke API DrafDulu yang sedang jalan
// (POST /api/draft) dan menulis skor ke report.md. Cek bersifat deterministik:
// tidak ada LLM-judge, jadi skor bisa dibandingkan antar versi prompt.
//
//	cd backend && make run            # terminal 1
//	cd eval && go run run_eval.go     # terminal 2
//
// Catatan: rate limit API 30 req/jam/IP, jadi jaga jumlah sampel ≤ 30 per jam.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

type sample struct {
	ID         string            `json:"id"`
	Mode       string            `json:"mode"`
	Input      string            `json:"input"`
	Variant    string            `json:"variant,omitempty"`
	Profile    map[string]string `json:"profile,omitempty"`
	ClientTime string            `json:"client_time,omitempty"`
	Expect     struct {
		Tips     []string `json:"tips"`    // kode tip yang wajib muncul
		Include  []string `json:"include"` // wajib ada (case-insensitive)
		Exclude  []string `json:"exclude"` // tidak boleh ada (case-insensitive)
		MinWords int      `json:"min_words"`
		MaxWords int      `json:"max_words"`
	} `json:"expect"`
}

type apiResp struct {
	Draft string `json:"draft"`
	Tips  []struct {
		Code string `json:"code"`
	} `json:"tips"`
}

type result struct {
	s       sample
	draft   string
	latency time.Duration
	passed  int
	total   int
	fails   []string
}

var numRe = regexp.MustCompile(`\d+`)

func main() {
	api := flag.String("api", "http://localhost:8080", "origin API")
	in := flag.String("samples", "samples.jsonl", "file sampel")
	out := flag.String("out", "report.md", "file laporan")
	delay := flag.Duration("delay", 4*time.Second, "jeda antar request (kuota LLM free tier ~15 req/menit)")
	flag.Parse()

	samples, err := load(*in)
	if err != nil {
		fmt.Fprintln(os.Stderr, "eval:", err)
		os.Exit(1)
	}

	client := &http.Client{Timeout: 40 * time.Second}
	var results []result
	for i, s := range samples {
		if i > 0 {
			time.Sleep(*delay)
		}
		r := run(client, *api, s)
		fmt.Printf("%-14s %d/%d %v\n", s.ID, r.passed, r.total, r.fails)
		results = append(results, r)
	}

	if err := os.WriteFile(*out, []byte(report(results)), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "eval:", err)
		os.Exit(1)
	}
	fmt.Println("laporan ditulis ke", *out)
}

func load(path string) ([]sample, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []sample
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		var s sample
		if err := json.Unmarshal([]byte(line), &s); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, n, err)
		}
		out = append(out, s)
	}
	return out, sc.Err()
}

func run(c *http.Client, api string, s sample) result {
	r := result{s: s}
	check := func(name string, ok bool) {
		r.total++
		if ok {
			r.passed++
		} else {
			r.fails = append(r.fails, name)
		}
	}

	body, _ := json.Marshal(map[string]any{
		"mode": s.Mode, "input": s.Input, "variant": s.Variant,
		"profile": s.Profile, "client_time": s.ClientTime,
	})
	start := time.Now()
	res, err := c.Post(api+"/api/draft", "application/json", bytes.NewReader(body))
	r.latency = time.Since(start)
	if err != nil {
		check("request: "+err.Error(), false)
		return r
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	var got apiResp
	if res.StatusCode != http.StatusOK || json.Unmarshal(raw, &got) != nil || strings.TrimSpace(got.Draft) == "" {
		check(fmt.Sprintf("respons_valid (HTTP %d)", res.StatusCode), false)
		return r
	}
	r.draft = got.Draft
	check("respons_valid", true)

	lower := strings.ToLower(got.Draft)
	codes := make([]string, 0, len(got.Tips))
	for _, t := range got.Tips {
		codes = append(codes, t.Code)
	}
	for _, want := range s.Expect.Tips {
		check("tip "+want, slices.Contains(codes, want))
	}
	for _, w := range s.Expect.Include {
		check("ada "+w, strings.Contains(lower, strings.ToLower(w)))
	}
	for _, w := range s.Expect.Exclude {
		check("tanpa "+w, !strings.Contains(lower, strings.ToLower(w)))
	}
	words := len(strings.Fields(got.Draft))
	if s.Expect.MinWords > 0 {
		check(fmt.Sprintf("kata ≥ %d (dapat %d)", s.Expect.MinWords, words), words >= s.Expect.MinWords)
	}
	if s.Expect.MaxWords > 0 {
		check(fmt.Sprintf("kata ≤ %d (dapat %d)", s.Expect.MaxWords, words), words <= s.Expect.MaxWords)
	}
	check("tidak_mengarang_angka "+strings.Join(inventedNumbers(s, got.Draft), ","), len(inventedNumbers(s, got.Draft)) == 0)
	return r
}

// inventedNumbers mengembalikan angka di draf yang tidak berasal dari input/profil.
// ponytail: heuristik — "00" diizinkan untuk format jam (10 → 10.00).
func inventedNumbers(s sample, draft string) []string {
	known := map[string]bool{"00": true}
	src := s.Input
	for _, v := range s.Profile {
		src += " " + v
	}
	for _, n := range numRe.FindAllString(src, -1) {
		known[n] = true
	}
	var bad []string
	for _, n := range numRe.FindAllString(draft, -1) {
		if !known[n] && !slices.Contains(bad, n) {
			bad = append(bad, n)
		}
	}
	return bad
}

func report(rs []result) string {
	var b strings.Builder
	var passed, total int
	byMode := map[string][2]int{}
	var lat []time.Duration
	for _, r := range rs {
		passed += r.passed
		total += r.total
		m := byMode[r.s.Mode]
		byMode[r.s.Mode] = [2]int{m[0] + r.passed, m[1] + r.total}
		if r.draft != "" {
			lat = append(lat, r.latency)
		}
	}
	slices.Sort(lat)

	fmt.Fprintf(&b, "# Laporan Eval DrafDulu\n\n_Dibuat %s · %d sampel · `eval/run_eval.go`_\n\n", time.Now().Format("2006-01-02 15:04"), len(rs))
	fmt.Fprintf(&b, "**Skor total: %s** (%d/%d cek)", pct(passed, total), passed, total)
	if len(lat) > 0 {
		fmt.Fprintf(&b, " · latensi p50 %s (target M3 ≤ 5 dtk)", lat[len(lat)/2].Round(10*time.Millisecond))
	}
	b.WriteString("\n\n## Per mode\n\n| Mode | Skor | Cek |\n|---|---|---|\n")
	modes := make([]string, 0, len(byMode))
	for m := range byMode {
		modes = append(modes, m)
	}
	sort.Strings(modes)
	for _, m := range modes {
		v := byMode[m]
		fmt.Fprintf(&b, "| %s | %s | %d/%d |\n", m, pct(v[0], v[1]), v[0], v[1])
	}
	b.WriteString("\n## Per sampel\n\n| ID | Mode | Variant | Skor | Latensi | Gagal |\n|---|---|---|---|---|---|\n")
	for _, r := range rs {
		v := r.s.Variant
		if v == "" {
			v = "default"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %d/%d | %s | %s |\n", r.s.ID, r.s.Mode, v, r.passed, r.total,
			r.latency.Round(10*time.Millisecond), strings.Join(r.fails, "; "))
	}
	b.WriteString("\n## Draf yang gagal cek\n\n")
	for _, r := range rs {
		if len(r.fails) == 0 || r.draft == "" {
			continue
		}
		fmt.Fprintf(&b, "**%s** — input: `%s`\n\n```\n%s\n```\n\n", r.s.ID, r.s.Input, r.draft)
	}
	return b.String()
}

func pct(a, b int) string {
	if b == 0 {
		return "-"
	}
	return fmt.Sprintf("%.1f%%", float64(a)*100/float64(b))
}
