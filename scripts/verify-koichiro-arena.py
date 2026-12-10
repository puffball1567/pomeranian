#!/usr/bin/env python3
"""Verify both numeric-array arena construction modes before native compilation."""
import argparse
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import tempfile


def rejections(checks, driver, checker, program, work):
    target = "Koichiro arena annotations require one numeric Array literal declaration"
    cases = (
        ("function", "// @arena\n" + program, target),
        ("scalar", program.replace("const empty: Array<uint16> = []", "const empty = 1"), target),
        ("boolean", program.replace("const empty: Array<uint16> = []", "const empty: Array<boolean> = []"), target),
        ("nonliteral", program.replace("const empty: Array<uint16> = []", "const empty = first"), target),
        ("duplicate-allocator", program.replace("// @arena_alloc", "// @arena_alloc\n  // @arena_alloc", 1),
         "duplicate @arena_alloc"),
    )
    compiler = work / "compiler-spy"
    compiler.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    compiler.chmod(0o700)
    artifact = work / "retained.cpp"
    artifact.write_text("previous artifact\n")

    def reject(name, text, diagnostic, tool=checker, env=None):
        path = work / (name + ".kirsrc")
        path.write_text(text)
        for command in (("emit", "-o", artifact), ("run", "-cxx", compiler)):
            result = checks.invoke([driver, *command, "-koichiro", tool, path], cwd=work, env=env)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr
                    or (work / "compiler-invoked").exists() or artifact.read_text() != "previous artifact\n"):
                raise RuntimeError(f"{name} did not stop {command[0]} before compilation: {result.stderr}")
        return {"case": name, "diagnostic": diagnostic}

    rejected = [reject(*case) for case in cases]
    proxy = work / "checker-proxy"
    proxy.write_text("""#!/usr/bin/env python3
import json
import os
import subprocess
import sys

args = sys.argv[1:]
tool = os.environ["ARENA_KOICHIRO"]
case = os.environ["REPORT_CHANGE"]
target = "koichiro-arena-expired.cpp" if case == "wrong-borrow-line" else "program.cpp"
if args[0] != "--format=json" or not any(a.endswith("/" + target) for a in args):
    sys.exit(subprocess.run([tool, *args]).returncode)
result = subprocess.run([tool, *args], capture_output=True)
report = json.loads(result.stdout)
if case == "wrong-borrow-line":
    next(f for f in report["findings"] if f["code"] == "BORROW_OUTLIVES_OWNER")["line"] += 1
else:
    next(f for f in report["coverage"]["flows"] if f["entry"].startswith("kir_build_borrowed_array_region_"))["verified"] = False
print(json.dumps(report))
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for case, diagnostic in (
            ("wrong-borrow-line", "Koichiro omitted 1 expired arena findings"),
            ("unverified-builder", "Koichiro reports an unverified @arena flow")):
        env = dict(os.environ, ARENA_KOICHIRO=str(checker), REPORT_CHANGE=case)
        rejected.append(reject(case, program, diagnostic, proxy, env))
    return rejected


def check_controls(checks, checker, cpp, work):
    lines = cpp.splitlines()
    unreleased, expired = lines.copy(), lines.copy()
    builders, allocations, slots = [], [], []
    for i, line in enumerate(lines):
        match = re.match(r"^static std::vector<.+> (kir_build_(?:borrowed_)?array_region_(\w+))\(", line)
        if not match:
            continue
        name, typ = match.groups()
        builders.append(name)
        allocations.append(i + 3)
        slots.append(i + 6)
        unreleased[i + 8] = expired[i + 8] = "  (void)region;"
        expired[i + 5] = f"    kir_end_array_region_{typ}(region); *slot = value;"
    if len(builders) != 4:
        raise RuntimeError(f"expected four concrete construction paths: {builders}")
    results = {}
    for diagnostic, body, expected in (("LEAK", unreleased, allocations), ("BORROW_OUTLIVES_OWNER", expired, slots)):
        path = work / (diagnostic + ".cpp")
        path.write_text("\n".join(body) + "\n")
        output = checks.invoke([checker, "--format=json", path, "--", "-std=c++20"], cwd=work)
        findings = [f for f in json.loads(output.stdout)["findings"] if f["code"] == diagnostic]
        if output.returncode != 1 or any(line not in {f["line"] for f in findings} for line in expected):
            raise RuntimeError(f"the checker did not reject every altered arena path: {findings}")
        results[diagnostic] = expected
    return builders, results


def verify(root, driver, checker, compiler, revision):
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    checks = contracts["load_checks"](root)
    source = root / "examples/koichiro-checks/arena.kirsrc"
    reference = source.with_name("arena-reference.cpp")
    inputs = (Path(__file__).resolve(), source, reference, helper, root / "scripts/verify-bootstrap.py")
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": {str(p.relative_to(root)): checks.digest(p) for p in inputs},
              "toolSHA256": hashes, "koichiroRevision": revision}
    with tempfile.TemporaryDirectory(prefix="pomec-numeric-arena-") as tmp:
        work = Path(tmp)

        def command(*args, program=source):
            return checks.require_success(checks.invoke([driver, *args, "-koichiro", checker, program], cwd=work),
                                          " ".join(args[:2]))

        def inspect(flag, unit):
            return json.loads(checks.require_success(
                checks.invoke([checker, flag, unit, "--", "-std=c++20"], cwd=work), flag))

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        ir = json.loads(command("emit", "-emit", "kir"))
        body = next(f["body"] for f in ir["functions"] if f["name"] == "result")
        actual = [(s.get("koichiroArena", False), s.get("koichiroArenaAlloc", False)) for s in body
                  if s.get("koichiroArena") or s.get("koichiroArenaAlloc")]
        if actual != [(True, False), (False, True), (True, True), (True, False)]:
            raise RuntimeError(f"KIR lost an arena mode: {actual}")
        report["markedLiterals"] = len(actual)
        cpp = command("emit", "-executable")
        unit = work / "generated.cpp"
        unit.write_text(cpp)
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)
        report["families"] = [r for r in inspect("--emit-contracts", unit)["resources"]
                              if r["name"].startswith("kir_array_region_")]
        if sorted(r["name"] for r in report["families"]) != ["kir_array_region_f64", "kir_array_region_i64", "kir_array_region_u16"]:
            raise RuntimeError("Koichiro did not recognize the three arena families")
        builders, report["staticControls"] = check_controls(checks, checker, cpp, work)
        report["builderFlows"] = [f for f in inspect("--format=json", unit)["coverage"]["flows"] if f["entry"] in builders]
        if len(report["builderFlows"]) != 4 or any(not f["verified"] or f["blockers"] for f in report["builderFlows"]):
            raise RuntimeError("Koichiro did not verify every arena construction path")

        native = work / "reference"
        checks.require_success(checks.invoke([compiler, "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2",
                                              reference, "-o", native], cwd=work), "handwritten C++ build")
        out = checks.require_success(checks.invoke([native], cwd=work), "handwritten C++ output")
        if out != "42\n" or command("run", "-cxx", compiler) != out or command("check", "-cxx", compiler):
            raise RuntimeError("generated C++ differs from handwritten C++")
        report["stdout"] = out
        report["memory"] = [checks.check_program(compiler, unit, [], work, mode, out)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts["leak_sanitizer"](checks, compiler, unit, work, out))
        report["frontendMemory"] = contracts["frontend_memcheck"](checks, tools["frontend"], source, work)
        plain = work / "plain.kirsrc"
        plain.write_text(re.sub(r"// @arena(?:_alloc)?", "// ordinary Array literal", source.read_text()))
        baseline = work / "plain.cpp"
        baseline.write_text(command("emit", "-executable", program=plain))
        checks.gate(checker, baseline, [], work)
        report["ordinaryArrayMemory"] = checks.check_program(compiler, baseline, [], work, "valgrind-O2", out)
        report["rejections"] = rejections(checks, driver, checker, source.read_text(), work)
    if (any(checks.digest(root / path) != digest for path, digest in report["sourceFiles"].items())
            or any(checks.digest(path) != hashes[name] for name, path in tools.items())):
        raise RuntimeError("verification inputs or binaries changed")
    return report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--koichiro-revision", required=True)
    parser.add_argument("--report", type=Path, required=True)
    args = parser.parse_args()
    root = Path(__file__).resolve().parent.parent
    data = verify(root, args.driver.resolve(), args.koichiro.resolve(),
                  Path(shutil.which("clang++")).absolute(), args.koichiro_revision)
    args.report.write_text(json.dumps(data, indent=2) + "\n")


if __name__ == "__main__":
    main()
