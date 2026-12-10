#!/usr/bin/env python3
"""Verify the checked back edge of a Pomeranian while loop."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import tempfile


def rejection_cases(checks, driver, checker, source, work):
    target = "@goto_backward requires a top-level while"
    loop = "  // @goto_backward\n  while (index < limit) {"
    cases = (
        ("function", "// @goto_backward\n" + source, target),
        ("nested", source.replace(loop, "  {\n" + loop, 1)
         .replace("  return index == limit", "  }\n  return index == limit", 1), target),
        ("duplicate-loop", source.replace("  return value\n}", "  // @goto_backward\n  while (value < limit) { value++ }\n  return value\n}", 1),
         "@goto_backward requires one plain top-level while loop"),
        ("break", source.replace("    total += boxRead(value)", "    if (index == 5) { break }\n    total += boxRead(value)", 1),
         "no jumps targeting the marked loop"),
        ("continue", source.replace("    total += boxRead(value)", "    if (index == 5) { continue }\n    total += boxRead(value)", 1),
         "no jumps targeting the marked loop"),
    )
    compiler = work / "compiler-spy"
    compiler.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    compiler.chmod(0o700)
    artifact = work / "retained.cpp"
    artifact.write_text("previous artifact\n")

    def reject(name, body, diagnostic, tool=checker, env=None):
        path = work / (name + ".kirsrc")
        path.write_text(body)
        for command in (("emit", "-o", artifact), ("run", "-cxx", compiler)):
            result = checks.invoke([driver, *command, "-koichiro", tool, path], cwd=work, env=env)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr
                    or (work / "compiler-invoked").exists() or artifact.read_text() != "previous artifact\n"):
                raise RuntimeError(f"{name} did not stop {command[0]} before compiling: {result.stderr}")
        return {"case": name, "diagnostic": diagnostic}

    results = [reject(*case) for case in cases]
    proxy = work / "koichiro-proxy"
    proxy.write_text("""#!/usr/bin/env python3
import json
import os
import subprocess
import sys

args = sys.argv[1:]
tool = os.environ["BACKWARD_KOICHIRO"]
if args[0] != "--format=json" or not any(a.endswith("/koichiro-unmarked-backward.cpp") for a in args):
    sys.exit(subprocess.run([tool, *args]).returncode)
result = subprocess.run([tool, *args], capture_output=True)
report = json.loads(result.stdout)
next(f for f in report["findings"] if f["code"] == "UNSTRUCTURED_GOTO")["line"] += 1
print(json.dumps(report))
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    results.append(reject("wrong-control-line", source, "Koichiro omitted an unmarked back edge finding",
                          proxy, dict(os.environ, BACKWARD_KOICHIRO=str(checker))))
    return results


def verify(root, driver, checker, compiler, revision):
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    checks = contracts["load_checks"](root)
    source = root / "examples/koichiro-checks/goto-backward.kirsrc"
    reference = source.with_name("goto-backward-reference.cpp")
    inputs = (Path(__file__).resolve(), source, reference, helper, root / "scripts/verify-bootstrap.py")
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": {str(p.relative_to(root)): checks.digest(p) for p in inputs},
              "toolSHA256": hashes, "koichiroRevision": revision}
    with tempfile.TemporaryDirectory(prefix="pomec-back-edge-") as tmp:
        work = Path(tmp)

        def command(*args, program=source):
            return checks.require_success(checks.invoke([driver, *args, "-koichiro", checker, program], cwd=work),
                                          " ".join(args[:2]))

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        marked = [(f["name"], s["op"]) for f in module["functions"] for s in f["body"] if s.get("koichiroGotoBackward")]
        if marked != [("measure", "while"), ("single", "while")]:
            raise RuntimeError(f"KIR lost the marked loops: {marked}")
        cpp = command("emit", "-executable")
        marker = "goto kir_backward_head; // @goto_backward"
        lines = [index for index, line in enumerate(cpp.splitlines(), 1) if marker in line]
        if len(lines) != 2:
            raise RuntimeError("generated C++ lost one or more back edges")
        unit = work / "generated.cpp"
        unit.write_text(cpp)
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)

        unmarked = work / "unmarked.cpp"
        unmarked.write_text(cpp.replace(marker, "goto kir_backward_head;"))
        result = checks.invoke([checker, "--format=json", unmarked, "--", "-std=c++20"], cwd=work)
        failures = [f for f in json.loads(result.stdout)["findings"] if f["code"] == "UNSTRUCTURED_GOTO"]
        if result.returncode != 1 or sorted(f["line"] for f in failures) != lines:
            raise RuntimeError(f"Koichiro did not report both unmarked back edges: {failures}")
        report["staticControls"] = [{"line": f["line"], "diagnostic": f["code"]} for f in failures]

        markers = "\n".join(cpp.splitlines()[:3]) + "\n"
        short = work / "short.cpp"
        short.write_text(markers + "int first() { return 1; }\nint second() { return 2; }\n")
        report["shortFileScope"] = checks.gate(checker, short, [], work)
        report["fileMarkers"] = markers.splitlines()

        native = work / "reference"
        checks.require_success(checks.invoke([compiler, "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2",
                                              reference, "-o", native], cwd=work), "handwritten C++ build")
        out = checks.require_success(checks.invoke([native], cwd=work), "handwritten C++ output")
        if out != "42\n" or command("run", "-cxx", compiler) != out or command("check", "-cxx", compiler):
            raise RuntimeError("generated code differs from the handwritten C++")
        report["stdout"] = out
        report["memory"] = [checks.check_program(compiler, unit, [], work, mode, out)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts["leak_sanitizer"](checks, compiler, unit, work, out))
        report["frontendMemory"] = contracts["frontend_memcheck"](checks, tools["frontend"], source, work)
        plain = work / "plain.kirsrc"
        plain.write_text(source.read_text().replace("// @goto_backward", "// ordinary while"))
        baseline = work / "plain.cpp"
        baseline.write_text(command("emit", "-executable", program=plain))
        checks.gate(checker, baseline, [], work)
        report["ordinaryLoopMemory"] = checks.check_program(compiler, baseline, [], work, "valgrind-O2", out)
        report["rejections"] = rejection_cases(checks, driver, checker, source.read_text(), work)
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
