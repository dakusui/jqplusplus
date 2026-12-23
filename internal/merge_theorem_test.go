package internal

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// This vocabulary interprets theorem expressions, not individual laws.
// The theorem names, parameters, premises and conclusions come from Lean.
type theoremExpr struct {
	Op   string        `json:"op"`
	Name string        `json:"name"`
	Args []theoremExpr `json:"args"`
}

type theoremParameter struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type mergeTheorem struct {
	Theorem    string             `json:"theorem"`
	Parameters []theoremParameter `json:"parameters"`
	Premises   []theoremExpr      `json:"premises"`
	Conclusion theoremExpr        `json:"conclusion"`
}

func exportMergeTheorems(t *testing.T, lean string) []mergeTheorem {
	t.Helper()
	formal, err := filepath.Abs("../formal")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	run := func(args ...string) []byte {
		t.Helper()
		cmd := exec.CommandContext(ctx, lean, append([]string{"-DwarningAsError=true"}, args...)...)
		cmd.Dir = formal
		cmd.Env = append(os.Environ(), "LEAN_PATH="+dir)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("Lean %v: %v\n%s", args, err, out)
		}
		return out
	}
	for _, module := range []string{"MergeOracle", "MergeProofSupport", "MergeProofs"} {
		run("-o", filepath.Join(dir, module+".olean"), module+".lean")
	}
	raw := run("ExportMergeProperties.lean")
	var properties []mergeTheorem
	if err := json.Unmarshal(raw, &properties); err != nil || len(properties) == 0 {
		t.Fatalf("invalid or empty theorem export: %v\n%s", err, raw)
	}
	return properties
}

// Round-trip through JSON so Go and Lean compare the same abstract data model
// (not Go's concrete int/float types or map identities).
func propertyJSON(value any) (any, error) {
	b, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var result any
	err = json.Unmarshal(b, &result)
	return result, err
}

type theoremEvaluator struct {
	vars   map[string]any
	merges int
}

func (e *theoremEvaluator) eval(x theoremExpr) (any, error) {
	arity := map[string]int{
		"var": 0, "emptyFields": 0, "object": 1, "wellFormed": 1,
		"merge": 2, "semanticEquality": 2,
	}
	n, ok := arity[x.Op]
	if !ok || len(x.Args) != n {
		return nil, fmt.Errorf("unsupported expression or arity: %s/%d", x.Op, len(x.Args))
	}
	args := make([]any, n)
	for i, arg := range x.Args {
		var err error
		args[i], err = e.eval(arg)
		if err != nil {
			return nil, err
		}
	}
	switch x.Op {
	case "var":
		v, ok := e.vars[x.Name]
		if !ok {
			return nil, fmt.Errorf("unknown data parameter %q", x.Name)
		}
		return v, nil
	case "emptyFields":
		return map[string]any{}, nil
	case "object":
		v, ok := args[0].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("object constructor expects fields")
		}
		return v, nil
	case "wellFormed":
		// Go values in this test are normalized finite JSON values. Object
		// maps have unique keys and no exposed tree ordering to validate.
		_, err := propertyJSON(args[0])
		return err == nil, nil
	case "semanticEquality":
		return reflect.DeepEqual(args[0], args[1]), nil
	case "merge":
		// Clone inputs so a destructive Go implementation cannot alter the
		// environment against which the conclusion is evaluated.
		left, err := propertyJSON(args[0])
		if err != nil {
			return nil, err
		}
		right, err := propertyJSON(args[1])
		if err != nil {
			return nil, err
		}
		a, aok := left.(map[string]any)
		b, bok := right.(map[string]any)
		if !aok || !bok {
			return nil, fmt.Errorf("Go MergeObjects requires object roots")
		}
		e.merges++
		v, err := MergeObjects(a, b, MergePolicyDefault)
		if err != nil {
			return nil, err
		}
		return propertyJSON(v)
	}
	return nil, fmt.Errorf("unsupported expression %q", x.Op)
}

func (e *theoremEvaluator) predicate(p theoremExpr) (bool, error) {
	v, err := e.eval(p)
	if err != nil {
		return false, err
	}
	b, ok := v.(bool)
	if !ok {
		return false, fmt.Errorf("expected a predicate, got %T", v)
	}
	return b, nil
}

