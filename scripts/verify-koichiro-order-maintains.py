#!/usr/bin/env python3
"""Verify relational assignments and rechecking updated values."""
import argparse
import importlib.util
import json
from pathlib import Path
import shutil
import sys
import tempfile


def load_assignment_checks(root):
    path = root / "scripts/verify-koichiro-maintains.py"
    spec = importlib.util.spec_from_file_location("assignment_checks", path)
    module = importlib.util.module_from_spec(spec)
    sys.dont_write_bytecode = True
    spec.loader.exec_module(module)
    return module


def rejected_cases(checks, driver, checker, work):
    signature = "function update(start:int64,end:int64,candidate:int64):int64{"
    strict = "\n// @invariant(start < end)\n" + signature
    inclusive = "\n// @invariant(start <= end)\n" + signature
    entry = "return start;} function result():int64{return update(0,9,6);}"
    cases = [
        ("strict-equality", strict + "\n// @maintains\nstart=end;" + entry, "INVARIANT_NOT_MAINTAINED"),
        ("unguarded-assignment", inclusive + "\n// @maintains\nstart=candidate;" + entry, "INVARIANT_NOT_MAINTAINED"),
        ("weak-guard", strict + "if(candidate<=end){\n// @maintains\nstart=candidate;}" + entry,
         "INVARIANT_NOT_MAINTAINED"),
        ("combined-lower-bound", "\n// @invariant(start >= -2)\n" + strict +
         "if(candidate>=-3&&candidate<end){\n// @maintains\nstart=candidate;}" + entry,
         "INVARIANT_NOT_MAINTAINED"),
        ("untagged-assignment", inclusive + "start=end;" + entry, "requires @maintains on its assignment"),
        ("mutable-upper-operand", inclusive + "\n// @maintains\nend=candidate;" + entry, "it bounds another parameter"),
        ("mutated-guard-source", strict + "if(candidate<end){candidate=end;\n// @maintains\nstart=candidate;}" + entry,
         "@maintains source"),
        ("stale-strict-relation", "\n// @invariant(start < end)\nfunction width(start:int64,end:int64):int64{return end-start;}"
         + inclusive + "if(start<end){\n// @maintains\nstart=end;const current=start;return width(current,end);}" + entry,
         "INVARIANT_NOT_MAINTAINED"),
        ("stale-constant-lower-bound", "\n// @invariant(value >= 8)\nfunction minimum(value:int64):int64{return value;}"
         "\n// @invariant(value >= 0)\nfunction reset(value:int64):int64{if(value>=8){\n// @maintains\nvalue=0;const current=value;"
         "return minimum(current);}return value;}function result():int64{return reset(9);}",
         "INVARIANT_NOT_MAINTAINED"),
    ]
    compiler = work / "compiler-spy"
    compiler.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    compiler.chmod(0o700)
    marker = work / "compiler-invoked"
    output = work / "previous.cpp"
    output.write_text("previous artifact\n")
    report = []
    for name, source, diagnostic in cases:
        path = work / (name + ".kirsrc")
        path.write_text(source + "\n")
        for command in (["emit", "-o", output], ["run", "-cxx", compiler]):
            result = checks.invoke([driver, *command, "-koichiro", checker, path], cwd=work)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr or marker.exists()
                    or output.read_text() != "previous artifact\n"):
                raise RuntimeError(f"{name} did not reject during {command[0]}: {result.stderr}")
        report.append({"case": name, "diagnostic": diagnostic, "commands": ["emit", "run"]})
    return report


def verify(root, driver, checker, cxx):
    assignments = load_assignment_checks(root)
    contracts, checks = assignments.helpers(root)
    source = root / "examples/koichiro-checks/maintains-order.kirsrc"
    reference = source.with_name("maintains-order-reference.cpp")
    inputs = [source, reference, *(root / "scripts" / name for name in (
        "verify-koichiro-order-maintains.py", "verify-koichiro-maintains.py", "verify-koichiro-contracts.py",
        "verify-bootstrap.py",
    ))]
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": cxx}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": {str(p.relative_to(root)): checks.digest(p) for p in inputs},
              "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-order-maintains-verification-") as scratch:
        work = Path(scratch)

        def command(*args):
            return checks.invoke([driver, *args, "-koichiro", checker, source], cwd=work)

        report["koichiroVersion"] = checks.require_success(
            checks.invoke([checker, "--version"], cwd=work), "Koichiro version").strip()
        transported = json.loads(checks.require_success(command("emit", "-emit", "kir"), "KIR transport"))
        report["transported"] = [
            {"order": fn.get("parameterOrders", {}).get(s["name"]),
             "lowerBound": fn.get("parameterMinimums", {}).get(s["name"])}
            for fn in transported["functions"] for s in assignments.maintained_assignments(fn["body"])
        ]
        expected_shapes = [(False, None), (True, "-2"), (None, "0")]
        shapes = [(None if row["order"] is None else row["order"].get("strict", False), row["lowerBound"])
                  for row in report["transported"]]
        if shapes != expected_shapes:
            raise RuntimeError("relational assignment annotations did not reach KIR")
        unit = work / "generated.cpp"
        unit.write_text(checks.require_success(command("emit", "-executable"), "checked C++ emission"))
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)
        executable = work / "reference"
        checks.require_success(checks.invoke([cxx, "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2",
                                              reference, "-o", executable], cwd=work), "reference build")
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
