---
name: jqpp-converge
description: Converge the reviews of a jq++ stack, or of a pull request from jqpp-fix - in rounds, wait for CI, request an AI review of each pull request that changed, and fix or answer every review comment from people and from the AI review, until a round finds nothing or three rounds have run. Use when review comments arrive on a stack or a fix pull request, when jqpp-implement, jqpp-archive or jqpp-fix reach their review step, or when the user says "jqpp converge".
metadata:
  author: jqplusplus
  version: "1.0"
---

Bring a stack, or one pull request from `/jqpp-fix`, to the state the workflow page calls *converged*: every review comment fixed or answered, and the last AI review found nothing new.
`tools/etc/docs/development/workflow.adoc` is the authority; read its section "Converging Reviews" first.

This skill does not wait for people. It answers what is there, asks people to review again, and stops; their later comments are handled the next time it runs.

## How to tell comments apart on GitHub

The AI review and the agent's replies are posted from the same GitHub account as the user's own comments, so the author does not say who wrote a comment. Use markers instead: hidden HTML comments at the end of the comment body.

- Every comment this skill posts ends with `<!-- jqpp-converge -->`.
- After each AI review, post one conversation comment on that pull request, the *AI review record*:

  ```
  AI review of patch <patch-id> (head <short-sha>, round <k>): <n> findings.
  - <url of each review thread the AI review opened>
  <!-- jqpp-converge: ai-review <patch-id> -->
  ```

  `<patch-id>` identifies the pull request's own diff: `gh pr diff <number> | git patch-id --stable`, first field. Unlike the head commit, it survives `gh stack rebase`, which rewrites the commits of every branch above a fix, and of every branch when `main` moves, without changing what they change.

  List only the threads whose first comment is a finding that the AI review reported, matched by file, line and text. A thread that merely appeared while the review ran may be a person's.

  A review thread listed in a record is a thread *of the AI review*. Any other thread was started by a person.
- A pull request *changed since its last AI review* when no record names the patch-id of its current diff.
- A review thread is *answered* when its last comment carries the marker. A review body, or a conversation comment, is answered when a later comment with the marker links to it. A person's reply after the answer makes it unanswered again.

Review threads and their resolution are only in the GraphQL API:

```
gh api graphql -F owner=dakusui -F repo=jqplusplus -F pr=<number> -f query='
  query($owner:String!,$repo:String!,$pr:Int!){repository(owner:$owner,name:$repo){pullRequest(number:$pr){
    reviewThreads(first:100){nodes{id isResolved path line
      comments(first:50){pageInfo{hasNextPage} nodes{url body author{login} createdAt}}}
    pageInfo{hasNextPage}}}}}'
```

If any `hasNextPage` is true, some threads or comments were not fetched: stop and report it rather than judge from part of them.

Resolve a thread with `gh api graphql -f query='mutation{resolveReviewThread(input:{threadId:"<id>"}){thread{isResolved}}}'`. Review bodies come from `gh pr view <number> --json reviews`, and conversation comments from `gh pr view <number> --json comments`.

## Steps

1. **Precheck.** Run `tools/bin/precheck`. If it fails, show its output and stop.

2. **Find what to converge.**
   - A stack: its branches are `change/<change-id>/...`; run `gh stack sync`, then `gh stack view` to list its pull requests.
   - A pull request from `/jqpp-fix`: one pull request based on `main`, on a `<type>/<slug>[-<issue>]` branch. A pull request on a `change/...` branch belongs to a stack, even when it is based on `main`, as the plan pull request is.

   Phase pull requests (`change/<change-id>/phase-<n>`) and pull requests from `/jqpp-fix` get an AI review. The plan pull request and the archive pull request do not, but comments that people leave on them are handled like any other.

3. **Run a round.** At most three rounds per run; count them.

   1. **Wait for CI** on every pull request involved: `gh pr checks <number> --watch`, in the background. If a check fails, fix it in the pull request it belongs to when the fix stays within that pull request's scope; otherwise stop and report the failure.
   2. **Request an AI review** of each reviewable pull request that changed since its last AI review. In Claude Code, run `/code-review medium --comment <number>`. Always give the level: without one, `/code-review` reuses the level last typed, which may be `max` or `ultra`. Use those only when the user asks for one. Another agent uses its own equivalent, posting its findings as inline review comments. Then post the AI review record, listing the threads that this review opened.
   3. **Collect** every review comment on the pull requests involved that is not answered yet: review threads that are unresolved, review bodies with text, and conversation comments. Skip comments that carry the marker, and records.
   4. **Handle each one.**
      - **A real defect:** fix it in the pull request it belongs to. Check out that branch, commit, and in a stack run `gh stack rebase`, then `gh stack push`; for a pull request from `/jqpp-fix`, `git push`. Run the checks the workflow page asks for on that kind of pull request (`make test`, `make build`, `tools/bin/autotest`, and `openspec validate --all --strict` where they apply). Reply naming the commit.
      - **Not a defect, in your judgement:** reply saying why. Be specific; "not an issue" is not an answer.
      - **A comment that would change what the plan says**, including any comment on the plan pull request that asks for a change: do not act on it. Reply that it needs `/jqpp-revise`, finish handling the other comments of this round, then stop after this round and tell the user to run `/jqpp-revise`.
      - **A question only a person can settle**, such as a choice of name or of scope: reply with a proposed answer and ask the person to decide. Do not act on the proposal until they answer.
   5. **Resolve** each thread of the AI review that you fixed or answered in this round. Never resolve a thread that a person started: that person resolves it.
   6. **Ask people to review again.** For each person whose comment led to a fix, `gh pr edit <number> --add-reviewer <login>`. GitHub does not let a pull request's author be a requested reviewer; skip them, since your reply already notifies them.
   7. **Next round or stop.** If this round handled any comment, start another round. Otherwise the run has converged: nothing was left to handle. A round after one that pushed no commit requests no AI review, since nothing changed, so it ends at once unless a person commented in the meantime.

4. **When the limit is reached.** If the third round pushed a commit, stop anyway: the stack is not converged, since that commit has had no AI review. If it only answered comments, nothing is left to handle, and the run has converged. Report what the last AI review found, so that the user can decide whether to run `/jqpp-converge` again.

5. **Mark the stack ready if it now is.** For a stack, check the conditions of "Ready to Land" on the workflow page. If they all hold, mark every pull request of the stack ready for review (`gh pr ready <number>`), unless it already is. If they do not hold and the stack was marked ready, leave it marked ready only when the reason is a new review comment that this run handled; otherwise mark it as drafts again (`gh pr ready --undo <number>`).

6. **Report.**
   - Whether it converged, and how many rounds ran.
   - Each fix, with its commit and the comment that led to it.
   - The comments answered without a change, in one line each.
   - Questions waiting for a person's decision, and threads started by people that are still unresolved. These block landing, and only their authors can resolve them.
   - Whether the stack is now marked ready.
