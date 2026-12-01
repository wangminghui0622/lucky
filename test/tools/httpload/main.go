package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type buyReq struct {
	PoolID        int64  `json:"poolId"`
	Count         int32  `json:"count"`
	PaymentMethod string `json:"paymentMethod"`
}

type buyResp struct {
	RequestID string `json:"requestId"`
	Status    string `json:"status"`
	Error     string `json:"error"`
}

type sample struct {
	code   int
	status string
	err    string
	dur    time.Duration
}

func main() {
	base := flag.String("base", "http://127.0.0.1:9310", "gateway base url")
	token := flag.String("token", "", "jwt token")
	tokenFile := flag.String("token-file", "", "file containing jwt token")
	poolID := flag.Int64("pool", 1000001, "pool id")
	count := flag.Int("count", 1, "tickets per request")
	total := flag.Int("total", 1000, "total requests")
	concurrency := flag.Int("concurrency", 100, "concurrent workers")
	prefix := flag.String("prefix", "load", "request id prefix")
	var tokens []string
	flag.Parse()

	if *token == "" && *tokenFile != "" {
		b, err := os.ReadFile(*tokenFile)
		if err != nil {
			fatal(err)
		}
		tokens = parseTokens(string(b))
		if len(tokens) == 0 {
			fatal(fmt.Errorf("token file is empty"))
		}
		*token = tokens[0]
	}
	if *token == "" {
		fatal(fmt.Errorf("token required"))
	}
	if len(tokens) == 0 {
		tokens = []string{*token}
	}
	if *total <= 0 || *concurrency <= 0 || *concurrency > *total {
		fatal(fmt.Errorf("invalid total/concurrency"))
	}

	client := &http.Client{Timeout: 60 * time.Second}
	var next int64
	results := make([]sample, *total)
	start := time.Now()
	var wg sync.WaitGroup
	for w := 0; w < *concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				i := int(atomic.AddInt64(&next, 1)) - 1
				if i >= *total {
					return
				}
				results[i] = doBuy(client, *base, tokens[i%len(tokens)], *prefix, *poolID, int32(*count), i)
			}
		}()
	}
	wg.Wait()
	elapsed := time.Since(start)

	summary := map[string]int{}
	codes := map[int]int{}
	var durs []time.Duration
	var failures []sample
	for _, r := range results {
		if r.status == "" {
			summary["unknown"]++
		} else {
			summary[r.status]++
		}
		codes[r.code]++
		durs = append(durs, r.dur)
		if r.code != http.StatusOK || r.err != "" {
			if len(failures) < 5 {
				failures = append(failures, r)
			}
		}
	}
	sort.Slice(durs, func(i, j int) bool { return durs[i] < durs[j] })
	p := func(q float64) time.Duration {
		if len(durs) == 0 {
			return 0
		}
		idx := int(float64(len(durs)-1) * q)
		return durs[idx]
	}
	out := map[string]any{
		"total":       *total,
		"concurrency": *concurrency,
		"elapsed_ms":  elapsed.Milliseconds(),
		"rps":         float64(*total) / elapsed.Seconds(),
		"status":      summary,
		"http_codes":  codes,
		"p50_ms":      p(0.50).Milliseconds(),
		"p95_ms":      p(0.95).Milliseconds(),
		"p99_ms":      p(0.99).Milliseconds(),
		"max_ms":      durs[len(durs)-1].Milliseconds(),
		"failures":    failures,
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	fmt.Println(string(b))
}

func doBuy(client *http.Client, base, token, prefix string, poolID int64, count int32, i int) sample {
	body, _ := json.Marshal(buyReq{PoolID: poolID, Count: count, PaymentMethod: "WALLET"})
	req, err := http.NewRequest(http.MethodPost, base+"/gacha/api/v1/buy", bytes.NewReader(body))
	if err != nil {
		return sample{err: err.Error()}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Idempotency-Key", fmt.Sprintf("%s-%d", prefix, i))
	begin := time.Now()
	resp, err := client.Do(req)
	dur := time.Since(begin)
	if err != nil {
		return sample{err: err.Error(), dur: dur}
	}
	defer resp.Body.Close()
	var r buyResp
	_ = json.NewDecoder(resp.Body).Decode(&r)
	return sample{code: resp.StatusCode, status: r.Status, err: r.Error, dur: dur}
}

func parseTokens(raw string) []string {
	var out []string
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
