---
name: jqpp-propose
description: Start a change to jq++ - create its stack with gh stack, write the OpenSpec planning artifacts and the concepts-documentation edits, and open the plan pull request. Use when the user wants to propose, plan, or start a change to JSON++ or jq++ behaviour, or says "jqpp propose".
metadata:
  author: jqplusplus
  version: "1.0"
---

Start a change: one stack whose bottom is the plan pull request.
`tools/etc/docs/development/workflow.adoc` is the authority; read its "What Is Written Where" and "One Change, One Stack" sections before writing anything.

**Planning boundary**: this skill writes planning artifacts and documentation only. Do not edit code. Stop after the plan pull request is open.

## Steps

1. **Precheck.** Run `tools/bin/precheck`. If it fails, show its output and stop.

2. **Is a change needed?** A change is needed when the observable behaviour of JSON++ or of the commands changes. A refactoring, or a fix that restores documented behaviour, is not a change: suggest `/jqpp-fix` and stop.

3. **Start from the current `main`.** The working tree must be clean. Run `git fetch origin`, then bring local `main` up to `origin/main`, because a stale `main` makes `gh stack init` branch from an old commit:
   - If the current branch is `main`: `git merge --ff-only origin/main`.
   - Otherwise: `git fetch origin main:main`. If git refuses because `main` is checked out in another worktree, stop and tell the user to update it there.

   If the fast-forward fails, local `main` has commits of its own: stop and tell the user.

4. **Name the change.** Derive a kebab-case change ID from the request, and ask for the issue number if there is one (an issue is optional). Confirm the ID with the user when it is not obvious.

5. **Create the stack.** `gh stack init change/<change-id>/plan`.

6. **Write the plan.** Follow the `openspec-propose` skill to create `openspec/changes/<change-id>/`, with these rules on top of it:
   - Principles of the language, and the mechanisms users observe (such as the evaluation pipeline), go into `tools/etc/docs/concepts/` (`design-principles.adoc`, `evaluation-model.adoc`), with a diagram where a pipeline or precedence is involved. Edit those files now, as part of the plan. New terms go into `terminology.adoc`.
   - Each `### Requirement:` sentence states a rule, not a single case. Scenarios are examples of it, and each should be traceable to an autotest case.
   - `design.md` holds the internal approach only: data structures, algorithms, risks, rejected alternatives. Do not put language rules there.
   - The delta holds only requirement blocks; archiving drops any other text.
   - `tasks.md` has one numbered section per phase; each phase becomes one pull request.
   - Follow `AGENTS.md`: `JSON{plus}{plus}` and `jq{plus}{plus}` in `.adoc` files, one name per concept, terms defined at first use.

7. **Validate.** `openspec validate --all --strict` must pass.

8. **Open the plan pull request.** Commit (`docs: plan <change-id>`), then `gh stack submit --auto`, which opens it as a draft. Leave it a draft: every pull request in a stack stays a draft until `/jqpp-land` proposes landing the stack. Set the title and description with `gh pr edit`:
   - Title: `docs: plan <change-id>`.
   - Say which issue it answers ("Plan for #N"); do not use "Closes".
   - A review guide: read the concepts-documentation diff first, then the requirements in the delta, then `design.md`; `tasks.md` needs only a skim.
   - "Do not merge on its own: this is the bottom of the stack."
   - "When the plan is agreed, add the `plan-approved` label; `/jqpp-implement` will not start before that."

9. **Stop.** Report the pull request URL. Do not implement.
