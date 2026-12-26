"""Run the baseline and three mutants in a temporary copy, leaving checkout unchanged."""
import os
import pathlib
import shutil
import subprocess
import tempfile

root = pathlib.Path(__file__).resolve().parent.parent
if not (root / "go.mod").exists():
    raise SystemExit("Run this script from a jqplusplus checkout.")
lean = os.environ.get("LEAN_BIN")
if not lean:
    raise SystemExit("Set LEAN_BIN to the path of the Lean 4.19.0 executable.")
lean = shutil.which(lean) or str(pathlib.Path(lean).resolve())
go = os.environ.get("GO_BIN", "go")
go = shutil.which(go) or str(pathlib.Path(go).resolve())
env = dict(os.environ, LEAN_BIN=lean)
cmd = [go, "test", "./internal", "-run", "^TestMergeModelConformance(Exhaustive)?$", "-count=1", "-v"]

mutants = [
    ("left-wins",
     "\t\tresult[k] = v\n\t}\n\treturn result, nil",
     "\t\tif _, exists := result[k]; !exists {\n\t\t\tresult[k] = v\n\t\t}\n\t}\n\treturn result, nil"),
    ("shallow-merge",
     "if av, ok := result[k].(map[string]interface{}); ok {",
     "if av, ok := result[k].(map[string]interface{}); false && ok {"),
    ("keep-inherited-array", "result[k] = composed",
     "if present { result[k] = inherited } else { result[k] = composed }"),
]

with tempfile.TemporaryDirectory(prefix="jqpp-mutation-") as d:
    repo = pathlib.Path(d) / "repo"
    shutil.copytree(root, repo, ignore=shutil.ignore_patterns(".git", ".codex", "__pycache__"))
    p = repo / "internal/json.go"
    original = p.read_text()
    start = original.index("func mergeObjectsAt(")
    end = original.index("// composeArrayAt", start)
    body = original[start:end]

    def run(name, expect_failure=False):
        print("\n=== " + name + " ===", flush=True)
        r = subprocess.run(cmd, cwd=repo, env=env, stdout=subprocess.PIPE,
                           stderr=subprocess.STDOUT, text=True)
        print(r.stdout, flush=True)
        if expect_failure:
            # Both the random and the exhaustive test must catch the mutant.
            if r.returncode == 0 or r.stdout.count("smallest generated counterexample") != 2:
                raise RuntimeError("Expected semantic mismatch, not a build failure.")
        elif (r.returncode != 0 or "matches=3000 mismatches=0" not in r.stdout
              or "matches=160000 mismatches=0" not in r.stdout):
            raise RuntimeError("Baseline did not pass.")

    run("baseline")
    for name, old, new in mutants:
        if body.count(old) != 1:
            raise RuntimeError("Patch no longer uniquely matches the original: " + name)
        p.write_text(original[:start] + body.replace(old, new) + original[end:])
        run(name, expect_failure=True)
    p.write_text(original)
    run("restored")
print("All three mutants detected; original checkout was never modified.")
