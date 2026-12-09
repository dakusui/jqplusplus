#!/bin/bash -eu
set -E -eu -o pipefail
shopt -s inherit_errexit

_JF="${1:?Specify 'jf' to test in absolute path}"
_TEST_ROOT_DIR="${2:?Specify a directory in which test dirs are stored.}"
_TARGET_TESTS="${3:-*}"
_JF_PATH=.:${_TEST_ROOT_DIR}/base
JF_BASEDIR="$(dirname "$(dirname "${0}")")"
export JF_BASEDIR

# shellcheck disable=SC1090 source=lib/core.sh
source "${JF_BASEDIR}/lib/core.sh"

# Runs a command on the input of the case in directory $1, described by its
# test.json $2, writing standard output to $3 and standard error to $4:
#   "inputs": [...]  the files in the directory passed as operands, in order;
#   "stdin": true    input.<ext> fed on standard input, with "args" as operands;
#   otherwise        input.<ext> passed as the only operand.
function _run_on_input() {
  local _dirname="${1}" _testfile="${2}" _out="${3}" _err="${4}"
  shift 4
  local -a _operands=()
  local _input i
  _input="$(find "${_dirname}" -maxdepth 1 -name 'input.*' -print -quit)"
  if [[ "$(jq -r '.inputs // empty | length' "${_testfile}")" == "" && -z "${_input}" ]]; then
    echo "autotest: no input.* file and no \"inputs\" in ${_testfile}" >"${_err}"
    return 2
  fi
  if [[ "$(jq -r '.inputs // empty | length' "${_testfile}")" != "" ]]; then
    while IFS= read -r i; do
      _operands+=("${_dirname}/${i}")
    done < <(jq -r '.inputs[]' "${_testfile}")
    "${@}" "${_operands[@]}" >"${_out}" 2>"${_err}"
  elif [[ "$(jq -r '.stdin // false' "${_testfile}")" == "true" ]]; then
    while IFS= read -r i; do
      _operands+=("${i}")
    done < <(jq -r '.args // [] | .[]' "${_testfile}")
    "${@}" "${_operands[@]}" <"${_input}" >"${_out}" 2>"${_err}"
  else
    "${@}" "${_input}" >"${_out}" 2>"${_err}"
  fi
}

function run_normal_test() {
  local _testfile="${1}"
  local _dirname
  local _diff
  local _ret=1
  _dirname="$(dirname ${_testfile})"
  _run_on_input "${_dirname}" "${_testfile}" "${_dirname}/test-output.json" "${_dirname}/test-error.txt" "${_JF}" || return 1
  {
    diff <(jq -S . "${_dirname}/expected.json") <(jq -S . "${_dirname}/test-output.json") >"${_dirname}/test-output.diff"
  }
  _diff=$(cat "${_dirname}/test-output.diff") || return 1
  if [[ -z ${_diff} ]]; then
    message "PASSED"
    _ret=0
  else
    _ret=1
    message "FAILED: diff--->
    ${_diff}
    ---"
  fi
  return ${_ret}
}

# Converts a YAML stream on stdin to JSON, one value per document, with a
# plain YAML parser restricted to safe types, as safe_load is. jq++ is not used
# here, because it would evaluate eval:, raw:, and reserved keywords that are
# data in yq++'s output.
function _yaml_to_json() {
  if command -v ruby >/dev/null 2>&1; then
    ruby -ryaml -rjson -e '
      cl = Psych::ClassLoader::Restricted.new([], [])
      YAML.parse_stream(STDIN.read).children.each do |d|
        puts JSON.dump(Psych::Visitors::NoAliasRuby.new(Psych::ScalarScanner.new(cl), cl).accept(d.root))
      end'
  elif command -v python3 >/dev/null 2>&1; then
    python3 -c 'import sys,json,yaml; [print(json.dumps(d)) for d in yaml.safe_load_all(sys.stdin)]'
  else
    echo "need ruby or python3 to read YAML" >&2
    return 1
  fi
}

