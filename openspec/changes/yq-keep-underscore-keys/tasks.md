## 1. `yq++` keeps every key

- [ ] 1.1 Add the `yq` test type to `tools/bin/_autotest.sh` as design.md Decision 2 describes, and add one case under `tools/etc/autotest/yq/` for each scenario in `specs/commands/yaml-front-end/spec.md`; verify the underscore case fails and the local-node case passes on the unchanged `yq++`
- [ ] 1.2 Remove `_strip` and the `jq` dependency from `tools/bin/yq++` and update its header comment; verify `make test`, `make build`, and `tools/bin/autotest` pass
- [ ] 1.3 Update the `yq++` section of `README.md` (no key removal, no `jq` requirement, holder fields move to `$local` and `reflocal`) and record the **BREAKING** change with that migration in `CHANGELOG.md`; verify `openspec validate --all --strict` passes
