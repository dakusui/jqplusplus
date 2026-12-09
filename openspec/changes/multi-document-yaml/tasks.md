## 1. `jq++` evaluates every input document

- [x] 1.1 Extend `tools/bin/_autotest.sh` as design.md Decision 5 describes for the `normal` and `negative` test types (`input.<ext>`, `stdin`, `inputs`, an optional `expected.json` for a negative case); verify every existing case still passes
- [x] 1.2 Add autotest cases under `tools/etc/autotest/input-documents/` for each scenario of the requirements "Every input document of a YAML input is evaluated", "Empty documents are skipped", "Input documents are evaluated independently", and "An error names the input document" in `specs/commands/input-documents/spec.md`; verify the multi-document cases fail on the unchanged `jq++`
- [x] 1.3 Add `parseYAMLDocuments` (design.md Decision 1) with unit tests for empty, comment-only, trailing-separator, and non-mapping documents
- [x] 1.4 Add `LoadInputDocuments` and resolve and evaluate each input document with its own node pool (Decision 2); name the document in errors (Decision 3); verify `make test`, `make build`, and `tools/bin/autotest` pass
- [x] 1.5 Update the README's input section and add the change to `CHANGELOG.md`

## 2. A pulled-in file or local node holds at most one document

- [ ] 2.1 Add autotest cases under `tools/etc/autotest/input-documents/` for each scenario of the requirement "A pulled-in file or local node holds at most one document"; verify the two-document cases fail on the code of phase 1
- [ ] 2.2 Make `parseYAML` apply the pulled-in rule (Decision 1), naming the file or the local node; verify `make test`, `make build`, and `tools/bin/autotest` pass
- [ ] 2.3 Record the **BREAKING** change for parents with several documents in `CHANGELOG.md`, with the migration (split the file)

## 3. `yq++` emits a YAML stream

- [ ] 3.1 Extend `run_yq_test` as Decision 5 describes (read a YAML stream back; honour `stdin` and `inputs`), and add a `yq` case for each new scenario in `specs/commands/yaml-front-end/spec.md`; verify the new cases fail on the unchanged `yq++`
- [ ] 3.2 Make `tools/bin/yq++` read a stream of JSON values and emit one YAML document per value (Decision 4), in both the Ruby and the Python branch; verify `tools/bin/autotest` passes with each emitter
- [ ] 3.3 Update the `yq++` section of `README.md` and add the fix to `CHANGELOG.md`; verify `openspec validate --all --strict` passes
