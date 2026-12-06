---
name: jqpp-archive
description: Archive a finished jq++ change - merge its OpenSpec delta into openspec/specs/ in a draft pull request at the top of its stack, then mark the stack ready once CI passes. This is the archive step that jqpp-implement runs after the last phase; run it on its own to archive again after jqpp-revise changed an archived delta, or when the user says "jqpp archive".
metadata:
  author: jqplusplus
  version: "1.0"
---

Archive a change: the archive pull request goes on top of the stack, as a draft.
This is the archive step of implementing a change: `/jqpp-implement` runs it after the last phase, because it records a decision already made.
Run it on its own to archive again, after `/jqpp-revise` has changed a delta that was already archived.
The archive pull request is reviewed with the rest of the stack; `/jqpp-land` merges the stack afterwards.
`tools/etc/docs/development/workflow.adoc` is the authority.

## Steps

1. **Precheck.** Run `tools/bin/precheck`. If it fails, show its output and stop.

2. **Check that the change is finished.** The stack's branches are `change/<change-id>/...`; run `gh stack sync`.
   - The plan pull request carries `plan-approved`.
   - Every box in `openspec/changes/<change-id>/tasks.md` is ticked, and every phase has its pull request.

   If not, say what is missing and stop.

3. **Check out the archive branch.** If `change/<change-id>/archive` does not exist, `gh stack top`, then `gh stack add change/<change-id>/archive`.
   If it exists, this is archiving again: check it out and reset it to the branch below it (`git reset --hard <branch-below>`), which drops the earlier archive commit and brings back `openspec/changes/<change-id>/` with the amended delta.

4. **Archive.** Follow the `openspec-archive-change` skill: merge the delta into `openspec/specs/` and move the change folder to `openspec/changes/archive/`. Check that the concepts documentation and `terminology.adoc` agree with the merged specification. `openspec validate --all --strict`, `make test`, `make build`, and `tools/bin/autotest` must pass.

5. **Open or update the archive pull request.** Commit (`docs: archive <change-id>`), then `gh stack submit --auto`, which opens it as a draft, or `gh stack push` if it is already open. Leave it a draft for now: every pull request in a stack stays a draft until the stack is ready to land. Describe it with `gh pr edit`: which requirements change in `openspec/specs/`, and the pull requests of the stack.

6. **Mark the stack ready when it is ready to land.** Wait for CI on every pull request of the stack (`gh pr checks <number> --watch`, in the background). The stack is ready to land when the plan pull request carries `plan-approved`, the archive pull request is on top, and CI passed on every pull request; then mark every pull request of the stack ready for review (`gh pr ready <number>`). If CI fails, leave them drafts and report the failure. After `/jqpp-revise`, `plan-approved` may still be missing: then leave them drafts, and mark them ready once the label is added again.

7. **Stop.** Report the pull request URL, and whether the stack is now marked ready. Tell the user to review the stack, reading closely how `openspec/specs/` changes where the delta modifies or removes existing requirements, then run `/jqpp-land` to merge the stack. Do not merge here.
