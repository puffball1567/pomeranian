#!/usr/bin/env python3
"""Verify annotated POSIX mutexes in the checked C++ import profile."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shlex
import shutil
import tempfile


ORDER = "// @lock_order(read_guard < write_guard)"
ORDER_MESSAGE = ("advisory: acquire 'read_guard' before 'write_guard'. Reviewer: verify no path "
                 "acquires them in the reverse order (deadlock risk).")
ACQUIRE_PAIR = "  pthread_mutex_lock(&before);\n  pthread_mutex_lock(&after);"


def inspect(checks, checker, unit, cwd):
    result = checks.invoke([checker, "--format=json", unit, "--", "-std=c++20", "-pthread"], cwd=cwd)
    return result, json.loads(result.stdout)


def verify_generated(checks, checker, cpp, work):
    unit = work / "generated.cpp"
    unit.write_text(cpp)
    result, report = inspect(checks, checker, unit, work)
    checks.require_success(result, "generated mutex checks")
    (scope,) = report["scope"]
    axes = ["ownership", "bounds", "initialisation", "locks"]
    for axis in axes:
        if scope["axes"][axis] != {"mode": "file", "checked": scope["functions"], "unchecked": []}:
            raise RuntimeError(f"incomplete {axis} scope")
    line = cpp[:cpp.index(ORDER)].count("\n") + 1
    if report["findings"] != [{"file": str(unit), "line": line, "code": "LOCK_ORDER",
                               "severity": "advisory", "message": ORDER_MESSAGE}]:
        raise RuntimeError(f"incorrect lock-order evidence: {report['findings']}")
    coverage = report["coverage"]
    modeled = coverage["memoryFunctions"]
    if (modeled < 1 or coverage["verified"] != modeled or coverage["red"] or coverage["unsafeVouches"]
            or not any(f["entry"] == "sum_locked" and f["verified"] and not f["blockers"]
                       for f in coverage["flows"])):
        raise RuntimeError("Koichiro did not verify the imported adapter")
    return unit, {"axes": axes, "functions": scope["functions"], "modeled": modeled,
                  "verified": coverage["verified"], "orderAdvisoryLine": line}


def rejected_programs(checks, driver, checker, fixture, work):
    bindings = work / "bindings.json"
    shutil.copyfile(fixture / bindings.name, bindings)
    text = (fixture / "main.kirsrc").read_text()
    header = (fixture / "adapter.hpp").read_text()
    native = work / "adapter.hpp"
    output = work / "retained.cpp"
    output.write_text("previous artifact\n")
    spy = work / "compiler-spy"
    spy.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    spy.chmod(0o700)

    def reject(name, program, adapter, diagnostic, tool=checker, env=None):
        source = work / (name + ".kirsrc")
        source.write_text(program)
        native.write_text(adapter)
        for command in (("emit", "-o", output), ("run", "-cxx", spy)):
            result = checks.invoke([driver, *command, "-cpp-bindings", bindings, "-koichiro", tool, source],
                                   cwd=work, env=env)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr
                    or (work / "compiler-invoked").exists() or output.read_text() != "previous artifact\n"):
                raise RuntimeError(f"{name} did not stop {command[0]} before compilation: {result.stderr}")
        return {"case": name, "diagnostic": diagnostic, "commands": ["emit", "run"]}

    cases = [
        ("missing-order", text.replace(ORDER + "\n", ""), header, "@lock_class requires @lock_order"),
        ("wrong-class", text.replace("read_guard <", "other_guard <"), header, "@lock_order must name both"),
        ("wrong-mutex", text.replace("before: read_guard", "missing: read_guard"), header,
         "requires one initialized pthread_mutex_t variable missing"),
        ("wrong-field", text.replace("Counter.value:", "Counter.missing:"), header, "requires scalar field missing"),
        ("uninitialized-record-lock", text, header.replace("Counter state{PTHREAD_MUTEX_INITIALIZER, 0}", "Counter state{}"),
         "requires the first field mutex to use PTHREAD_MUTEX_INITIALIZER"),
        ("reverse-order", text, header.replace(ACQUIRE_PAIR, "\n".join(reversed(ACQUIRE_PAIR.splitlines()))),
         "LOCK_ORDER_VIOLATION"),
        ("read-after-unlock", text, header.replace("  const std::uint64_t total = state.value;\n"
                                                    "  pthread_mutex_unlock(&state.mutex);",
                                                    "  pthread_mutex_unlock(&state.mutex);\n"
                                                    "  const std::uint64_t total = state.value;"),
         "UNGUARDED_ACCESS"),
        ("missing-release", text, header.replace("  pthread_mutex_unlock(&after);", "  (void)after;"),
         "LOCK_LEAKED"),
    ]
    rejected = [reject(*case) for case in cases]
    proxy = work / "checker-proxy"
    proxy.write_text("""#!/usr/bin/env python3
import json, os, subprocess, sys

args = sys.argv[1:]
result = subprocess.run([os.environ["LOCK_TEST_KOICHIRO"], *args], capture_output=True)
target, code = os.environ["LOCK_REPORT_CHANGE"].split(":")
if args[0] == "--format=json" and any(a.endswith("/" + target) for a in args):
    obj = json.loads(result.stdout)
    obj["findings"] = [f for f in obj["findings"] if f["code"] != code]
    print(json.dumps(obj))
