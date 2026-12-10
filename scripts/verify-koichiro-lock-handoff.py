#!/usr/bin/env python3
"""Check native mutex hand-off contracts and positive program behavior."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shlex
import shutil
import tempfile


MARKERS = ("/* @acquires(target->mutex) */ inline void enter_counter",
           "/* @requires_lock(reader->mutex) */ inline std::uint64_t read_counter",
           "/* @releases(owner->mutex) */ inline void leave_counter")
ACQUIRE = "  enter_counter(handle);\n"
RELEASE = "  leave_counter(handle);\n"


def report_generated(checks, checker, unit, cpp, work):
    result = checks.invoke([checker, "--format=json", unit, "--", "-std=c++20", "-pthread"], cwd=work)
    report = json.loads(checks.require_success(result, "generated lock hand-off"))
    if report["version"] != 1 or report["tool"] != "koichiro":
        raise RuntimeError("unexpected Koichiro report envelope")
    (scope,) = report["scope"]
    axes = ["ownership", "bounds", "initialisation", "locks"]
    if scope["file"] != str(unit) or scope["functions"] <= 0:
        raise RuntimeError("unexpected Koichiro translation unit")
    for axis in axes:
        if scope["axes"][axis] != {"mode": "file", "checked": scope["functions"], "unchecked": []}:
            raise RuntimeError(f"incomplete {axis} coverage")
    line = cpp[:cpp.index(MARKERS[1])].count("\n") + 1
    message = ("advisory: callers must already hold 'reader->mutex' when calling this. "
               "Reviewer: verify every call site holds it.")
    if report["findings"] != [{"file": str(unit), "line": line, "code": "REQUIRES_LOCK",
                               "severity": "advisory", "message": message}]:
        raise RuntimeError(f"incorrect precondition evidence: {report['findings']}")
    coverage = report["coverage"]
    modeled = coverage["memoryFunctions"]
    if (modeled < 1 or coverage["verified"] != modeled or coverage["red"] or coverage["unsafeVouches"]
            or coverage["trustedFrontier"]
            or not any(flow["entry"] == "sum_counter" and flow["verified"] and not flow["blockers"]
                       for flow in coverage["flows"])):
        raise RuntimeError("Koichiro did not verify the adapter memory flow")
    return {"axes": axes, "functions": scope["functions"], "modeled": modeled,
            "verified": coverage["verified"], "preconditionAdvisoryLine": line}


def rejected_programs(checks, driver, checker, fixture, work):
    catalog = work / "bindings.json"
    shutil.copyfile(fixture / catalog.name, catalog)
    program = (fixture / "main.kirsrc").read_text()
    header = (fixture / "adapter.hpp").read_text()
    adapter = work / "adapter.hpp"
    artifact = work / "retained.cpp"
    artifact.write_text("previous artifact\n")
    spy = work / "compiler-spy"
    spy.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    spy.chmod(0o700)

    def reject(name, source, native, diagnostic, tool=checker, env=None):
        path = work / (name + ".kirsrc")
        path.write_text(source)
        adapter.write_text(native)
        for command in (("emit", "-o", artifact), ("run", "-cxx", spy)):
            result = checks.invoke([driver, *command, "-cpp-bindings", catalog, "-koichiro", tool, path],
                                   cwd=work, env=env)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr
                    or (work / "compiler-invoked").exists() or artifact.read_text() != "previous artifact\n"):
                raise RuntimeError(f"{name} did not reject {command[0]} before compilation: {result.stderr}")
        return {"case": name, "diagnostic": diagnostic, "commands": ["emit", "run"]}

    cases = [
        ("incomplete", program.replace("// @releases(leave_counter: owner->mutex)\n", ""),
         header, "lock hand-off requires @acquires, @requires_lock and @releases"),
        ("wrong-member", program.replace("reader->mutex", "reader->other"), header, "on the same mutex field"),
        ("wrong-parameter", program.replace("reader->mutex", "wrong->mutex"), header,
         "requires one CounterState pointer parameter named wrong"),
        ("mutable-pointer", program, header.replace("* const handle", "* handle"),
         "requires one const native pointer"),
        ("global-storage", program, header.replace("inline void enter_counter", "std::uint64_t global;\ninline void enter_counter"),
         "contain only inline function definitions"),
        ("early-return-before-acquire", program,
         header.replace("  pthread_mutex_lock", "  if (target->value == 0) return;\n  pthread_mutex_lock"),
         "LOCK_NOT_ACQUIRED"),
        ("early-return-before-release", program,
         header.replace("  pthread_mutex_unlock", "  if (owner->value == 0) return;\n  pthread_mutex_unlock"),
         "LOCK_LEAKED"),
        ("unheld-call", program, header.replace(ACQUIRE, "").replace(RELEASE, "").replace(
            "  pthread_mutex_destroy", ACQUIRE + RELEASE + "  pthread_mutex_destroy"), "REQUIRED_LOCK_NOT_HELD"),
    ]
    rejected = [reject(*case) for case in cases]
    proxy = work / "checker-proxy"
    proxy.write_text("""#!/usr/bin/env python3
import json, os, subprocess, sys

