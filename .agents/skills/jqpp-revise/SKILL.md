---
name: jqpp-revise
description: Revise the plan of a jq++ change after it was approved - withdraw plan-approved, amend the plan pull request, and rebase the phases stacked above it. Use when implementation shows the plan was wrong, or the user wants to change an agreed plan, or says "jqpp revise".
metadata:
  author: jqplusplus
  version: "1.0"
---

Amend an agreed plan so that the change is visible as a decision.
`tools/etc/docs/development/workflow.adoc` is the authority.

## Steps

1. **Precheck.** Run `tools/bin/precheck`. If it fails, show its output and stop.

2. **Find the change and the reason.** The stack's branches are `change/<change-id>/...`. Ask what was wrong with the plan if the user has not said; the reason goes into the plan pull request.

3. **Withdraw the approval.** Find the plan pull request (`gh pr list --head change/<change-id>/plan`) and remove the label: `gh pr edit <number> --remove-label plan-approved`. The stack is no longer ready to land: if it was marked ready, mark every pull request of it as a draft again (`gh pr ready --undo <number>`).

4. **Amend the plan.** `gh stack sync`, then `gh stack bottom` to check out the plan branch. Follow the `openspec-update-change` skill to revise the artifacts, and amend the concepts documentation with them, under the same rules as `/jqpp-propose`. Run `openspec validate --all --strict`.

5. **Commit and rebase.** Commit on the plan branch as a new commit (`docs: revise plan for <change-id>`), then `gh stack rebase` to carry the phases above onto it. Resolve conflicts, most often in `tasks.md`, keeping the ticks of work already done. Then `gh stack push`.

6. **Record the decision.** Comment on the plan pull request: what changed in the plan, and why.

7. **Stop.** Tell the user to review the amended plan and add `plan-approved` again when it is agreed. Phases that the revision invalidates need rework through `/jqpp-implement` afterwards, and get a new AI review through `/jqpp-converge`. If the stack already has an archive pull request, run `/jqpp-archive` after that rework, so that `openspec/specs/` matches the amended delta.
