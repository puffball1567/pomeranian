#!/usr/bin/env python3
"""Verify independent Box copies selected by source @copy comments."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import sys
import tempfile


COPY_FLOWS = {"kir_copy_box_payload", "kir_checked_box_copy"}


def check_rejections(checks, driver, checker, source, work):
    program = source.read_text()
    cases = (
        ("scalar", "function result(): int64 {\n  // @copy\n  const value = 42\n  return value\n}\n",
         "@copy requires a Box initializer"),
        ("multiple-bindings", program.replace("let duplicate: Box<int64> = original",
                                              "let duplicate = original, other = original"),
         "@copy requires a single named Box declaration"),
        ("function-placement", "// @copy\n" + program, "@copy requires a single named Box declaration"),
        ("duplicate-annotation", program.replace("  // @copy\n", "  // @copy\n  // @copy\n", 1),
         "duplicate @copy annotation"),
        ("copy-moved-value", program.replace("let original = box(40)", "let original = box(40)\n  const moved = original"),
         "used after consume"),
        ("ordinary-move", program.replace("  // @copy\n", "", 1), "used after consume"),
    )
    spy = work / "compiler-spy"
    spy.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    spy.chmod(0o700)
    marker = work / "compiler-invoked"
    output = work / "retained.cpp"
    output.write_text("previous artifact\n")

    def reject(name, source_text, diagnostic, tool=checker, env=None):
        path = work / (name + ".kirsrc")
        path.write_text(source_text)
        for command in (("emit", "-o", output), ("run", "-cxx", spy)):
            result = checks.invoke([driver, *command, "-koichiro", tool, path], cwd=work, env=env)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr
                    or marker.exists() or output.read_text() != "previous artifact\n"):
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
tool = os.environ["COPY_KOICHIRO"]
change = os.environ["REPORT_CHANGE"]
name = "koichiro-positive.cpp" if change == "missing-leak" else "program.cpp"
if args[0] != "--format=json" or not any(a.endswith("/" + name) for a in args):
    sys.exit(subprocess.run([tool, *args]).returncode)
result = subprocess.run([tool, *args], capture_output=True)
report = json.loads(result.stdout)
if change == "missing-leak":
    report["findings"] = [f for f in report["findings"]
                          if not (f["code"] == "LEAK" and "'gate_box_copy'" in f["message"])]
else:
    flows = report["coverage"]["flows"]
    item = next(f for f in flows if f["entry"] == "kir_copy_box_payload")
    if change == "missing-flow":
        flows.remove(item)
    elif change == "unverified-flow":
        item["verified"] = False
print(json.dumps(report))
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for change, diagnostic in (
            ("missing-leak", "did not detect LEAK (gate_box_copy)"),
            ("missing-flow", "omitted a verified @copy flow for kir_copy_box_payload"),
            ("unverified-flow", "unverified @copy flow for kir_copy_box_payload")):
        env = dict(os.environ, COPY_KOICHIRO=str(checker), REPORT_CHANGE=change)
        rejected.append(reject(change, program, diagnostic, proxy, env))
    return rejected


def copy_types(statements):
    for value in statements:
        if not isinstance(value, dict):
            continue
        if value.get("koichiroCopy"):
            yield value["type"]
        for key in ("body", "then", "else", "cases"):
            yield from copy_types(value.get(key, []))


def verify(root, driver, checker, compiler):
    sys.dont_write_bytecode = True
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    checks = contracts["load_checks"](root)
    source = root / "examples/koichiro-checks/copy.kirsrc"
    reference = source.with_name("copy-reference.cpp")
    paths = (Path(__file__).resolve(), source, reference, helper, root / "scripts/verify-bootstrap.py")
    inputs = {str(p.relative_to(root)): checks.digest(p) for p in paths}
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-copy-") as tmp:
        work = Path(tmp)

        def command(*args):
            return checks.require_success(checks.invoke([driver, *args, "-koichiro", checker, source], cwd=work),
                                          " ".join(args[:2]))

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        copied = sorted(typ for f in module["functions"] for typ in copy_types(f["body"]))
        if copied != ["owned:i64", "owned:i64", "owned:string"]:
            raise RuntimeError(f"KIR lost a checked Box copy: {copied}")
        report["kirCopyTypes"] = copied
        cpp = command("emit", "-executable")
        if cpp.count("// @copy kir_box_copy") != 1 or cpp.count(".kir_checked_box_copy();") != 3:
            raise RuntimeError("expected one verified copier and three separate call sites")
        unit = work / "generated.cpp"
        unit.write_text(cpp)
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)
        data = checks.require_success(checks.invoke([checker, "--format=json", unit, "--", "-std=c++20"], cwd=work),
                                      "Koichiro flow report")
        flows = [f for f in json.loads(data)["coverage"]["flows"] if f["entry"] in COPY_FLOWS]
        if {f["entry"] for f in flows} != COPY_FLOWS or any(not f["verified"] or f["blockers"] for f in flows):
            raise RuntimeError(f"Koichiro did not verify both copy helpers: {flows}")
        report["copyFlows"] = flows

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
