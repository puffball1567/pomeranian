#!/usr/bin/env python3
"""Verify cleanup of a fresh Box when indexed insertion is rejected."""
import argparse
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import tempfile


def check_rejections(checks, driver, checker, program, work):
    target = "@goto_finally requires an indexed insertion of a freshly constructed Box"
    cases = (
        ("function", "// @goto_finally\n" + program, target),
        ("push", program.replace("values.insert(-1, box(next(counter)))", "values.push(box(next(counter)))", 1), target),
        ("existing-owner", program.replace("  // @goto_finally\n  const negative",
                                           "  const owned = box(7)\n  // @goto_finally\n  const negative", 1)
         .replace("values.insert(-1, box(next(counter)))", "values.insert(-1, owned)", 1), target),
        ("duplicate", program.replace("// @goto_finally", "// @goto_finally\n  // @goto_finally", 1),
         "duplicate @goto_finally"),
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
                raise RuntimeError(f"{name} failed to reject {command[0]} before native compilation: {result.stderr}")
        return {"case": name, "diagnostic": diagnostic}

    rejected = [reject(*case) for case in cases]
    proxy = work / "checker-proxy"
    proxy.write_text("""#!/usr/bin/env python3
import json
import os
import subprocess
import sys

args = sys.argv[1:]
tool = os.environ["FINALLY_KOICHIRO"]
case = os.environ["REPORT_CHANGE"]
target = "koichiro-bypassed-cleanup.cpp" if case == "wrong-control-line" else "program.cpp"
if args[0] != "--format=json" or not any(a.endswith("/" + target) for a in args):
    sys.exit(subprocess.run([tool, *args]).returncode)
result = subprocess.run([tool, *args], capture_output=True)
report = json.loads(result.stdout)
if case == "wrong-control-line":
    next(f for f in report["findings"] if f["code"] == "FINALLY_BYPASSED")["line"] += 1
else:
    next(f for f in report["coverage"]["flows"] if f["entry"].startswith("kir_insert_box_with_cleanup_"))["verified"] = False
print(json.dumps(report))
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for case, diagnostic in (
            ("wrong-control-line", "Koichiro omitted a bypassed Box cleanup finding"),
            ("unverified-flow", "Koichiro reports an unverified @goto_finally flow")):
        env = dict(os.environ, FINALLY_KOICHIRO=str(checker), REPORT_CHANGE=case)
        rejected.append(reject(case, program, diagnostic, proxy, env))
    return rejected


def marked_ops(statements):
    for statement in statements:
        if statement.get("koichiroGotoFinally"):
            yield statement["op"], statement["value"]["op"]
        yield from marked_ops(statement.get("body", []))


def verify(root, driver, checker, compiler, revision):
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    checks = contracts["load_checks"](root)
    source = root / "examples/koichiro-checks/goto-finally.kirsrc"
    reference = source.with_name("goto-finally-reference.cpp")
    inputs = (Path(__file__).resolve(), source, reference, helper, root / "scripts/verify-bootstrap.py")
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": {str(p.relative_to(root)): checks.digest(p) for p in inputs},
              "toolSHA256": hashes, "koichiroRevision": revision}
    with tempfile.TemporaryDirectory(prefix="pomec-box-cleanup-") as tmp:
        work = Path(tmp)

        def command(*args, program=source):
            return checks.require_success(checks.invoke([driver, *args, "-koichiro", checker, program], cwd=work),
                                          " ".join(args[:2]))

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        body = next(f["body"] for f in module["functions"] if f["name"] == "result")
        actual = list(marked_ops(body))
        if [op for op, _ in actual] != ["declare", "declare", "declare", "discard", "declare"] or any(
                value != "dynamic-box-insert" for _, value in actual):
            raise RuntimeError(f"KIR lost an annotated Box insertion: {actual}")
        cpp = command("emit", "-executable")
        unit = work / "generated.cpp"
        unit.write_text(cpp)
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)

        output = checks.require_success(checks.invoke([checker, "--format=json", unit, "--", "-std=c++20"], cwd=work),
                                        "cleanup flow report")
        flows = json.loads(output)["coverage"]["flows"]
        ids = [value.encode().hex() for value in ("i64", "string")]
        report["cleanupFlows"] = [f for f in flows if f["entry"].startswith("kir_insert_box_with_cleanup_")]
        if (sorted(f["entry"] for f in report["cleanupFlows"]) != ["kir_insert_box_with_cleanup_" + name for name in ids]
                or any(not f["verified"] or f["blockers"] for f in report["cleanupFlows"])):
            raise RuntimeError("Koichiro did not verify both cleanup flows")

        allocation_lines = {i + 1: match[1] for i, line in enumerate(cpp.splitlines(), 1)
                            if (match := re.search(r"^  // @mem (kir_box_insert_[0-9a-f]+) ", line))}
        control = work / "bypassed.cpp"
        control.write_text(cpp.replace("  goto kir_box_insert_cleanup;", "  return false;"))
        output = checks.invoke([checker, "--format=json", control, "--", "-std=c++20"], cwd=work)
        findings = [f for f in json.loads(output.stdout)["findings"] if f["code"] == "FINALLY_BYPASSED"]
        if (output.returncode != 1 or sorted(f["line"] for f in findings) != sorted(allocation_lines)
                or set(allocation_lines.values()) != {"kir_box_insert_" + name for name in ids}):
            raise RuntimeError(f"Koichiro missed one or more bypassed cleanup paths: {findings}")
        report["staticControls"] = [{"line": f["line"], "diagnostic": f["code"],
                                     "resource": allocation_lines[f["line"]]} for f in findings]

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
        plain.write_text(source.read_text().replace("// @goto_finally", "// ordinary insertion"))
        baseline = work / "plain.cpp"
        baseline.write_text(command("emit", "-executable", program=plain))
        checks.gate(checker, baseline, [], work)
        report["ordinaryInsertionMemory"] = checks.check_program(compiler, baseline, [], work, "valgrind-O2", out)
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
