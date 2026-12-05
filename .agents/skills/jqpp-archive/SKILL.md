---
name: jqpp-archive
description: Finish a jq++ change - archive its OpenSpec change in a pull request at the top of its stack, then merge the whole stack into main at once and close the issue. Use when every phase of a change is done, or the user says "jqpp archive" or wants to finish or land a change.
metadata:
  author: jqplusplus
  version: "1.0"
---

Finish a change: the archive pull request goes on top of the stack, and the whole stack merges into `main` in one operation.
`tools/etc/docs/development/workflow.adoc` is the authority.

## Steps

1. **Precheck.** Run `tools/bin/precheck`. If it fails, show its output and stop.

2. **Check that the change is finished.** The stack's branches are `change/<change-id>/...`; run `gh stack sync`.
   - The plan pull request carries `plan-approved`.
   - Every box in `openspec/changes/<change-id>/tasks.md` is ticked, and every phase has its pull request.

   If not, say what is missing and stop.

3. **Add the archive branch.** `gh stack top`, then `gh stack add change/<change-id>/archive`.

4. **Archive.** Follow the `openspec-archive-change` skill: merge the delta into `openspec/specs/` and move the change folder to `openspec/changes/archive/`. Check that the concepts documentation and `terminology.adoc` agree with the merged specification. `openspec validate --all --strict`, `make test`, `make build`, and `tools/bin/autotest` must pass.

5. **Open the archive pull request.** Commit (`docs: archive <change-id>`), then `gh stack submit --auto`. Describe it with `gh pr edit`: which requirements change in `openspec/specs/`, and the pull requests of the stack.

6. **Prepare the merge.** The pull requests of the stack are drafts until now, so that none can be merged on its own. Check that CI passed on all of them; only then mark each ready (`gh pr ready <number>`), as the last step before the merge.

7. **Merge the whole stack, after asking.** Show the user the stack (`gh stack view`) and ask for confirmation. Only on a clear yes, run `gh stack merge <archive-pr-number> --merge --yes`, which merges every pull request of the stack in one all-or-nothing operation. Always pass `--merge`: without a method, `gh stack` reuses whichever method was last used on this machine, and this project keeps merge commits. Never merge part of a stack.

8. **Close the issue.** If the change answers an issue, close it with a pointer, not a copy of the conclusion: `gh issue close <n> --comment "Answered by openspec/specs/<capability>/spec.md, merged in #<archive-pr>."`

9. **Report.** Give the merge commit on `main`. A release is a separate decision: it is made by running the Release workflow on a chosen commit.
