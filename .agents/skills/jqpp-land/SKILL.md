---
name: jqpp-land
description: Land a jq++ stack that is marked ready - check it is still ready to land, merge the whole stack into main at once, and close the issue. Use when a change's stack, archive pull request included, is reviewed, when a stack without an OpenSpec change is finished, or when the user says "jqpp land" or wants to merge a stack.
metadata:
  author: jqplusplus
  version: "1.0"
---

Land a stack: check that it is marked ready and still ready to land, ask the user, and on a yes merge the whole stack into `main` in one operation.
Marking the stack ready is not part of landing: it happens as soon as the stack is ready to land, as the section "Ready to Land" of the workflow page describes.
`tools/etc/docs/development/workflow.adoc` is the authority.

## Steps

1. **Precheck.** Run `tools/bin/precheck`. If it fails, show its output and stop.

2. **Find the stack.** The stack's branches are `change/<change-id>/...`; run `gh stack sync`, then `gh stack view` to list its pull requests.

3. **Check that it is marked ready.** Every pull request of the stack is ready for review, not a draft (`gh pr view <number> --json isDraft`). If any is still a draft, stop and say which, and what keeps the stack from being ready to land. If nothing does, say that the stack should have been marked ready when it became ready to land; do not mark it here.

4. **Check that it is still ready to land.** The conditions can change after the stack was marked ready, so check them again:
   - The plan pull request carries `plan-approved`.
   - If the stack has an OpenSpec change (`openspec/changes/<change-id>/` exists on the plan branch), its top pull request is the archive pull request on `change/<change-id>/archive`. If that is missing, suggest `/jqpp-implement`, which archives the change after its last phase, and stop.
   - CI passed on every pull request of the stack (`gh pr checks <number>`).
   - The stack is converged, as the `jqpp-converge` skill defines it: every review comment is fixed or answered, and an AI review record names the patch-id of each phase pull request's current diff.

   If not, say what is missing, mark every pull request of the stack as a draft again (`gh pr ready --undo <number>`), and stop. If the only thing missing is that a new review comment is unanswered, keep the stack marked ready instead, suggest `/jqpp-converge`, and stop.

   Then check that no pull request of the stack has an unresolved review thread that a person started (any thread that no AI review record lists; see the `jqpp-converge` skill for the query). Such a thread blocks landing even when it has an answer. If there is one, list them with their URLs, say that only their authors can resolve them, and stop; do not mark the stack as drafts for this.

5. **Ask.** Show the user the stack (`gh stack view`), the pull request it will be merged up to, and whether GitHub reports it mergeable, and ask for confirmation. On anything but a clear yes, stop and report what the user wants changed.

6. **Merge the whole stack.** `gh stack merge <top-pr-number> --merge --yes`, which merges every pull request of the stack in one all-or-nothing operation. Always pass `--merge`: without a method, `gh stack` reuses whichever method was last used on this machine, and this project keeps merge commits. Never merge part of a stack. If the merge fails, nothing has landed: report why.

7. **Close the issue.** If the change answers an issue, close it with a pointer, not a copy of the conclusion: `gh issue close <n> --comment "Answered by openspec/specs/<capability>/spec.md, merged in #<top-pr>."`

8. **Report.** Give the merge commit on `main`. A release is a separate decision: it is made by running the Release workflow on a chosen commit.