else:
    sys.stdout.buffer.write(result.stdout)
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for name, target, code, diagnostic in (
            ("missing-advisory", "program.cpp", "LOCK_ORDER", "Koichiro omitted 1 LOCK_ORDER advisories"),
            ("missing-reversal-finding", "locks-0-reversed.cpp", "LOCK_ORDER_VIOLATION",
             "lacks LOCK_ORDER_VIOLATION at the expected"),
            ("missing-guard-finding", "locks-0-unguarded.cpp", "UNGUARDED_ACCESS",
             "lacks UNGUARDED_ACCESS at the expected")):
        rejected.append(reject(name, text, header, diagnostic, proxy,
                               dict(os.environ, LOCK_TEST_KOICHIRO=str(checker), LOCK_REPORT_CHANGE=target + ":" + code)))
    return rejected


def verify_frontend_memory(command, frontend, module, work):
    wrapper = work / "frontend-valgrind"
    wrapper.write_text('''#!/bin/sh
exec valgrind --error-exitcode=99 --leak-check=full --show-leak-kinds=all \\
  --errors-for-leak-kinds=all --log-file="$LOCK_FRONTEND_LOG" "$LOCK_FRONTEND" "$@"
''')
    wrapper.chmod(0o700)
    log = work / "frontend-valgrind.log"
    env = dict(os.environ, LOCK_FRONTEND=str(frontend), LOCK_FRONTEND_LOG=str(log))
    ir = json.loads(command("emit", "-emit", "kir", "-frontend", wrapper, env=env))
    expected = ["in use at exit: 0 bytes in 0 blocks", "ERROR SUMMARY: 0 errors"]
    if ir != module or not all(text in log.read_text() for text in expected):
        raise RuntimeError("Valgrind did not establish a clean frontend invocation")
    return {"exit": 0, "memory": expected}


def verify(root, driver, checker, compiler, revision):
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    checks = contracts["load_checks"](root)
    fixture = root / "examples/koichiro-checks/native-locks"
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    inputs = {str(p.relative_to(root)): checks.digest(p) for p in
              [*sorted(fixture.iterdir()), Path(__file__).resolve(), helper, root / "scripts/verify-bootstrap.py"]}
    hashes = {key: checks.digest(path) for key, path in tools.items()}
    report = {"schemaVersion": 1, "koichiroRevision": revision, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-native-locks-") as tmp:
        work = Path(tmp)
        source, bindings = fixture / "main.kirsrc", fixture / "bindings.json"

        def command(*args, program=source, env=None):
            return checks.require_success(checks.invoke(
                [driver, *args, "-cpp-bindings", bindings, "-koichiro", checker, program], cwd=work, env=env), args[0])

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "Koichiro version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        lock = next(f["cppLocks"] for f in module["functions"] if f.get("requireKoichiro"))
        if lock != {"classes": [{"mutex": "before", "name": "read_guard"}, {"mutex": "after", "name": "write_guard"}],
                    "order": {"first": "read_guard", "second": "write_guard"},
                    "guarded": {"record": "Counter", "field": "value", "mutex": "mutex"}}:
            raise RuntimeError(f"incorrect KIR mutex contracts: {lock}")
        report["checkedContracts"] = lock
        report["frontendMemcheck"] = verify_frontend_memory(command, tools["frontend"], module, work)
        cpp = command("emit", "-executable")
        for marker in (ORDER, "/* @lock_class(read_guard) */ pthread_mutex_t before",
                       "/* @lock_class(write_guard) */ pthread_mutex_t after",
                       "/* @guarded_by(mutex) */ std::uint64_t value"):
            if cpp.count(marker) != 1:
                raise RuntimeError(f"lost or duplicated directive: {marker}")
        unit, report["scope"] = verify_generated(checks, checker, cpp, work)
        report["generatedSHA256"] = checks.digest(unit)
        report["rejections"] = rejected_programs(checks, driver, checker, fixture, work)
        source_text = source.read_text()
        variants = [
            ("guard-only", "\n".join(line for line in source_text.splitlines() if not line.startswith("// @lock_"))),
            ("order-only", "\n".join(line for line in source_text.splitlines() if not line.startswith("// @guarded_by"))),
        ]
        reference = fixture / "reference.cpp"
        checks.gate(checker, reference, [], work)
        binary = work / "reference"
        checks.require_success(checks.invoke([compiler, "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2",
                                              reference, "-o", binary], cwd=work), "handwritten C++")
        expected = checks.require_success(checks.invoke([binary], cwd=work), "reference output")
        command("check", "-cxx", compiler)
        if expected != "42\n" or command("run", "-cxx", compiler) != expected:
            raise RuntimeError("generated result differs from handwritten C++")
        for name, body in variants:
            case = work / (name + ".kirsrc")
            case.write_text(body + "\n")
            if command("run", "-cxx", compiler, program=case) != expected:
                raise RuntimeError(f"{name} changed the result")
        report["independentProfiles"] = [name for name, _ in variants]
        report["commands"] = ["emit", "check", "run"]
        report["stdout"] = expected
        memory_compiler = work / "clang-pthread"
        memory_compiler.write_text("#!/bin/sh\nexec " + shlex.quote(str(compiler)) + ' -pthread "$@"\n')
        memory_compiler.chmod(0o700)
        report["memory"] = [checks.check_program(memory_compiler, unit, [], work, mode, expected)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts["leak_sanitizer"](checks, memory_compiler, unit, work, expected))
    if (any(checks.digest(root / path) != value for path, value in inputs.items())
            or any(checks.digest(path) != hashes[name] for name, path in tools.items())):
        raise RuntimeError("verification inputs changed")
    return report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--koichiro-revision", required=True)
    parser.add_argument("--report", type=Path, required=True)
    args = parser.parse_args()
    report = verify(Path(__file__).resolve().parent.parent, args.driver.resolve(), args.koichiro.resolve(),
                    Path(shutil.which("clang++")).absolute(), args.koichiro_revision)
    args.report.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
