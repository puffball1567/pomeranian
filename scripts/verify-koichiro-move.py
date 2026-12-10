#!/usr/bin/env python3
"""Verify explicit checked moves between Box bindings."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import sys
import tempfile


def check_rejections(checks, driver, checker, source, work):
    program = source.read_text()
    cases = (
        ("scalar", "function result(): int64 {\n  const a = 42\n  // @move\n  const b = a\n  return b\n}\n",
         "@move requires a matching Box variable"),
        ("temporary", program.replace("const saved = owner", "const saved = box(40)"),
         "@move requires a matching Box variable"),
        ("self-move", program.replace("destination = saved", "destination = destination"),
         "@move requires a matching Box variable"),
        ("reuse-source", program.replace("boxRead(destination) + 2", "boxRead(destination) + boxRead(owner)"),
         "used after consume"),
        ("multiple-bindings", program.replace("const saved = owner", "const saved = owner, other = owner"),
         "@move requires a single named Box declaration or simple assignment"),
        ("duplicate", program.replace("  // @move\n", "  // @move\n  // @move\n", 1),
         "duplicate @move annotation"),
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
tool = os.environ["MOVE_KOICHIRO"]
if args[0] != "--format=json" or not any(a.endswith("/koichiro-positive.cpp") for a in args):
    sys.exit(subprocess.run([tool, *args]).returncode)
result = subprocess.run([tool, *args], capture_output=True)
report = json.loads(result.stdout)
code = os.environ["HIDE_CODE"]
subject = "'" + os.environ["HIDE_SUBJECT"] + "'"
report["findings"] = [f for f in report["findings"]
                      if not (f["code"] == code and subject in f["message"])]
print(json.dumps(report))
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for name, code, subject in (
            ("missing-line-directive", "DOUBLE_MOVE", "gateMovedPointer"),
            ("missing-cpp-move-model", "USE_AFTER_MOVE", "gateMovedBox")):
        env = dict(os.environ, MOVE_KOICHIRO=str(checker), HIDE_CODE=code, HIDE_SUBJECT=subject)
        rejected.append(reject(name, program, f"did not detect {code} ({subject})", proxy, env))
    return rejected


def check_native_rejections(checks, checker, cpp, work):
    lines = cpp.splitlines(keepends=True)
    rejected = []
    for index, line in enumerate(lines):
        marker = re.search(r"std::move\((\w+)\); // @move$", line)
        if not marker:
            continue
        operand = marker.group(1)
        control = work / f"native-move-{index + 1}.cpp"
        control.write_text("".join(lines[:index + 1] + [f"  (void){operand}.read();\n"] + lines[index + 1:]))
        result = checks.invoke([checker, "--format=json", control, "--", "-std=c++20"], cwd=work)
        report = json.loads(result.stdout)
        findings = report["findings"]
        if result.returncode != 1 or not any(f["code"] == "USE_AFTER_MOVE" and f["line"] == index + 2
                                             and f"'{operand}'" in f["message"] for f in findings):
            raise RuntimeError(f"Koichiro missed moved-from read after line {index + 1}: {findings}")
        rejected.append({"moveLine": index + 1, "operand": operand, "diagnostic": "USE_AFTER_MOVE"})
    if len(rejected) != 3:
        raise RuntimeError("expected three native move controls")
    return rejected


def verify(root, driver, checker, compiler):
    sys.dont_write_bytecode = True
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    checks = contracts["load_checks"](root)
    source = root / "examples/koichiro-checks/move.kirsrc"
    reference = source.with_name("move-reference.cpp")
    paths = (Path(__file__).resolve(), source, reference, helper, root / "scripts/verify-bootstrap.py")
    inputs = {str(p.relative_to(root)): checks.digest(p) for p in paths}
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-move-") as tmp:
        work = Path(tmp)

        def command(*args, program=source):
            return checks.require_success(checks.invoke([driver, *args, "-koichiro", checker, program], cwd=work),
                                          " ".join(args[:2]))

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        marked = [s["op"] for f in module["functions"] for s in f["body"] if s.get("koichiroMove")]
        if sorted(marked) != ["assign", "assign", "declare"]:
            raise RuntimeError(f"KIR lost an explicit move: {marked}")
        report["kirMoveOperations"] = marked
        cpp = command("emit", "-executable")
        if cpp.count("); // @move\n") != 3 or cpp.count("// @raii(kir_owned_scalar)") != 1:
            raise RuntimeError("expected three explicit C++ moves with checker coverage")
        unit = work / "generated.cpp"
        unit.write_text(cpp)
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)
        report["staticNativeRejections"] = check_native_rejections(checks, checker, cpp, work)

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

        asm_args = [compiler, "-std=c++20", "-O2", "-S", unit, "-o", "-"]
        annotated = checks.require_success(checks.invoke(asm_args, cwd=work), "annotated assembly")
        baseline = work / "baseline.kirsrc"
        baseline.write_text(source.read_text().replace("  // @move\n", ""))
        unit.write_text(command("emit", "-executable", program=baseline))
        checks.gate(checker, unit, [], work)
        plain = checks.require_success(checks.invoke(asm_args, cwd=work), "baseline assembly")
        if annotated != plain:
            raise RuntimeError("explicit move checks changed optimized assembly")
        report["optimizedAssemblySHA256"] = hashlib.sha256(annotated.encode()).hexdigest()
        rebound = work / "rebound.kirsrc"
        rebound.write_text("""function result(): int64 {
  let original = box(40)
  // @move
  const saved = original
  original = box(2)
  return boxRead(saved) + boxRead(original)
}
""")
        if command("run", "-cxx", compiler, program=rebound) != out:
            raise RuntimeError("reassigning the moved-from binding lost the new owner")
        report["reassignedSourceStdout"] = out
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
