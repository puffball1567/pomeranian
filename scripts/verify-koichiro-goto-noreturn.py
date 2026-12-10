#!/usr/bin/env python3
"""Verify compiler-owned terminal targets without running a fail-stop path."""
import argparse
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import tempfile


def check_rejections(checks, driver, checker, program, work):
    target = "@goto_noreturn requires trap() or a standalone assert(...)"
    annotation = "  // @goto_noreturn\n  assert(input >= 0)"
    cases = (
        ("function", "// @goto_noreturn\n" + program, target),
        ("declaration", program.replace(annotation, "  // @goto_noreturn\n  const assertion = assert(input >= 0)"), target),
        ("return", program.replace(annotation, "  // @goto_noreturn\n  return 0"), target),
        ("duplicate", program.replace("// @goto_noreturn", "// @goto_noreturn\n  // @goto_noreturn", 1),
         "duplicate @goto_noreturn"),
    )
    spy = work / "compiler-spy"
    spy.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    spy.chmod(0o700)
    artifact = work / "retained.cpp"
    artifact.write_text("previous artifact\n")

    def reject(name, body, diagnostic, tool=checker, env=None):
        path = work / (name + ".kirsrc")
        path.write_text(body)
        for command in (("emit", "-o", artifact), ("run", "-cxx", spy)):
            result = checks.invoke([driver, *command, "-koichiro", tool, path], cwd=work, env=env)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr
                    or (work / "compiler-invoked").exists() or artifact.read_text() != "previous artifact\n"):
                raise RuntimeError(f"{name} did not stop {command[0]} before native compilation: {result.stderr}")
        return {"case": name, "diagnostic": diagnostic}

    rejected = [reject(*case) for case in cases]
    proxy = work / "checker-proxy"
    proxy.write_text("""#!/usr/bin/env python3
import json
import os
import subprocess
import sys

args = sys.argv[1:]
tool = os.environ["TERMINAL_KOICHIRO"]
case = os.environ["REPORT_CHANGE"]
target = "koichiro-unmarked-terminal.cpp" if case == "wrong-control-line" else "koichiro-marked-terminal.cpp"
if args[0] != "--format=json" or not any(a.endswith("/" + target) for a in args):
    sys.exit(subprocess.run([tool, *args]).returncode)
result = subprocess.run([tool, *args], capture_output=True)
report = json.loads(result.stdout)
if case == "wrong-control-line":
    next(f for f in report["findings"] if f["code"] == "UNSTRUCTURED_GOTO")["line"] += 1
else:
    next(f for f in report["coverage"]["flows"] if f["entry"] == "gateTerminal")["verified"] = False
print(json.dumps(report))
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for case, diagnostic in (
            ("wrong-control-line", "Koichiro omitted the unmarked terminal jump finding"),
            ("unverified-control", "Koichiro reports an unverified @goto_noreturn flow")):
        env = dict(os.environ, TERMINAL_KOICHIRO=str(checker), REPORT_CHANGE=case)
        rejected.append(reject(case, program, diagnostic, proxy, env))
    return rejected


def marked_ops(statements):
    for statement in statements:
        if statement.get("koichiroGotoNoreturn"):
            yield statement["op"], statement.get("value", {}).get("op")
        for scope in ("body", "then", "else"):
            yield from marked_ops(statement.get(scope, []))


def terminal_control(checks, checker, cpp, work):
    jump = re.search(r"(?m)^([ ]+)goto (kir_terminal_[0-9a-f]+_\d+);\n\1// @goto_noreturn\n"
                     r"\1\2:\n\1\(kir_trap\)\(\);$", cpp)
    primitive = next(line for line in cpp.splitlines() if line.startswith("[[noreturn, maybe_unused]]"))
    code = "\n".join(cpp.splitlines()[:3]) + '\n#include <cstdlib>\n' + primitive + """
void checkTerminal(bool stop) {
  // @mem control_owner { free: free, owner: block }
  char* block = (char*)malloc(8);
  if (!block) return;
  if (stop) {
""" + jump[0] + """
  }
  free(block);
}
"""
    marked = work / "marked.cpp"
    marked.write_text(code)
    scope = checks.gate(checker, marked, [], work)
    if scope["modeled"] != 1 or scope["verified"] != 1:
        raise RuntimeError(f"Koichiro did not verify the terminal control flow: {scope}")
    unmarked = work / "unmarked.cpp"
    unmarked.write_text(code.replace("// @goto_noreturn", "", 1))
    result = checks.invoke([checker, "--format=json", unmarked, "--", "-std=c++20"], cwd=work)
    line = next(i for i, source in enumerate(code.splitlines(), 1) if f"goto {jump[2]};" in source)
    if (result.returncode != 1 or not any(f["code"] == "UNSTRUCTURED_GOTO" and f["line"] == line
                                         for f in json.loads(result.stdout)["findings"])):
        raise RuntimeError("Koichiro accepted the unmarked terminal jump")
    return {"markedScope": scope, "unmarkedFinding": "UNSTRUCTURED_GOTO", "line": line}


def verify(root, driver, checker, compiler, revision):
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    checks = contracts["load_checks"](root)
    source = root / "examples/koichiro-checks/goto-noreturn.kirsrc"
    reference = source.with_name("goto-noreturn-reference.cpp")
    inputs = (Path(__file__).resolve(), source, reference, helper, root / "scripts/verify-bootstrap.py")
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": {str(p.relative_to(root)): checks.digest(p) for p in inputs},
              "toolSHA256": hashes, "koichiroRevision": revision}
    with tempfile.TemporaryDirectory(prefix="pomec-terminal-") as tmp:
        work = Path(tmp)

        def command(*args, program=source):
            return checks.require_success(checks.invoke([driver, *args, "-koichiro", checker, program], cwd=work),
                                          " ".join(args[:2]))

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        actual = {f["name"]: list(marked_ops(f["body"])) for f in module["functions"]}
        expected = {"checked": [("discard", "runtime-assert"), ("trap", None), ("discard", "runtime-assert")],
                    "result": [("discard", "runtime-assert")]}
        if actual != expected:
            raise RuntimeError(f"KIR lost an annotated terminal path: {actual}")
        unit = work / "generated.cpp"
        cpp = command("emit", "-executable")
        labels = re.findall(r"(?m)^\s*(kir_terminal_[0-9a-f]+_\d+):$", cpp)
        if cpp.count("// @goto_noreturn") != 4 or len(set(labels)) != 4:
            raise RuntimeError("the C++ terminal labels are missing or collide")
        unit.write_text(cpp)
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)
        report["staticControl"] = terminal_control(checks, checker, cpp, work)

        native = work / "reference"
        checks.require_success(checks.invoke([compiler, "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2",
                                              reference, "-o", native], cwd=work), "handwritten C++ build")
        out = checks.require_success(checks.invoke([native], cwd=work), "handwritten C++ output")
        if out != "42\n" or command("run", "-cxx", compiler) != out or command("check", "-cxx", compiler):
            raise RuntimeError("generated C++ differs from the handwritten C++")
        report["stdout"] = out
        report["memory"] = [checks.check_program(compiler, unit, [], work, mode, out)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts["leak_sanitizer"](checks, compiler, unit, work, out))
        report["frontendMemory"] = contracts["frontend_memcheck"](checks, tools["frontend"], source, work)
        plain = work / "plain.kirsrc"
        plain.write_text(source.read_text().replace("// @goto_noreturn", "// ordinary fail-stop path"))
        baseline = work / "plain.cpp"
        baseline.write_text(command("emit", "-executable", program=plain))
        checks.gate(checker, baseline, [], work)
        report["ordinaryTerminalMemory"] = checks.check_program(compiler, baseline, [], work, "valgrind-O2", out)
        report["rejections"] = check_rejections(checks, driver, checker, source.read_text(), work)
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
