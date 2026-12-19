## 1. Every YAML key is a string, or an error

- [ ] 1.1 Add one autotest case under `tools/etc/autotest/input-documents/` for each scenario in `specs/commands/input-documents/spec.md` (`normal` for the readable keys, `negative` for the errors), reusing `non-string-keys-below-root/collection-key` for the sequence key, and one case under `tools/etc/autotest/yq/` for the new scenario in `specs/commands/yaml-front-end/spec.md`; verify only the null-key case fails on the unchanged code
- [ ] 1.2 Make `stringYAMLKey` in `internal/json.go` report a null key as an error, as design.md Decision 1 describes, simplify `stringifyYAMLKeys` and its comment, and change the "null key is dropped" case in `internal/yamldocs_test.go` to expect the error; verify `make test`, `make build`, and `tools/bin/autotest` pass
- [ ] 1.3 Record the **BREAKING** change in `CHANGELOG.md`; verify `openspec validate --all --strict` passes
