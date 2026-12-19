package internal

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

type mergeModelCase struct {
	seed  int64
	index int
	input []byte
}

var modelKeys = []string{"a", "b", "c", "x", "", "a.b", "日本語"}
var modelStrings = []string{"", "text", "日本語", "super-ish", "a\n\"b"}

func modelObject(r *rand.Rand, depth int) map[string]any {
	m := make(map[string]any)
	for _, i := range r.Perm(len(modelKeys))[:r.Intn(5)] {
		m[modelKeys[i]] = modelValue(r, depth)
	}
	return m
}

func modelValue(r *rand.Rand, depth int) any {
	kinds := 5
	if depth > 0 {
		kinds = 9
	}
	switch r.Intn(kinds) {
	case 0:
		return nil
	case 1:
		return r.Intn(2) == 0
	case 2:
		return r.Intn(21) - 10
	case 3:
		return float64(r.Intn(21)-10) / 2
	case 4:
		return modelStrings[r.Intn(len(modelStrings))]
	case 5, 6:
		return modelObject(r, depth-1)
	default:
		arr := make([]any, r.Intn(4))
		for i := range arr {
			arr[i] = modelValue(r, depth-1)
		}
		return arr
	}
}

// Tally the exercised semantic branches, including recursive collisions.
func modelCoverage(a, b map[string]any, cov map[string]int) {
	for k := range a {
		if _, ok := b[k]; !ok {
			cov["left-only"]++
		}
	}
	for k, bv := range b {
		av, exists := a[k]
		if !exists {
			cov["right-only"]++
			continue
		}
		ao, aObject := av.(map[string]any)
		bo, bObject := bv.(map[string]any)
		if aObject && bObject {
			cov["object-object"]++
			modelCoverage(ao, bo, cov)
		} else if _, array := bv.([]any); array {
			cov["array-replacement"]++
		} else {
			cov["non-array-override"]++
			if aObject != bObject {
				cov["object/nonobject-override"]++
			}
		}
	}
}

// The Go test invokes the actual Lean evaluator once with all the generated
// inputs, then compares each result to jq++'s real MergeObjects.
func TestMergeModelConformance(t *testing.T) {
	lean := os.Getenv("LEAN_BIN")
	if lean == "" {
		t.Skip("set LEAN_BIN to the Lean executable")
	}
	oracle, err := filepath.Abs("../formal/MergeOracle.lean")
	if err != nil {
		t.Fatal(err)
	}

	const n = 1000
	var cases []mergeModelCase
	var input bytes.Buffer
	for _, seed := range []int64{42, 20261220, 987654321} {
		r := rand.New(rand.NewSource(seed))
		for i := 0; i < n; i++ {
			pair := [2]map[string]any{modelObject(r, 4), modelObject(r, 4)}
			raw, err := json.Marshal(pair)
			if err != nil {
				t.Fatal(err)
			}
			cases = append(cases, mergeModelCase{seed, i, raw})
			input.Write(raw)
			input.WriteByte('\n')
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, lean, "-DwarningAsError=true", "--run", oracle)
	cmd.Stdin = &input
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("Lean oracle failed: %v\n%s\n%s", err, out, stderr.String())
	}

	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 4096), 4*1024*1024)
	cov := make(map[string]int)
	mismatches := 0
	smallestLen := int(^uint(0) >> 1)
	smallest := ""
	for _, c := range cases {
		if !sc.Scan() {
			t.Fatalf("missing oracle response at seed=%d case=%d", c.seed, c.index)
		}
		var want any
		if err := json.Unmarshal(sc.Bytes(), &want); err != nil {
			t.Fatalf("invalid oracle response %q: %v", sc.Text(), err)
		}

		var pair [2]map[string]any
		if err := json.Unmarshal(c.input, &pair); err != nil {
			t.Fatal(err)
		}
		modelCoverage(pair[0], pair[1], cov)
		got, err := MergeObjects(pair[0], pair[1], MergePolicyDefault)
		if err != nil {
			t.Fatalf("unexpected Go error at seed=%d case=%d: %v; input=%s", c.seed, c.index, err, c.input)
		}
		if !reflect.DeepEqual(want, got) {
			mismatches++
			if len(c.input) < smallestLen {
				smallestLen = len(c.input)
				wantJSON, _ := json.Marshal(want)
				gotJSON, _ := json.Marshal(got)
				smallest = fmt.Sprintf("seed=%d case=%d\ninput=%s\nLean=%s\nGo=%s",
					c.seed, c.index, c.input, wantJSON, gotJSON)
			}
		}
	}
	if sc.Scan() || sc.Err() != nil {
		t.Fatalf("extra or invalid oracle output: %q %v", sc.Text(), sc.Err())
	}
	var coverage []string
	for _, k := range []string{"left-only", "right-only", "object-object", "array-replacement", "non-array-override", "object/nonobject-override"} {
		coverage = append(coverage, fmt.Sprintf("%s=%d", k, cov[k]))
		if cov[k] == 0 {
			t.Fatalf("generator did not exercise %s", k)
		}
	}
	t.Logf("cases=%d matches=%d mismatches=%d", len(cases), len(cases)-mismatches, mismatches)
	t.Logf("coverage: %s", strings.Join(coverage, ", "))
	if mismatches != 0 {
		t.Fatalf("smallest generated counterexample (%d mismatches):\n%s", mismatches, smallest)
	}
}
