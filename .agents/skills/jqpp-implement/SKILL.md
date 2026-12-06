---
name: jqpp-implement
description: Implement the next phase of a jq++ change as a new pull request on top of its stack, once the plan pull request carries the plan-approved label; after the last phase, also archive the change and mark the stack ready once CI passes. Use when the user wants to implement, continue, or start the next phase of a change, or says "jqpp implement".
metadata:
  author: jqplusplus
  version: "1.0"
---

Implement one phase of a change, as one pull request stacked on the previous one.
Implementing a change means applying its phases and then archiving it: after the phase that ticks the last box of `tasks.md`, this skill also runs the archive step.
`tools/etc/docs/development/workflow.adoc` is the authority.

## Steps

1. **Precheck.** Run `tools/bin/precheck`. If it fails, show its output and stop.

2. **Find the change.** The stack's branches are `change/<change-id>/...`. Use the current branch, or ask which change. Run `gh stack sync` so the local stack matches GitHub.

3. **Check the gate.** Find the plan pull request: `gh pr list --head change/<change-id>/plan --json number,labels`. If it does not carry `plan-approved`, stop and tell the user: the plan has to be agreed first. Never add the label yourself.

4. **Pick the phase.** The next phase is the first numbered section of `openspec/changes/<change-id>/tasks.md` with unticked boxes, call it `<n>`. If `change/<change-id>/phase-<n>` already exists, continue on it instead of creating a new one. If every box is already ticked, no phase is left: if the stack has no archive pull request (`gh pr list --head change/<change-id>/archive`), go to step 9; otherwise suggest `/jqpp-land` and stop.

5. **Add the branch.** Check out the top of the stack (`gh stack top`), then `gh stack add change/<change-id>/phase-<n>`.

6. **Implement section `<n>` only.** Follow the `openspec-apply-change` skill, limited to the tasks of section `<n>`, and tick each box as it is done. Tests and documentation for this phase land in this phase.
   If the implementation shows the plan is wrong, stop and suggest `/jqpp-revise`; do not change the plan's meaning here.

7. **Verify.** `make test`, `make build`, and `tools/bin/autotest` must pass, and `openspec validate --all --strict`.

8. **Open the pull request.** Commit, then `gh stack submit --auto`, which opens it as a draft. Leave it a draft: every pull request in a stack stays a draft until the stack is ready to land, which needs the archive pull request on top, so never mark a phase pull request ready in this step. Set the title and description with `gh pr edit`: which phase of which change, the tasks it covers, and how it was verified.

9. **Archive after the last phase.** If boxes of `tasks.md` are still unticked, skip this step. Otherwise follow steps 3 to 6 of the `jqpp-archive` skill: put the archive branch on top of the stack, archive the change, open the archive pull request as a draft, and mark the stack ready once CI passes.

10. **Stop.** Report the pull request URLs. If a phase is left, say which one is next. If the change was archived, say whether the stack is now marked ready, and tell the user to review the stack, reading the archive pull request closely where the delta modifies or removes existing requirements, then run `/jqpp-land`.
