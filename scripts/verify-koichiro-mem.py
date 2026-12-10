#!/usr/bin/env python3
"""Verify that a marked Box allocation remains owned and is checked by Koichiro."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import sys
import tempfile


PAYLOAD = "kir_box_allocated_payload"
ALLOCATION = f"// @mem kir_box_allocation {{ free: delete, owner: {PAYLOAD} }}"
FLOWS = {"kir_allocate_box_payload", "kir_checked_box_allocate"}


def check_rejections(checks, driver, checker, source, work):
    program = source.read_text()
    cases = (
        ("scalar", "function result(): int64 {\n // @mem\n const value = 42\n return value\n}\n",
         "@mem requires a declaration initialized with box(...)"),
        ("existing-owner", program.replace(
            '    // @mem\n    const count: Box<int64> = box(1)',
            '    const original = box(1)\n    // @mem\n    const count = original', 1),
         "@mem requires a declaration initialized with box(...)"),
        ("assignment", program.replace('    message = box', '    // @mem\n    message = box'),
         "@mem requires a single named declaration initialized with box(...)"),
        ("function-placement", "// @mem\n" + program,
         "@mem requires a single named declaration initialized with box(...)"),
        ("duplicate", program.replace('// @mem', '// @mem\n    // @mem', 1), "duplicate @mem annotation"),
        ("conflicting-annotation", program.replace('// @copy', '// @copy\n    // @mem'),
         "@mem requires a single named declaration initialized with box(...)"),
    )
    spy = work / "compiler-spy"
    spy.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    spy.chmod(0o700)
    output = work / "retained.cpp"
    output.write_text("previous artifact\n")

    def reject(name, body, diagnostic, tool=checker, env=None):
        path = work / (name + ".kirsrc")
        path.write_text(body)
        for command in (("emit", "-o", output), ("run", "-cxx", spy)):
            result = checks.invoke([driver, *command, "-koichiro", tool, path], cwd=work, env=env)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr
                    or (work / "compiler-invoked").exists() or output.read_text() != "previous artifact\n"):
                raise RuntimeError(f"{name} did not reject during {command[0]}: {result.stderr}")
        return {"case": name, "diagnostic": diagnostic}

    rejected = [reject(*case) for case in cases]
    proxy = work / "checker-proxy"
    proxy.write_text("""#!/usr/bin/env python3
import json
import os
import subprocess
import sys

args = sys.argv[1:]
tool = os.environ["MEM_KOICHIRO"]
change = os.environ["REPORT_CHANGE"]
name = "koichiro-positive.cpp" if change == "missing-leak-finding" else "program.cpp"
if args[0] != "--format=json" or not any(a.endswith("/" + name) for a in args):
    sys.exit(subprocess.run([tool, *args]).returncode)
result = subprocess.run([tool, *args], capture_output=True)
report = json.loads(result.stdout)
if change == "missing-leak-finding":
    report["findings"] = [f for f in report["findings"]
                          if not (f["code"] == "LEAK" and "'gate_box_allocation'" in f["message"])]
else:
    report["coverage"]["flows"] = [f for f in report["coverage"]["flows"]
                                    if f["entry"] != "kir_allocate_box_payload"]
print(json.dumps(report))
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for change, diagnostic in (
            ("missing-leak-finding", "did not detect LEAK (gate_box_allocation)"),
            ("missing-allocation-flow", "omitted a verified @mem flow for kir_allocate_box_payload")):
        env = dict(os.environ, MEM_KOICHIRO=str(checker), REPORT_CHANGE=change)
        rejected.append(reject(change, program, diagnostic, proxy, env))
    return rejected


