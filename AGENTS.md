# AGENTS

## Documentation Notes

- In AsciiDoc documentation, prefer `JSON{plus}{plus}` and `jq{plus}{plus}` over literal `JSON++` and `jq++`.
- This also applies inside backticks and other inline markup in `.adoc` files, where literal `++` may render incorrectly or disappear in generated HTML.
- For filename extensions and concrete command/file examples where the literal text matters, keep the real spelling such as `.json++` or `jq++` if that is what users must type.

## Terminology Discipline

- Define a term at its first use, or link to its definition in `tools/etc/docs/concepts/terminology.adoc`. This applies to issue comments and design proposals, not only shipped documentation.
- Use one name per concept. Do not alternate synonyms (for example "token" / "marker" / "positional token") for the same thing.
- New concepts introduced by a design belong in `terminology.adoc` when the design lands.

## Development Workflow

- `tools/etc/docs/development/workflow.adoc` is the authority on branches, stacks, and pull requests.
- As soon as you notice that a stack is ready to land, as that page's "Ready to Land" section defines it, mark every pull request of it ready for review with `gh pr ready`, without waiting to be asked. Typical moments: `/jqpp-converge` finishing on a stack with its archive pull request, `plan-approved` added again to a finished stack, CI passing again after a fix. Do not leave it to `/jqpp-land`.
- When review comments arrive on a stack or on a pull request from `/jqpp-fix`, from people or from an AI review, handle them with `/jqpp-converge`. Never resolve a review thread that a person started.
- When a stack that was marked ready stops being ready to land, mark its pull requests as drafts again with `gh pr ready --undo`. A new review comment, or an open thread that a person started, is the exception: keep the stack marked ready and run `/jqpp-converge`; `/jqpp-land` refuses until it is converged and those threads are resolved.
