#!/usr/bin/env python3
"""Verify both sides of a compiler-owned Box pointer hand-off."""
import argparse
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import tempfile


def check_rejections(checks, driver, checker, source, work):
    target = "@escapes requires a single local declaration initialized with box(...)"
    cases = (
        ("function", "// @escapes\n" + source, target),
        ("existing-owner", source.replace("const last = box(21)", "const last = first"), target),
        ("scalar", source.replace("const last = box(21)", "const last = 21"), target),
        ("competing-allocation", source.replace("// @escapes", "// @mem\n  // @escapes", 1), target),
        ("duplicate", source.replace("// @escapes", "// @escapes\n  // @escapes", 1), "duplicate @escapes"),
    )
    spy = work / "compiler-spy"
    spy.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    spy.chmod(0o700)
    artifact = work / "retained.cpp"
    artifact.write_text("previous artifact\n")

    def reject(name, text, diagnostic, tool=checker, env=None):
        path = work / (name + ".kirsrc")
        path.write_text(text)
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
tool = os.environ["ESCAPE_KOICHIRO"]
case = os.environ["REPORT_CHANGE"]
control = case in ("wrong-store-line", "wrong-receive-line")
target = "koichiro-unmarked-escape.cpp" if case == "wrong-store-line" else "koichiro-unclaimed-escape.cpp"
intercept = args[0] == "--format=json" and any(a.endswith("/" + target) for a in args) if control else args[0] == "--emit-contracts"
if not intercept:
    sys.exit(subprocess.run([tool, *args]).returncode)
result = subprocess.run([tool, *args], capture_output=True)
report = json.loads(result.stdout)
if control:
    code = "ESCAPE_UNCHECKED" if case == "wrong-store-line" else "LEAK"
    next(f for f in report["findings"] if f["code"] == code)["line"] += 1
else:
    report["contracts"].remove(next(c for c in report["contracts"] if c["param"] == "*out"))
print(json.dumps(report))
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for case, diagnostic in (
            ("wrong-store-line", "Koichiro omitted 1 unmarked Box escape findings"),
            ("wrong-receive-line", "Koichiro omitted 1 unclaimed Box escape findings"),
            ("missing-receive-contract", "Koichiro omitted 1 verified @owns contracts")):
        env = dict(os.environ, ESCAPE_KOICHIRO=str(checker), REPORT_CHANGE=case)
        rejected.append(reject(case, source, diagnostic, proxy, env))
    return rejected


def marked_count(body):
    return sum(int(s.get("koichiroEscapes", False) and s["op"] == "declare" and s["value"]["op"] == "owned-new")
               + sum(marked_count(s.get(scope, [])) for scope in ("body", "then", "else")) for s in body)


def controls(checks, checker, cpp, work):
    lines = cpp.splitlines()
    cases = (
        ("unmarked", "ESCAPE_UNCHECKED", r"^  \*out = (kir_box_escaped_[0-9a-f]+); // @escapes$",
         lambda text: text.replace("; // @escapes", ";"), 0),
        ("unclaimed", "LEAK", r"^  return kir_box_accept_escape_([0-9a-f]+)\(kir_box_received_\1\);$",
         lambda text: re.sub(r"\(kir_box_received_[0-9a-f]+\)", "(nullptr)", text), -2),
    )
    report = {}
    for name, diagnostic, expression, change, offset in cases:
        control = work / (name + ".cpp")
        expected = [i + 1 + offset for i, line in enumerate(lines) if re.match(expression, line)]
        control.write_text("\n".join(change(line) if re.match(expression, line) else line for line in lines) + "\n")
        result = checks.invoke([checker, "--format=json", control, "--", "-std=c++20"], cwd=work)
        findings = [f for f in json.loads(result.stdout)["findings"] if f["code"] == diagnostic]
        if result.returncode != 1 or len(expected) != 2 or sorted(f["line"] for f in findings) != expected:
            raise RuntimeError(f"Koichiro missed one or more {name} transfers: {findings}")
        report[name] = [{"line": f["line"], "diagnostic": f["code"]} for f in findings]
    return report


def verify(root, driver, checker, compiler, revision):
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    checks = contracts["load_checks"](root)
    source = root / "examples/koichiro-checks/escapes.kirsrc"
    reference = source.with_name("escapes-reference.cpp")
    inputs = (Path(__file__).resolve(), source, reference, helper, root / "scripts/verify-bootstrap.py")
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": {str(p.relative_to(root)): checks.digest(p) for p in inputs},
              "toolSHA256": hashes, "koichiroRevision": revision}
    with tempfile.TemporaryDirectory(prefix="pomec-escape-") as tmp:
        work = Path(tmp)

        def command(*args, program=source):
            return checks.require_success(checks.invoke([driver, *args, "-koichiro", checker, program], cwd=work),
                                          " ".join(args[:2]))

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        count = sum(marked_count(f["body"]) for f in module["functions"])
        if count != 4:
            raise RuntimeError(f"KIR lost marked Box initializers: found {count}")
        report["markedInitializers"] = count
        unit = work / "generated.cpp"
        cpp = command("emit", "-executable")
        unit.write_text(cpp)
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)
        data = checks.require_success(checks.invoke([checker, "--emit-contracts", unit, "--", "-std=c++20"], cwd=work),
                                      "Box owner contract report")
        owners = [c for c in json.loads(data)["contracts"] if c["effect"] == "@owns"]
        if (sorted(c["param"] for c in owners) != ["", "*out", "*out"]
                or any(not c["implementationSeen"] for c in owners)):
            raise RuntimeError("expected a source owning result and two checked native bridges")
        report["ownerContracts"] = [{key: value for key, value in item.items() if key != "file"} for item in owners]
        report["staticControls"] = controls(checks, checker, cpp, work)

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
        plain.write_text(source.read_text().replace("// @escapes", "// ordinary Box initialization"))
        baseline = work / "plain.cpp"
        baseline.write_text(command("emit", "-executable", program=plain))
        checks.gate(checker, baseline, [], work)
        report["ordinaryBoxMemory"] = checks.check_program(compiler, baseline, [], work, "valgrind-O2", out)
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
