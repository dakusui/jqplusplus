## 1. Carry the document root as a value of any kind (#55)

- [x] 1.1 Widen the document types to `any` as design.md Decision 2 describes, keeping non-object roots rejected at the entry; verify `make test`, `make build`, and `tools/bin/autotest` pass with no test changed
- [x] 1.2 Add `resolveRoot` (Decision 1) as the entry for the file that is run and for each input document, still rejecting a non-object root; verify the same suites pass unchanged

## 2. The root position is written `.`

- [x] 2.1 Add autotest cases for each scenario of the requirement "The root position is written `.`" in `specs/expression-evaluation/document-root/spec.md` that does not need a non-object root; verify they fail on the code of phase 1
- [x] 2.2 Change `PathArrayToPathExpression` and `PathExpressionToPathArray` as Decision 4 describes, with unit tests for `[]`, `"."`, and `""`; verify `make test` and `tools/bin/autotest` pass
- [x] 2.3 Update `topathexpr` and `topatharray` in `tools/etc/docs/reference/builtins.adoc`, and record the **BREAKING** change of `topathexpr([])` in `CHANGELOG.md` with the migration

## 3. Accept roots of any kind

- [x] 3.1 Add autotest cases for each remaining scenario in `specs/expression-evaluation/document-root/spec.md`, and for the requirements "An input document may have a root of any kind" and "A failing input document is named in the error" in `specs/commands/input-documents/spec.md`; replace the case `input-documents/second-document-not-a-mapping`; verify the new positive cases fail on the code of phase 2
- [x] 3.2 Make `resolveRoot` accept a root of any kind (Decision 1) and `parseYAMLDocuments` decode documents of any kind (Decision 5); verify `make test`, `make build`, and `tools/bin/autotest` pass
- [x] 3.3 Add autotest cases for the requirement "A pulled-in file or local node has an object root", reword the error (Decision 3), and update `inheritance/nodelevel/negative`; verify `tools/bin/autotest` passes
- [x] 3.4 Document roots that are not objects in the README (it said nowhere that the input must be an object, so a new section explains them), and add the change to `CHANGELOG.md`

## 4. `yq++` emits values of every kind

- [ ] 4.1 Add `yq` autotest cases for the new scenarios in `specs/commands/yaml-front-end/spec.md`; verify the null case fails with the Ruby emitter on the code of phase 3
- [ ] 4.2 Make the Ruby branch of `tools/bin/yq++` write `null` explicitly (Decision 6); verify `tools/bin/autotest` passes with each emitter
- [ ] 4.3 Add the fix to `CHANGELOG.md`; verify `openspec validate --all --strict` passes