// Validate the entire exported expression before testing, even if premises
// would make some branches vacuous.
func validateTheoremExpr(x theoremExpr, names map[string]bool, predicate bool) error {
	if predicate {
		switch x.Op {
		case "semanticEquality":
			if len(x.Args) != 2 {
				return fmt.Errorf("invalid equality")
			}
		case "wellFormed":
			if len(x.Args) != 1 {
				return fmt.Errorf("invalid wellFormed")
			}
		default:
			return fmt.Errorf("unsupported predicate %q", x.Op)
		}
	} else {
		switch x.Op {
		case "var":
			if len(x.Args) != 0 || !names[x.Name] {
				return fmt.Errorf("invalid variable %q", x.Name)
			}
		case "emptyFields":
			if len(x.Args) != 0 {
				return fmt.Errorf("invalid emptyFields")
			}
		case "object":
			if len(x.Args) != 1 {
				return fmt.Errorf("invalid object")
			}
		case "merge":
			if len(x.Args) != 2 {
				return fmt.Errorf("invalid merge")
			}
		default:
			return fmt.Errorf("unsupported term %q", x.Op)
		}
	}
	for _, arg := range x.Args {
		if err := validateTheoremExpr(arg, names, false); err != nil {
			return err
		}
	}
	return nil
}

func TestMergeTheoremProperties(t *testing.T) {
	lean := os.Getenv("LEAN_BIN")
	if lean == "" {
		t.Skip("set LEAN_BIN to the Lean executable")
	}
	properties := exportMergeTheorems(t, lean)
	seen := make(map[string]bool)
	for _, property := range properties {
		if property.Theorem == "" || seen[property.Theorem] {
			t.Fatalf("missing or duplicate theorem name: %q", property.Theorem)
		}
		seen[property.Theorem] = true
		t.Run(property.Theorem, func(t *testing.T) {
			names := make(map[string]bool)
			for _, p := range property.Parameters {
				if p.Name == "" || names[p.Name] || (p.Type != "Json" && p.Type != "Fields") {
					t.Fatalf("unsupported or duplicate data parameter: %+v", p)
				}
				names[p.Name] = true
			}
			if len(names) == 0 {
				t.Fatal("no data parameters")
			}
			for _, premise := range property.Premises {
				if err := validateTheoremExpr(premise, names, true); err != nil {
					t.Fatal(err)
				}
			}
			if err := validateTheoremExpr(property.Conclusion, names, true); err != nil {
				t.Fatal(err)
			}
			checked, skipped := 0, 0
			for _, seed := range []int64{42, 20261220, 987654321} {
				r := rand.New(rand.NewSource(seed))
				for i := 0; i < 1000; i++ {
					shared, err := propertyJSON(modelObject(r, 4))
					if err != nil {
						t.Fatal(err)
					}
					// Generic correlated and independent assignments, not
					// theorem-specific generators. Equality premises need
					// correlated inputs to avoid mostly vacuous trials.
					modes := 1
					if len(property.Parameters) > 1 {
						modes = 2
					}
					for mode := 0; mode < modes; mode++ {
						vars := make(map[string]any)
						for _, p := range property.Parameters {
							v := shared
							if mode == 1 {
								v, err = propertyJSON(modelObject(r, 4))
								if err != nil {
									t.Fatal(err)
								}
							}
							vars[p.Name] = v
						}
						e := &theoremEvaluator{vars: vars}
						applicable := true
						for _, premise := range property.Premises {
							ok, err := e.predicate(premise)
							if err != nil {
								t.Fatal(err)
							}
							if !ok {
								applicable = false
								break
							}
						}
						if !applicable {
							skipped++
							continue
						}
						before := e.merges
						ok, err := e.predicate(property.Conclusion)
						if e.merges == before || err != nil || !ok {
							raw, _ := json.Marshal(vars)
							t.Fatalf("seed=%d case=%d mode=%d inputs=%s merge calls=%d result=%t error=%v",
								seed, i, mode, raw, e.merges-before, ok, err)
						}
						checked++
					}
				}
			}
			if checked < 3000 {
				t.Fatalf("insufficient non-vacuous trials: %d", checked)
			}
			t.Logf("theorem=%s checked=%d skipped_premise=%d", property.Theorem, checked, skipped)
		})
	}
}