def verify(root, driver, checker, compiler):
    sys.dont_write_bytecode = True
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    checks = contracts["load_checks"](root)
    source = root / "examples/koichiro-checks/mem.kirsrc"
    reference = source.with_name("mem-reference.cpp")
    paths = (Path(__file__).resolve(), source, reference, helper, root / "scripts/verify-bootstrap.py")
    inputs = {str(p.relative_to(root)): checks.digest(p) for p in paths}
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-mem-") as tmp:
        work = Path(tmp)

        def command(*args, program=source):
            return checks.require_success(checks.invoke([driver, *args, "-koichiro", checker, program], cwd=work),
                                          " ".join(args[:2]))

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        marker_count = command("emit", "-emit", "kir").count('"koichiroMem": true')
        if marker_count != 2:
            raise RuntimeError(f"KIR should preserve both marked declarations: {marker_count}")
        report["markedDeclarations"] = marker_count
        cpp = command("emit", "-executable")
        if cpp.count(ALLOCATION) != 1 or cpp.count("::kir_checked_box_allocate(") != marker_count:
            raise RuntimeError("marked initializers did not reach the declared allocation")
        unit = work / "generated.cpp"
        unit.write_text(cpp)
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)
        data = checks.require_success(checks.invoke([checker, "--format=json", unit, "--", "-std=c++20"], cwd=work),
                                      "Koichiro flow report")
        flows = [f for f in json.loads(data)["coverage"]["flows"] if f["entry"] in FLOWS]
        if {f["entry"] for f in flows} != FLOWS or any(not f["verified"] or f["blockers"] for f in flows):
            raise RuntimeError(f"Koichiro did not verify the allocation path: {flows}")
        report["allocationFlows"] = flows

        control = work / "allocation-control.cpp"
        original = f"T* {PAYLOAD} = new (std::nothrow) T(std::move(value));\n    return {PAYLOAD};"
        if cpp.count(original) != 1:
            raise RuntimeError("fixture does not contain the expected allocation")
        control.write_text(cpp.replace(original, original.replace(f"return {PAYLOAD};", "return nullptr;")))
        result = checks.invoke([checker, "--format=json", control, "--", "-std=c++20"], cwd=work)
        findings = json.loads(result.stdout)["findings"]
        if result.returncode != 1 or not any(f["code"] == "LEAK" and "'kir_box_allocation'" in f["message"] for f in findings):
            raise RuntimeError(f"Koichiro missed the abandoned generated allocation: {findings}")
        report["generatedAllocationRejection"] = "LEAK"

        control.write_text(cpp.replace(ALLOCATION, ""))
        result = checks.invoke([checker, "--format=json", control, "--", "-std=c++20"], cwd=work)
        findings = json.loads(result.stdout)["findings"]
        if result.returncode != 1 or not any(f["code"] == "UNKNOWN_RESOURCE" for f in findings):
            raise RuntimeError(f"Koichiro accepted a generated allocation without resource metadata: {findings}")
        report["undeclaredAllocationRejection"] = "UNKNOWN_RESOURCE"

        native = work / "reference"
        checks.require_success(checks.invoke([compiler, "-std=c++20", "-Wall", "-Wextra", "-Werror",
                                              "-O2", reference, "-o", native], cwd=work), "handwritten C++ build")
        out = checks.require_success(checks.invoke([native], cwd=work), "handwritten C++ output")
        if out != "42\n" or command("run", "-cxx", compiler) != out or command("check", "-cxx", compiler):
            raise RuntimeError("generated program differs from the handwritten reference")
        report["stdout"] = out
        report["memory"] = [checks.check_program(compiler, unit, [], work, mode, out)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts["leak_sanitizer"](checks, compiler, unit, work, out))
        report["frontendMemory"] = contracts["frontend_memcheck"](checks, tools["frontend"], source, work)

        baseline = work / "baseline.kirsrc"
        baseline.write_text("\n".join(line for line in source.read_text().splitlines()
                                       if line.strip() != "// @mem") + "\n")
        baseline_cpp = work / "baseline.cpp"
        baseline_cpp.write_text(command("emit", "-executable", program=baseline))
        checks.gate(checker, baseline_cpp, [], work)
        baseline_memory = checks.check_program(compiler, baseline_cpp, [], work, "valgrind-O2", out)
        marked_memory = next(result for result in report["memory"] if result["mode"] == "valgrind-O2")
        if baseline_memory["memory"] != marked_memory["memory"]:
            raise RuntimeError("marking this allocation changed the optimized heap profile")
        report["unmarkedMemory"] = baseline_memory
        report["rejections"] = check_rejections(checks, driver, checker, source, work)
    if (any(checks.digest(root / path) != digest for path, digest in inputs.items())
            or any(checks.digest(path) != hashes[name] for name, path in tools.items())):
        raise RuntimeError("verification inputs or binaries changed")
    return report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    args = parser.parse_args()
    root = Path(__file__).resolve().parent.parent
    data = verify(root, args.driver.resolve(), args.koichiro.resolve(), Path(shutil.which("clang++")).absolute())
    args.report.write_text(json.dumps(data, indent=2) + "\n")


if __name__ == "__main__":
    main()
