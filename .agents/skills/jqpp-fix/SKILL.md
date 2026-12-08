---
name: jqpp-fix
description: Make a small jq++ fix or refactoring that changes no specified behaviour, as one pull request against main with a regression test, and converge its reviews with jqpp-converge. Use for bug fixes that restore documented behaviour, refactorings, and other small changes, or when the user says "jqpp fix".
metadata:
  author: jqplusplus
  version: "1.0"
---

One pull request against `main`, outside any stack.
`tools/etc/docs/development/workflow.adoc` is the authority.

## Steps

1. **Precheck.** Run `tools/bin/precheck`. If it fails, show its output and stop.

2. **Is this really not a change?** If the work changes the observable behaviour of JSON++ or of the commands, beyond restoring what the documentation and `openspec/specs/` already say, it needs a change: suggest `/jqpp-propose` and stop.

3. **Branch from the current `main`.** The working tree must be clean. `git fetch origin`, then create `<type>/<slug>-<issue>` from `origin/main`, for example `fix/yq-underscore-67`; leave out `-<issue>` when there is none. `<type>` is `fix`, `refactor`, `docs`, `test`, `ci`, or `chore`.

4. **Make the fix.** For a bug, first add a regression test that fails without the fix: an autotest case under `tools/etc/autotest/` for observable behaviour, or a Go unit test. A refactoring relies on the existing tests.

5. **Verify.** `make test`, `make build`, and `tools/bin/autotest` must pass.

6. **Open the pull request.** Commit, push, and `gh pr create --base main`. Reference the issue with "Fixes #N" when there is one, and say how the regression test covers it.

7. **Converge.** Run the `jqpp-converge` skill on the pull request: it waits for CI, requests an AI review, and fixes or answers every review comment.

8. **Stop.** Report the pull request URL, whether it converged, and the threads started by people that are still unresolved. Do not merge it: it is merged only once it is converged and every thread that a person started is resolved.
