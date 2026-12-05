---
name: jqpp-land
description: Land a jq++ stack - check CI, mark every pull request of the stack ready, merge the whole stack into main at once, and close the issue. Use when a change's archive pull request is reviewed, when a stack without an OpenSpec change is finished, or when the user says "jqpp land" or wants to merge a stack.
metadata:
  author: jqplusplus
  version: "1.0"
---

Land a stack: check what the question depends on, mark the stack ready for review, which is the request to land it, ask the user, and on a yes merge the whole stack into `main` in one operation.
`tools/etc/docs/development/workflow.adoc` is the authority.

## Steps

1. **Precheck.** Run `tools/bin/precheck`. If it fails, show its output and stop.

2. **Find the stack.** The stack's branches are `change/<change-id>/...`; run `gh stack sync`, then `gh stack view` to list its pull requests.

3. **Check that it is ready to land.**
   - The plan pull request carries `plan-approved`.
   - If the stack has an OpenSpec change (`openspec/changes/<change-id>/` exists on the plan branch), its top pull request is the archive pull request on `change/<change-id>/archive`. If that is missing, suggest `/jqpp-archive` and stop.
   - CI passed on every pull request of the stack (`gh pr checks <number>`).

   If not, say what is missing and stop.

4. **Mark the stack ready for review.** `gh pr ready <number>` for each pull request of the stack. This is the request to land it, so do it only after step 3 passes. Until now they were drafts, so that none could be merged on its own; now GitHub evaluates their mergeability and branch protection.

5. **Ask.** Show the user the stack (`gh stack view`), the pull request it will be merged up to, and whether GitHub reports it mergeable, and ask for confirmation. On anything but a clear yes, stop and report what the user wants changed.

6. **Merge the whole stack.** `gh stack merge <top-pr-number> --merge --yes`, which merges every pull request of the stack in one all-or-nothing operation. Always pass `--merge`: without a method, `gh stack` reuses whichever method was last used on this machine, and this project keeps merge commits. Never merge part of a stack. If the merge fails, nothing has landed: report why.

7. **Close the issue.** If the change answers an issue, close it with a pointer, not a copy of the conclusion: `gh issue close <n> --comment "Answered by openspec/specs/<capability>/spec.md, merged in #<top-pr>."`

8. **Report.** Give the merge commit on `main`. A release is a separate decision: it is made by running the Release workflow on a chosen commit.