# Runs yq++ on the input of the case (see _run_on_input), with the jq++ under
# test first on PATH, reads the emitted YAML stream back with a plain YAML
# parser, and compares its values with expected.json, so the result does not
# depend on how yq++ formats YAML. With "readBack": "jq++" in test.json, the
# stream is read back with jq++ --input yaml instead, for the cases that check
# that jq++ reads yq++'s output as the same values.
function run_yq_test() {
  local _testfile="${1}"
  local _dirname _diff _emitter
  local -a _emitters=()
  local _ret=0
  _dirname="$(dirname "${_testfile}")"
  command -v ruby >/dev/null 2>&1 && _emitters+=(ruby)
  python3 -c 'import yaml' >/dev/null 2>&1 && _emitters+=(python3)
  [[ ${#_emitters[@]} -gt 0 ]] || {
    message "FAILED: need ruby or python3 with PyYAML"
    return 1
  }
  for _emitter in "${_emitters[@]}"; do
    YQPP_EMITTER="${_emitter}" PATH="$(dirname "${_JF}"):${PATH}" _run_on_input "${_dirname}" "${_testfile}" "${_dirname}/test-output.yaml" "${_dirname}/test-error.txt" "${JF_BASEDIR}/bin/yq++" || return 1
    if [[ "$(jq -r '.readBack // ""' "${_testfile}")" == "jq++" ]]; then
      "${_JF}" --input yaml <"${_dirname}/test-output.yaml" >"${_dirname}/test-output.json" 2>>"${_dirname}/test-error.txt" || return 1
    else
      _yaml_to_json <"${_dirname}/test-output.yaml" >"${_dirname}/test-output.json" 2>>"${_dirname}/test-error.txt" || return 1
    fi
    diff <(jq -S . "${_dirname}/expected.json") <(jq -S . "${_dirname}/test-output.json") >"${_dirname}/test-output.diff" || true
    _diff=$(cat "${_dirname}/test-output.diff") || return 1
    if [[ -n ${_diff} ]]; then
      _ret=1
      message "FAILED with ${_emitter}: diff--->
    ${_diff}
    ---"
    fi
  done
  [[ ${_ret} == 0 ]] && message "PASSED (${_emitters[*]})"
  return ${_ret}
}

function run_commandline_test() {
  local _testfile="${1}"
  local _dirname _diff _option
  local _ret=1
  _dirname="$(dirname "${_testfile}")"
  _option="$(jq -r -c '.option' "${_testfile}")"
  ${_JF} "${_option}" >"${_dirname}/test-output".json 2>"${_dirname}/test-error.txt" || return 1
  local _mismatches="${_dirname}/test-output.diff"
  {
    local _expected
    local _error
    local i
    _error="$(cat "${_dirname}/test-error.txt")"
    IFS=$'\n' read -d '' -a _expected <"${_dirname}/expected.txt"
    for i in "${_expected[@]}"; do
      if [[ ${_error} == *"${i}"* ]]; then
        continue
      else
        echo "${i}" >>"${_mismatches}"
      fi
    done
  }
  if [[ -f ${_mismatches} ]]; then
    local _diff
    _diff=$(cat "${_mismatches}") || return
    _ret=1
    message "FAILED: missing messages in stderr--->
    ${_diff}
    ---"
  else
    message "PASSED"
    _ret=0
  fi
  return ${_ret}
}

function run_negative_test() {
  local _testfile="${1}"
  local _dirname
  local _ret=1
  _dirname="$(dirname ${_testfile})"
  _run_on_input "${_dirname}" "${_testfile}" "${_dirname}/test-output.json" "${_dirname}/test-error.txt" "${_JF}" && {
    message "ABNORMAL EXIT WAS EXPECTED BUT IT WAS NORMAL:<${_JF}>:<$?>"
    return 1
  }
  local _mismatches="${_dirname}/test-output.diff"
  # An optional expected.json is the standard output printed before the failure.
  [[ -e "${_dirname}/expected.json" ]] && {
    diff <(jq -S . "${_dirname}/expected.json") <(jq -S . "${_dirname}/test-output.json") >>"${_mismatches}" || true
    [[ -s "${_mismatches}" ]] || rm -f "${_mismatches}"
  }
  {
    local _expected _error i
    _error="$(cat "${_dirname}/test-error.txt")"
    IFS=$'\n' read -d '' -a _expected <"${_dirname}/expected.txt"
    for i in "${_expected[@]}"; do
      if [[ ${_error} =~ ${i} ]]; then
        continue
      else
        echo "< ${i}" >>"${_mismatches}"
      fi
    done
  }
  [[ -e "${_dirname}/unexpected.txt" ]] && {
    local _expected _error i
    _error="$(cat "${_dirname}/test-error.txt")"
    IFS=$'\n' read -d '' -a _expected <"${_dirname}/unexpected.txt"
    for i in "${_expected[@]}"; do
      if [[ ${_error} =~ ${i} ]]; then
        echo "> ${i}" >>"${_mismatches}"
      else
        continue
      fi
    done
  }
  if [[ -f ${_mismatches} ]]; then
    local _diff
    _diff=$(cat "${_mismatches}") || return
    _ret=1
    message "FAILED: missing messages in stderr--->
    ${_diff}
    ---"
  else
    message "PASSED"
    _ret=0
  fi
  return ${_ret}
}

run_ignore_test() {
  message "IGNORED"
}

function _failure_message() {
  local _expected_validity_level="${1}"
  local _schema="${2}"
  local _expectation="${3}"
  message "(Expectation:${_expected_validity_level}):Expected to be ${_expectation} with ${_schema} schema but not:'${_dirname/input.txt/}'"
  cat "${_dirname}/test-output-${_schema}".txt >&2
}

function run_validation_test() {
  local _testfile="${1}"
  local _actual_strict
  local _actual_lenient
  local _expected_validity_level
  local _ret=0
  _expected_validity_level=$(jq -r -c ".expectation.validityLevel" "${_testfile}")
  _dirname="$(dirname ${_testfile})"
  ${_JF} "${_dirname}/input.json" --nested-templating-levels=0 --validation=lenient &>"${_dirname}/test-output-lenient".txt
  _actual_lenient=$?
  ${_JF} "${_dirname}/input.json" --nested-templating-levels=0 --validation=strict &>"${_dirname}/test-output-strict".txt
  _actual_strict=$?
  if [[ "${_expected_validity_level}" == "strict" ]]; then
    if [[ "${_actual_lenient}" != 0 ]]; then
      _failure_message "${_expected_validity_level}" "lenient" "valid"
      _ret=1
    fi
    if [[ "${_actual_strict}" != 0 ]]; then
      _failure_message "${_expected_validity_level}" "strict" "valid"
      _ret=1
    fi
  elif [[ "${_expected_validity_level}" == "lenient" ]]; then
    if [[ "${_actual_lenient}" != 0 ]]; then
      _failure_message "${_expected_validity_level}" "lenient" "valid"
      _ret=1
    fi
    if [[ "${_actual_strict}" == 0 ]]; then
      _failure_message "${_expected_validity_level}" "strict" "INVALID"
      _ret=1
    fi
  elif [[ "${_expected_validity_level}" == "invalid" ]]; then
    if [[ "${_actual_lenient}" == 0 ]]; then
      _failure_message "${_expected_validity_level}" "lenient" "INVALID"
      _ret=1
    fi
    if [[ "${_actual_strict}" == 0 ]]; then
      _failure_message "${_expected_validity_level}" "strict" "INVALID"
      _ret=1
    fi
  else
    message "Unknown expectation validity level:'${_expected_validity_level}' was specified."
    return 1
  fi
  if [[ ${_ret} == 0 ]]; then
    message "PASSED"
  else
    message "FAILED"
  fi
  return ${_ret}
}

function _run_testcase() {
  local _executor="${1}"
  shift
  bash "${_executor}" "${@}"
  return $?
}

function run_suite_test() {
  local _testfile="${1}"
  local _testfile_dir="${_testfile}"
  local _executor
  local _numtestcases
  local _numfailed=0
  local _ret=0
  _testfile_dir="$(dirname ${_testfile}"")"
  _executor="${_testfile_dir}/$(jq -r -c '.args.executor' "${_testfile}")"
  _numtestcases="$(jq -r -c '.args.testCases | length' ${_testfile})"
  message ""
  for i in $(seq 0 $((_numtestcases - 1))); do
    message -n "  Running test case [${i}]"
    # shellcheck disable=SC2046
    _run_testcase "${_executor}" $(jq -r -c ".args.testCases[${i}].args[]" "${_testfile}") || {
      _ret=1
      _numfailed=$((_numfailed + 1))
      message "...FAILED"
      continue
    }
    message "...PASSED"
  done
  message "  ${_numfailed} test cases (out of ${_numtestcases}) have failed"
  if [[ ${_ret} == 0 ]]; then
    message "PASSED"
  else
    message "FAILED"
  fi
  return ${_ret}
}

function runtest() {
  local _test_json="${1}"
  local _dirname="${_test_json%/test.json}"
  local _test_type
  _test_type="$(jq -r -c ".testType" "${_test_json}")" || return 1
  message -n "executing test(${_test_type}):'${_dirname#${_TEST_ROOT_DIR}/}':..."

  export JF_PATH
  JF_PATH="${_JF_PATH}"
  "run_${_test_type}_test" "${_test_json}" || return 1
}

function clean() {
  find "${_TEST_ROOT_DIR}" -name 'test-output*' -exec rm {} \;
}

function main() {
  local -a failed=()
  local passed=0
  local skipped=0
  local run=0
  local numtests=0
  local -a tests
  local _target_tests="${_TARGET_TESTS}"
  message "${_TEST_ROOT_DIR}:target=${_TARGET_TESTS}"
  _target_tests="*${_TARGET_TESTS}*"
  while IFS='' read -r -d '' i; do
    numtests=$((numtests + 1))
    tests+=("${i}")
  done < <(find "${_TEST_ROOT_DIR}" -type f -name test.json -print0)
  for i in "${tests[@]}"; do
    if [[ "x${i}" == x${_target_tests} ]]; then
      run=$((run + 1))
      {
        runtest "${i}" && passed=$((passed + 1))
      } || failed+=("${i}")
    else
      skipped=$((skipped + 1))
      message "Skipping ${i}"
    fi
  done

  if [[ ${#failed[@]} == 0 ]]; then
    message "No test failed (total=${numtests}; passed=${passed}; skipped=${skipped})"
  else
    message "${#failed[@]} test(s) FAILED (total=${numtests}; passed=${passed}; run=${run}; skipped=${skipped})"
    for i in "${failed[@]}"; do
      message "${i}"
    done
    return 1
  fi
}

clean || exit 1
main || exit 1
