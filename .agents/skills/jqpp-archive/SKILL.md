---
name: jqpp-archive
description: Archive a finished jq++ change - merge its OpenSpec delta into openspec/specs/ in a draft pull request at the top of its stack, then mark the stack ready once CI passes. Use when every phase of a change is done, or the user says "jqpp archive".
metadata:
  author: jqplusplus
  version: "1.0"
---

Archive a change: the archive pull request goes on top of the stack, as a draft.
It changes the recorded truth, so it is reviewed on its own; `/jqpp-land` merges the stack afterwards.
`tools/etc/docs/development/workflow.adoc` is the authority.

## Steps

1. **Precheck.** Run `tools/bin/precheck`. If it fails, show its output and stop.

2. **Check that the change is finished.** The stack's branches are `change/<change-id>/...`; run `gh stack sync`.
   - The plan pull request carries `plan-approved`.
   - Every box in `openspec/changes/<change-id>/tasks.md` is ticked, and every phase has its pull request.

   If not, say what is missing and stop.

3. **Add the archive branch.** `gh stack top`, then `gh stack add change/<change-id>/archive`.

4. **Archive.** Follow the `openspec-archive-change` skill: merge the delta into `openspec/specs/` and move the change folder to `openspec/changes/archive/`. Check that the concepts documentation and `terminology.adoc` agree with the merged specification. `openspec validate --all --strict`, `make test`, `make build`, and `tools/bin/autotest` must pass.

5. **Open the archive pull request.** Commit (`docs: archive <change-id>`), then `gh stack submit --auto`, which opens it as a draft. Leave it a draft for now: every pull request in a stack stays a draft until the stack is ready to land. Describe it with `gh pr edit`: which requirements change in `openspec/specs/`, and the pull requests of the stack.

6. **Mark the stack ready when it is ready to land.** Wait for CI on every pull request of the stack (`gh pr checks <number> --watch`, in the background). The stack is ready to land when the plan pull request carries `plan-approved`, the archive pull request is on top, and CI passed on every pull request; then mark every pull request of the stack ready for review (`gh pr ready <number>`). If CI fails, leave them drafts and report the failure.

7. **Stop.** Report the pull request URL, and whether the stack is now marked ready. Tell the user to review how `openspec/specs/` changes, then run `/jqpp-land` to merge the stack. Do not merge here.
