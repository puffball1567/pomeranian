#!/usr/bin/env python3
"""Verify the named Box allocator and its matching automatic release."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import sys
import tempfile


MARKER = "// @allocator kir_box_family { alloc: kir_box_family_allocate, free: delete }"


def check_rejections(checks, driver, checker, source, work):
    program = source.read_text()
    cases = (
        ("unowned-scalar", "function result(): int64 {\n  // @allocator\n  const count = 42\n  return count\n}\n",
         "@allocator requires a declaration initialized with box(...)"),
        ("existing-owner", program.replace("let count = box(0)", "let count = text"),
         "@allocator requires a declaration initialized with box(...)"),
        ("bad-placement", program.replace("  count = box(21)", "  // @allocator\n  count = box(21)"),
         "@allocator requires a single named declaration initialized with box(...)"),
        ("duplicate", program.replace("// @allocator", "// @allocator\n  // @allocator", 1), "duplicate @allocator annotation"),
        ("conflicting-metadata", program.replace("// @mem", "// @mem\n  // @allocator"),
         "@allocator requires a single named declaration initialized with box(...)"),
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
tool = os.environ["ALLOCATOR_KOICHIRO"]
change = os.environ["REPORT_CHANGE"]
pair = change in ("missing-deallocator-finding", "wrong-deallocator-site")
if pair:
    intercept = args[0] == "--format=json" and any(a.endswith("/koichiro-box-allocator.cpp") for a in args)
else:
    intercept = args[0] == "--emit-contracts"
if not intercept:
    sys.exit(subprocess.run([tool, *args]).returncode)
result = subprocess.run([tool, *args], capture_output=True)
report = json.loads(result.stdout)
if pair:
    item = next(f for f in report["findings"] if f["code"] == "WRONG_DEALLOCATOR")
    if change == "missing-deallocator-finding":
        report["findings"].remove(item)
    else:
        item["message"] = item["message"].replace("kir_koichiro_mismatched_payload", "kir_koichiro_matching_payload")
else:
    resource = next(r for r in report["resources"] if r["name"] == "kir_box_family")
    if change == "missing-family":
        report["resources"].remove(resource)
    elif change == "wrong-release":
        resource["free"] = ["free"]
print(json.dumps(report))
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for change, diagnostic in (
            ("missing-family", "Koichiro omitted the generated Box allocator family"),
            ("wrong-release", "Koichiro reported a different generated Box allocator family"),
            ("missing-deallocator-finding", "Koichiro did not identify the mismatched Box deallocator"),
            ("wrong-deallocator-site", "unexpected Koichiro Box allocator control finding WRONG_DEALLOCATOR")):
        env = dict(os.environ, ALLOCATOR_KOICHIRO=str(checker), REPORT_CHANGE=change)
        rejected.append(reject(change, program, diagnostic, proxy, env))
    return rejected


def check_release_pair(checks, checker, cpp, work):
    unit = work / "release-control.cpp"
    control = """
#include <cstdlib>
void verify_allocator_release() noexcept {
  int* correctly_released = kir_box_family_allocate(41);
  delete correctly_released;
  int* wrongly_released = kir_box_family_allocate(42);
  std::free(wrongly_released);
}
// @koichiro
// @spatial
// @initcheck
"""
    unit.write_text(cpp + control)
    result = checks.invoke([checker, "--format=json", unit, "--", "-std=c++20"], cwd=work)
    findings = json.loads(result.stdout)["findings"]
    if result.returncode != 1 or len(findings) != 1 or findings[0]["code"] != "WRONG_DEALLOCATOR" or "'wrongly_released'" not in findings[0]["message"]:
        raise RuntimeError(f"Koichiro did not distinguish the release pair: {findings}")
    return {"matchingReleaseAccepted": True, "wrongReleaseDiagnostic": findings[0]["code"]}


def verify(root, driver, checker, compiler):
    sys.dont_write_bytecode = True
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    checks = contracts["load_checks"](root)
    source = root / "examples/koichiro-checks/allocator.kirsrc"
    reference = source.with_name("allocator-reference.cpp")
    paths = (Path(__file__).resolve(), source, reference, helper, root / "scripts/verify-bootstrap.py")
    inputs = {str(p.relative_to(root)): checks.digest(p) for p in paths}
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-allocator-") as tmp:
        work = Path(tmp)

        def command(*args, program=source):
            return checks.require_success(checks.invoke([driver, *args, "-koichiro", checker, program], cwd=work),
                                          " ".join(args[:2]))

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        result, = [f for f in module["functions"] if f["name"] == "result"]
        marked = [stmt for stmt in result["body"] if stmt.get("koichiroAllocator")]
        if len(marked) != 2 or sum(bool(s.get("koichiroMem")) for s in result["body"]) != 1:
            raise RuntimeError("missing typed allocation annotations in KIR")
        cpp = command("emit", "-executable")
        if cpp.count(MARKER) != 1 or cpp.count("::kir_checked_box_family(") != 2 or cpp.count("::kir_checked_box_allocate(") != 1:
            raise RuntimeError("the marked initializers did not use their specified allocation path")
        unit = work / "generated.cpp"
        unit.write_text(cpp)
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)
        data = checks.require_success(checks.invoke([checker, "--emit-contracts", unit, "--", "-std=c++20"], cwd=work),
                                       "allocator family report")
        family, = [r for r in json.loads(data)["resources"] if r["name"] == "kir_box_family"]
        if (family["alloc"] != ["kir_box_family_allocate"] or family["free"] != ["delete"] or family["realloc"]
                or cpp.splitlines()[family["declLine"] - 1] != MARKER):
            raise RuntimeError(f"invalid allocator family report: {family}")
        report["family"] = family
        report["releaseControl"] = check_release_pair(checks, checker, cpp, work)

        native = work / "reference"
        checks.require_success(checks.invoke([compiler, "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2",
                                              reference, "-o", native], cwd=work), "handwritten C++ build")
        out = checks.require_success(checks.invoke([native], cwd=work), "handwritten C++ output")
        if out != "42\n" or command("run", "-cxx", compiler) != out or command("check", "-cxx", compiler):
            raise RuntimeError("generated output differs from the handwritten C++ reference")
        report["stdout"] = out
        report["memory"] = [checks.check_program(compiler, unit, [], work, mode, out)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts["leak_sanitizer"](checks, compiler, unit, work, out))
        report["frontendMemory"] = contracts["frontend_memcheck"](checks, tools["frontend"], source, work)

        plain = work / "plain.kirsrc"
        plain.write_text(source.read_text().replace("  // @allocator\n", ""))
        baseline = work / "baseline.cpp"
        baseline.write_text(command("emit", "-executable", program=plain))
        checks.gate(checker, baseline, [], work)
        report["unmarkedMemory"] = checks.check_program(compiler, baseline, [], work, "valgrind-O2", out)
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
