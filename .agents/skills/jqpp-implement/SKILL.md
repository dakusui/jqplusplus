---
name: jqpp-implement
description: Implement an approved jq++ plan - once the plan pull request carries the plan-approved label, add a pull request for each remaining phase on top of its stack, then archive the change, converge the reviews with jqpp-converge, and mark the stack ready. With the argument "one", implement only the next phase. Use when the user wants to implement, continue, or start the next phase of a change, says "jqpp implement", or says "do it" about a plan that was just approved.
metadata:
  author: jqplusplus
  version: "1.0"
---

Implement a change: apply each remaining phase as its own pull request, stacked on the previous one, then archive the change and converge the stack.
Once the plan is approved, one run takes the change to a stack that is ready to land; "do it" after an approval means this.
With the argument `one`, stop after the next phase.
`tools/etc/docs/development/workflow.adoc` is the authority.

## Steps

1. **Precheck.** Run `tools/bin/precheck`. If it fails, show its output and stop.

2. **Find the change.** The stack's branches are `change/<change-id>/...`. Use the current branch, or ask which change. Run `gh stack sync` so the local stack matches GitHub.

3. **Check the gate.** Find the plan pull request: `gh pr list --head change/<change-id>/plan --json number,labels`. If it does not carry `plan-approved`, stop and tell the user: the plan has to be agreed first. Never add the label yourself.

4. **Pick the phase.** The next phase is the first numbered section of `openspec/changes/<change-id>/tasks.md` with unticked boxes, call it `<n>`. If `change/<change-id>/phase-<n>` already exists, continue on it instead of creating a new one. If every box is already ticked, no phase is left: if the stack has no archive pull request (`gh pr list --head change/<change-id>/archive`), go to step 9; otherwise go to step 10.

5. **Add the branch.** Check out the top of the stack (`gh stack top`), then `gh stack add change/<change-id>/phase-<n>`.

6. **Implement section `<n>` only.** Follow the `openspec-apply-change` skill, limited to the tasks of section `<n>`, and tick each box as it is done. Tests and documentation for this phase land in this phase.
   If the implementation shows the plan is wrong, stop and suggest `/jqpp-revise`; do not change the plan's meaning here.

7. **Verify.** `make test`, `make build`, and `tools/bin/autotest` must pass, and `openspec validate --all --strict`. If a failure cannot be fixed within this phase, stop and report it.

8. **Open the pull request, then go on.** Commit, then `gh stack submit --auto`, which opens it as a draft. Leave it a draft: every pull request in a stack stays a draft until the stack is ready to land, so never mark a phase pull request ready in this step. Set the title and description with `gh pr edit`: which phase of which change, the tasks it covers, and how it was verified.
   With the argument `one`, go to step 11. Otherwise, if boxes of `tasks.md` are still unticked, go back to step 4 for the next phase.

9. **Archive after the last phase.** Follow steps 3 to 5 of the `jqpp-archive` skill: put the archive branch on top of the stack, archive the change, and open the archive pull request as a draft.

10. **Converge and mark ready.** Run the `jqpp-converge` skill on the stack. It waits for CI, requests an AI review of each phase pull request, fixes or answers every review comment, and marks the stack ready once it is ready to land. If it stops because a comment would change the plan, stop here too and suggest `/jqpp-revise`.

11. **Stop.** Report the pull request URLs. If a phase is left, say which one is next. If the change was archived, say whether the stack converged and is now marked ready, list the threads started by people that are still unresolved, since they block landing, and tell the user to review the stack, reading the archive pull request closely where the delta modifies or removes existing requirements, then run `/jqpp-land`.
