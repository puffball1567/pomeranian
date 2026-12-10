#!/usr/bin/env python3
"""Verify advisory @llm notes without weakening the native compiler gate."""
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
    text = source.read_text()
    first_note = text.splitlines()[0]
    cases = (
        ("empty", text.replace(first_note, "// @llm"), "@llm requires a review note"),
        ("duplicate", first_note + "\n" + text, "duplicate @llm annotation"),
        ("continuation", text.replace(first_note, first_note + "\\"),
         "@llm requires single-line review text"),
        ("local", "function result(): uint64 {\n  // @llm Check this.\n  return 42\n}\n",
         "@llm requires a named source function"),
    )
    spy = work / "compiler-spy"
    spy.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    spy.chmod(0o700)
    marker = work / "compiler-invoked"
    output = work / "retained.cpp"
    output.write_text("previous artifact\n")

    def reject(name, program, diagnostic, tool=checker, env=None):
        path = work / (name + ".kirsrc")
        path.write_text(program)
        for cmd in (("emit", "-o", output), ("run", "-cxx", spy)):
            result = checks.invoke([driver, *cmd, "-koichiro", tool, path], cwd=work, env=env)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr
                    or marker.exists() or output.read_text() != "previous artifact\n"):
                raise RuntimeError(f"{name} did not reject during {cmd[0]}: {result.stderr}")
        return {"case": name, "diagnostic": diagnostic}

    rejected = [reject(*case) for case in cases]
    proxy = work / "checker-proxy"
    proxy.write_text("""#!/usr/bin/env python3
import json
import os
import subprocess
import sys

args = sys.argv[1:]
tool = os.environ["REVIEW_KOICHIRO"]
if args[0] != "--format=json" or not any(a.endswith("/program.cpp") for a in args):
    sys.exit(subprocess.run([tool, *args]).returncode)
result = subprocess.run([tool, *args], capture_output=True)
report = json.loads(result.stdout)
findings = report["findings"]
change = os.environ["REVIEW_CHANGE"]
if change == "omit":
    findings.pop()
elif change == "wrong-line":
    findings[0]["line"] += 1
elif change == "wrong-file":
    findings[0]["file"] += ".other"
elif change == "wrong-text":
    findings[0]["message"] += " altered"
elif change == "error":
    findings[0]["severity"] = "error"
elif change == "other":
    findings.append(dict(findings[0], code="UNKNOWN_VAR"))
elif change == "red":
    report["coverage"]["red"] = 1
elif change == "vouch":
    report["coverage"]["unsafeVouches"] = [{"fn": "control", "line": 1}]
print(json.dumps(report))
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for change, diagnostic in (
            ("omit", "omitted 1 LLM_REVIEW diagnostics"), ("wrong-line", "unexpected Koichiro finding LLM_REVIEW"),
            ("wrong-file", "unexpected Koichiro finding LLM_REVIEW"),
            ("wrong-text", "unexpected Koichiro finding LLM_REVIEW"), ("error", "unexpected Koichiro finding LLM_REVIEW"),
            ("other", "unexpected Koichiro finding UNKNOWN_VAR"), ("red", "koichiro reported Red"),
            ("vouch", "unsafeVouches=1")):
        env = dict(os.environ, REVIEW_KOICHIRO=str(checker), REVIEW_CHANGE=change)
        rejected.append(reject("checker-" + change, text, diagnostic, proxy, env))
    return rejected


def verify(root, driver, checker, compiler):
    sys.dont_write_bytecode = True
    scripts = root / "scripts"
    helper = scripts / "verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    checks = contracts["load_checks"](root)
    source = root / "examples/koichiro-checks/review-note.kirsrc"
    reference = source.with_name("review-note-reference.cpp")
    paths = (Path(__file__).resolve(), source, reference, helper, scripts / "verify-bootstrap.py")
    inputs = {str(p.relative_to(root)): checks.digest(p) for p in paths}
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": inputs, "toolSHA256": hashes}
    notes = [line.removeprefix("// @llm ") for line in source.read_text().splitlines() if line.startswith("// @llm ")]
    with tempfile.TemporaryDirectory(prefix="pomec-review-note-") as tmp:
        work = Path(tmp)

        def command(*args, program=source):
            result = checks.invoke([driver, *args, "-koichiro", checker, program], cwd=work)
            stdout = checks.require_success(result, " ".join(args[:2]))
            visible = re.findall(r"^Koichiro LLM_REVIEW at generated C\+\+ line \d+ advisory \(author note for AI review\): (.+)$",
                                 result.stderr, re.M)
            if visible != (notes if program == source else []):
                raise RuntimeError(f"review notes missing from {args[0]} diagnostics: {result.stderr}")
            return stdout

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        if [f["koichiroReview"] for f in module["functions"]] != notes:
            raise RuntimeError("KIR lost a source review note")
        cpp = command("emit", "-executable")
        unit = work / "generated.cpp"
        unit.write_text(cpp)
        locations = {n: line.removeprefix("// @llm ") for n, line in enumerate(cpp.splitlines(), 1)
                     if line.startswith("// @llm ")}
        if list(locations.values()) != notes:
            raise RuntimeError("C++ did not retain each annotation at its own definition")
        data = json.loads(checks.require_success(checks.invoke(
            [checker, "--format=json", unit, "--", "-std=c++20"], cwd=work), "Koichiro report"))
        (scope,) = data["scope"]
        findings = data["findings"]
        exact = [{"file": str(unit), "line": n, "code": "LLM_REVIEW", "severity": "advisory",
                  "message": "advisory (author note for AI review): " + note} for n, note in locations.items()]
        coverage = data["coverage"]
        if (findings != exact or scope["file"] != str(unit) or coverage["red"] != 0
                or coverage["unsafeVouches"] != [] or any(scope["axes"][axis] != {
                    "mode": "file", "checked": scope["functions"], "unchecked": []} for axis in checks.AXES)):
            raise RuntimeError("unexpected findings, Red functions or incomplete scope")
        report["scope"] = {"functions": scope["functions"], "modeled": coverage["memoryFunctions"],
                           "verified": coverage["verified"], "axes": list(checks.AXES)}
        report["advisories"] = [{k: v for k, v in finding.items() if k != "file"} for finding in findings]
        report["referenceScope"] = checks.gate(checker, reference, [], work)
        native = work / "reference"
        checks.require_success(checks.invoke([compiler, "-std=c++20", "-Wall", "-Wextra", "-Werror",
                                              "-O2", reference, "-o", native], cwd=work), "handwritten C++ build")
        out = checks.require_success(checks.invoke([native], cwd=work), "handwritten C++ output")
        if out != "42\n" or command("run", "-cxx", compiler) != out or command("check", "-cxx", compiler):
            raise RuntimeError("generated program differs from the handwritten reference")
        report["stdout"] = out
        report["commands"] = ["emit -emit kir", "emit -executable", "run", "check"]
        report["memory"] = [checks.check_program(compiler, unit, [], work, mode, out)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts["leak_sanitizer"](checks, compiler, unit, work, out))

        asm_args = [compiler, "-std=c++20", "-O2", "-S", unit, "-o", "-"]
        marked = checks.require_success(checks.invoke(asm_args, cwd=work), "annotated assembly")
        baseline = work / "baseline.kirsrc"
        baseline.write_text(re.sub(r"^// @llm .*\n", "", source.read_text(), flags=re.M))
        unit.write_text(command("emit", "-executable", program=baseline))
        checks.gate(checker, unit, [], work)
        unmarked = checks.require_success(checks.invoke(asm_args, cwd=work), "baseline assembly")
        if marked != unmarked:
            raise RuntimeError("review notes changed optimized assembly")
        report["optimizedAssemblySHA256"] = hashlib.sha256(marked.encode()).hexdigest()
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
    args.report.write_text(json.dumps(data, ensure_ascii=False, indent=2) + "\n")


if __name__ == "__main__":
    main()
