---
name: jqpp-implement
description: Implement the next phase of a jq++ change as a new pull request on top of its stack, once the plan pull request carries the plan-approved label. Use when the user wants to implement, continue, or start the next phase of a change, or says "jqpp implement".
metadata:
  author: jqplusplus
  version: "1.0"
---

Implement one phase of a change, as one pull request stacked on the previous one.
`tools/etc/docs/development/workflow.adoc` is the authority.

## Steps

1. **Precheck.** Run `tools/bin/precheck`. If it fails, show its output and stop.

2. **Find the change.** The stack's branches are `change/<change-id>/...`. Use the current branch, or ask which change. Run `gh stack sync` so the local stack matches GitHub.

3. **Check the gate.** Find the plan pull request: `gh pr list --head change/<change-id>/plan --json number,labels`. If it does not carry `plan-approved`, stop and tell the user: the plan has to be agreed first. Never add the label yourself.

4. **Pick the phase.** The next phase is the first numbered section of `openspec/changes/<change-id>/tasks.md` with unticked boxes, call it `<n>`. If `change/<change-id>/phase-<n>` already exists, continue on it instead of creating a new one. If every box is ticked, suggest `/jqpp-archive` and stop.

5. **Add the branch.** Check out the top of the stack (`gh stack top`), then `gh stack add change/<change-id>/phase-<n>`.

6. **Implement section `<n>` only.** Follow the `openspec-apply-change` skill, limited to the tasks of section `<n>`, and tick each box as it is done. Tests and documentation for this phase land in this phase.
   If the implementation shows the plan is wrong, stop and suggest `/jqpp-revise`; do not change the plan's meaning here.

7. **Verify.** `make test`, `make build`, and `tools/bin/autotest` must pass, and `openspec validate --all --strict`.

8. **Open the pull request.** Commit, then `gh stack submit --auto`, which opens it as a draft. Leave it a draft: every pull request in a stack stays a draft until the stack is ready to land, which needs the archive pull request on top, so never mark one ready here. Set the title and description with `gh pr edit`: which phase of which change, the tasks it covers, and how it was verified.

9. **Stop after one phase.** Report the pull request URL and what the next phase is.