args = sys.argv[1:]
result = subprocess.run([os.environ["HANDOFF_KOICHIRO"], *args], capture_output=True)
target, code = os.environ["HANDOFF_REPORT_CHANGE"].split(":")
if args[0] == "--format=json" and any(arg.endswith("/" + target) for arg in args):
    report = json.loads(result.stdout)
    report["findings"] = [f for f in report["findings"] if f["code"] != code]
    print(json.dumps(report))
else:
    sys.stdout.buffer.write(result.stdout)
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for name, target, finding, diagnostic in (
            ("missing-precondition-advisory", "program.cpp", "REQUIRES_LOCK", "Koichiro omitted 1 REQUIRES_LOCK advisories"),
            ("missing-acquire-control", "handoff-0-acquires.cpp", "LOCK_NOT_ACQUIRED", "lacks LOCK_NOT_ACQUIRED"),
            ("missing-release-control", "handoff-0-releases.cpp", "LOCK_LEAKED", "lacks LOCK_LEAKED"),
            ("missing-call-control", "handoff-0-requires-lock.cpp", "REQUIRED_LOCK_NOT_HELD", "lacks REQUIRED_LOCK_NOT_HELD")):
        env = dict(os.environ, HANDOFF_KOICHIRO=str(checker), HANDOFF_REPORT_CHANGE=target + ":" + finding)
        rejected.append(reject(name, program, header, diagnostic, proxy, env))
    return rejected


def verify(root, driver, checker, compiler, revision):
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    locks = root / "scripts/verify-koichiro-native-locks.py"
    frontend_memcheck = runpy.run_path(str(locks))["verify_frontend_memory"]
    checks = contracts["load_checks"](root)
    fixture = root / "examples/koichiro-checks/lock-handoff"
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    inputs = {str(p.relative_to(root)): checks.digest(p) for p in
              [*sorted(fixture.iterdir()), Path(__file__).resolve(), locks, helper, root / "scripts/verify-bootstrap.py"]}
    hashes = {key: checks.digest(path) for key, path in tools.items()}
    report = {"schemaVersion": 1, "koichiroRevision": revision, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-lock-handoff-") as tmp:
        work = Path(tmp)
        source, bindings, reference = (fixture / f for f in ("main.kirsrc", "bindings.json", "reference.cpp"))

        def command(*args, env=None):
            return checks.require_success(checks.invoke(
                [driver, *args, "-cpp-bindings", bindings, "-koichiro", checker, source], cwd=work, env=env), args[0])

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "Koichiro version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        imports = {f["name"]: f["cppLocks"]["handoff"] for f in module["functions"] if f.get("requireKoichiro")}
        handoff = {"acquires": {"helper": "enter_counter", "lock": "target->mutex"},
                   "requires_lock": {"helper": "read_counter", "lock": "reader->mutex"},
                   "releases": {"helper": "leave_counter", "lock": "owner->mutex"}}
        if imports != {"Empty": handoff, "Sum": handoff}:
            raise RuntimeError(f"incorrect KIR hand-off contracts: {imports}")
        report["checkedImports"] = sorted(imports)
        report["handoff"] = handoff
        report["frontendMemcheck"] = frontend_memcheck(command, tools["frontend"], module, work)
        cpp = command("emit", "-executable")
        for marker in MARKERS:
            if cpp.count(marker) != 1:
                raise RuntimeError(f"expected one annotated helper: {marker}")
        unit = work / "generated.cpp"
        unit.write_text(cpp)
        report["generatedSHA256"] = checks.digest(unit)
        report["scope"] = report_generated(checks, checker, unit, cpp, work)
        report["rejections"] = rejected_programs(checks, driver, checker, fixture, work)
        checks.gate(checker, reference, [], work)
        native = work / "reference"
        checks.require_success(checks.invoke([compiler, "-std=c++20", "-Wall", "-Wextra", "-Werror",
                                              "-O2", reference, "-o", native], cwd=work), "handwritten C++")
        expected = checks.require_success(checks.invoke([native], cwd=work), "reference output")
        command("check", "-cxx", compiler)
        if expected != "42\n" or command("run", "-cxx", compiler) != expected:
            raise RuntimeError("generated result differs from handwritten C++")
        report["commands"] = ["emit", "check", "run"]
        report["stdout"] = expected
        wrapped = work / "clang-pthread"
        wrapped.write_text("#!/bin/sh\nexec " + shlex.quote(str(compiler)) + ' -pthread "$@"\n')
        wrapped.chmod(0o700)
        report["memory"] = [checks.check_program(wrapped, unit, [], work, mode, expected)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts["leak_sanitizer"](checks, wrapped, unit, work, expected))
    if (any(checks.digest(root / path) != value for path, value in inputs.items())
            or any(checks.digest(path) != hashes[name] for name, path in tools.items())):
        raise RuntimeError("verification inputs changed")
    return report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", required=True, type=Path)
    parser.add_argument("--koichiro", required=True, type=Path)
    parser.add_argument("--koichiro-revision", required=True)
    parser.add_argument("--report", required=True, type=Path)
    args = parser.parse_args()
    report = verify(Path(__file__).resolve().parent.parent, args.driver.resolve(), args.koichiro.resolve(),
                    Path(shutil.which("clang++")).absolute(), args.koichiro_revision)
    args.report.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
