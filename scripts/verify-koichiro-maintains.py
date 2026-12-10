#!/usr/bin/env python3
"""Verify preserved lower bounds through the native compiler workflow."""
import argparse
import importlib.util
import json
from pathlib import Path
import shutil
import sys
import tempfile


def helpers(root):
    path = root / "scripts/verify-koichiro-contracts.py"
    spec = importlib.util.spec_from_file_location("contract_checks", path)
    module = importlib.util.module_from_spec(spec)
    sys.dont_write_bytecode = True
    spec.loader.exec_module(module)
    return module, module.load_checks(root)


def rejected_cases(checks, driver, checker, work):
    signature = "function adjust(value:int64,candidate:int64):int64{"
    bounded = "\n// @invariant(value >= -2)\n" + signature
    entry = "return value;} function result():int64{return adjust(2,9);}"
    cases = [
        ("below-bound", bounded + "\n// @maintains\nvalue=-3;" + entry, "INVARIANT_NOT_MAINTAINED"),
        ("unguarded-value", bounded + "\n// @maintains\nvalue=candidate;" + entry, "INVARIANT_NOT_MAINTAINED"),
        ("weak-guard", bounded + "if(candidate>=-3){\n// @maintains\nvalue=candidate;}" + entry,
         "INVARIANT_NOT_MAINTAINED"),
        ("changed-source", bounded + "if(candidate>=-2){candidate=-3;\n// @maintains\nvalue=candidate;}" + entry,
         "@maintains source"),
        ("write-without-annotation", bounded + "\n// @maintains\nvalue=2; value=5;" + entry, "UNGUARDED_INVARIANT_WRITE"),
        ("unprotected-parameter", signature + "\n// @maintains\nvalue=2;" + entry,
         "requires a fixed-width integer parameter with a constant lower bound"),
        ("unprotected-local", bounded + "let other:int64=0; \n// @maintains\nother=2;" + entry,
         "requires a fixed-width integer parameter with a constant lower bound"),
        ("compound-assignment", bounded + "\n// @maintains\nvalue+=1;" + entry, "requires a simple assignment"),
        ("arithmetic", bounded + "\n// @maintains\nvalue=candidate+1;" + entry,
         "requires a fitting integer literal or unreassigned binding"),
        ("related-parameter", "\n// @invariant(value < candidate)\n" + bounded + "\n// @maintains\nvalue=2;" + entry,
         "must not be reassigned"),
    ]
    spy = work / "compiler-spy"
    spy.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    spy.chmod(0o700)
    marker = work / "compiler-invoked"
    output = work / "previous.cpp"
    output.write_text("previous artifact\n")
    report = []
    for name, source, diagnostic in cases:
        path = work / (name + ".kirsrc")
        path.write_text(source + "\n")
        for command in (["emit", "-o", output], ["run", "-cxx", spy]):
            result = checks.invoke([driver, *command, "-koichiro", checker, path], cwd=work)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr or marker.exists()
                    or output.read_text() != "previous artifact\n"):
                raise RuntimeError(f"{name} did not reject during {command[0]}: {result.stderr}")
        report.append({"case": name, "diagnostic": diagnostic, "commands": ["emit", "run"]})
    return report


def maintained_assignments(statements):
    for statement in statements:
        if statement.get("maintainsInvariant", False):
            yield statement
        for block in ("then", "else", "body"):
            yield from maintained_assignments(statement.get(block, []))
        for case in statement.get("cases", []):
            yield from maintained_assignments(case["body"])


def verify(root, driver, checker, cxx):
    contracts, checks = helpers(root)
    source = root / "examples/koichiro-checks/maintains.kirsrc"
    reference = source.with_name("maintains-reference.cpp")
    inputs = [source, reference, root / "scripts/verify-koichiro-maintains.py",
              root / "scripts/verify-koichiro-contracts.py", root / "scripts/verify-bootstrap.py"]
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": cxx}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": {str(p.relative_to(root)): checks.digest(p) for p in inputs},
              "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-maintains-verification-") as scratch:
        work = Path(scratch)

        def command(*args):
            return checks.invoke([driver, *args, "-koichiro", checker, source], cwd=work)

        report["koichiroVersion"] = checks.require_success(
            checks.invoke([checker, "--version"], cwd=work), "Koichiro version").strip()
        transported = json.loads(checks.require_success(command("emit", "-emit", "kir"), "KIR transport"))
        assignments = [stmt for fn in transported["functions"] for stmt in maintained_assignments(fn["body"])]
        report["transported"] = [stmt["value"]["op"] for stmt in assignments]
        if report["transported"] != ["constant", "variable", "variable"]:
            raise RuntimeError("assignment annotations did not reach KIR")
        unit = work / "generated.cpp"
        unit.write_text(checks.require_success(command("emit", "-executable"), "checked C++ emission"))
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)
        executable = work / "reference"
        checks.require_success(checks.invoke([cxx, "-std=c++20", "-O2", reference, "-o", executable], cwd=work),
                               "reference build")
        expected = checks.require_success(checks.invoke([executable], cwd=work), "reference output")
        run = command("run", "-cxx", cxx)
        if checks.require_success(run, "pomec run") != expected or "red=0" not in run.stderr:
            raise RuntimeError("Pomeranian result differs from handwritten C++")
        report["stdout"] = expected
        report["memory"] = [checks.check_program(cxx, unit, [], work, mode, expected)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts.leak_sanitizer(checks, cxx, unit, work, expected))
        report["frontendMemcheck"] = contracts.frontend_memcheck(checks, tools["frontend"], source, work)
        report["rejections"] = rejected_cases(checks, driver, checker, work)
    if (any(checks.digest(root / name) != h for name, h in report["sourceFiles"].items())
            or any(checks.digest(path) != hashes[name] for name, path in tools.items())):
        raise RuntimeError("verification inputs changed")
    return report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    args = parser.parse_args()
    root = Path(__file__).resolve().parent.parent
    report = verify(root, args.driver.resolve(), args.koichiro.resolve(), Path(shutil.which("clang++")).absolute())
    args.report.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
