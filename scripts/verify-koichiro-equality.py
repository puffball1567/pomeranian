#!/usr/bin/env python3
"""Verify parameter equality and strict scalar lower bounds."""
import argparse
import importlib.util
import json
from pathlib import Path
import shutil
import sys
import tempfile


def load_checks(root):
    path = root / "scripts/verify-koichiro-fixed-width.py"
    spec = importlib.util.spec_from_file_location("width_checks", path)
    module = importlib.util.module_from_spec(spec)
    sys.dont_write_bytecode = True
    spec.loader.exec_module(module)
    return module.load_contract_checks(root)


def rejected_cases(checks, driver, checker, work):
    equal = "\n// @invariant(a == b)\nfunction equal(a:int32,b:int32):int32{return a+b;}"
    entry = "function result():int64{return 42;}"
    cases = [
        ("left-greater", equal + "function result():int32{return equal(7,6);}", "INVARIANT_NOT_MAINTAINED"),
        ("right-greater", equal + "function result():int32{return equal(6,7);}", "INVARIANT_NOT_MAINTAINED"),
        ("one-way-guard", equal + "function test(a:int32,b:int32):int32{if(a<=b){return equal(a,b);}return 0;}"
         "function result():int32{return test(6,7);}", "INVARIANT_NOT_MAINTAINED"),
        ("disjunction", equal + "function test(a:int32,b:int32,skip:boolean):int32{"
         "if(a==b||skip){return equal(a,b);}return 0;}function result():int32{return test(6,7,true);}",
         "INVARIANT_NOT_MAINTAINED"),
        ("stale-equality", equal + "function test(a:int32,b:int32):int32{if(a==b){b=6;const snapshot=b;"
         "return equal(a,snapshot);}return 0;}function result():int32{return test(7,7);}", "INVARIANT_NOT_MAINTAINED"),
        ("changed-equal-parameter", "\n// @invariant(a == b)\nfunction f(a:int32,b:int32):int32{a=2;return a;}" + entry,
         "must not be reassigned"),
        ("mixed-types", "\n// @invariant(a == b)\nfunction f(a:int16,b:uint16):int16{return a;}" + entry,
         "same integer type"),
        ("conflicting-relation", "\n// @invariant(a < c)\n\n// @invariant(a == b)\n"
         "function f(a:int16,b:int16,c:int16):int16{return a;}" + entry, "equality conflicts"),
        ("strict-literal-equality", "\n// @invariant(n > 7)\nfunction f(n:int32):int32{return n;}"
         "function result():int32{return f(7);}", "INVARIANT_NOT_MAINTAINED"),
        ("strict-width-overflow", "\n// @invariant(n > 255)\nfunction f(n:uint8):uint8{return n;}" + entry, "outside u8"),
        ("strict-normalization-overflow", "\n// @invariant(n > 9223372036854775807)\n"
         "function f(n:int64):int64{return n;}" + entry, "strict lower bound cannot be represented"),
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
    contracts, checks = load_checks(root)
    source = root / "examples/koichiro-checks/equality-contracts.kirsrc"
    reference = source.with_name("equality-contracts-reference.cpp")
    inputs = [source, reference, *(root / "scripts" / name for name in (
        "verify-koichiro-equality.py", "verify-koichiro-fixed-width.py", "verify-koichiro-contracts.py",
        "verify-bootstrap.py",
    ))]
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": cxx}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": {str(p.relative_to(root)): checks.digest(p) for p in inputs},
              "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-equality-verification-") as scratch:
        work = Path(scratch)

        def command(*args):
            return checks.invoke([driver, *args, "-koichiro", checker, source], cwd=work)

        report["koichiroVersion"] = checks.require_success(
            checks.invoke([checker, "--version"], cwd=work), "Koichiro version").strip()
        module = json.loads(checks.require_success(command("emit", "-emit", "kir"), "KIR transport"))
        report["orders"] = [fn["parameterOrders"] for fn in module["functions"] if "parameterOrders" in fn]
        expected_order = {"parameter_0": {"upper": "parameter_1"}, "parameter_1": {"upper": "parameter_0"}}
        if report["orders"] != [expected_order, expected_order]:
            raise RuntimeError("parameter equality lost a direction in KIR")
        report["strictMinima"] = [n for fn in module["functions"] for n in fn.get("parameterMinimums", {}).values()]
        if report["strictMinima"] != ["4294967295", "-128"]:
            raise RuntimeError("strict minimum lost its inclusive bound in KIR")
        unit = work / "generated.cpp"
        unit.write_text(checks.require_success(command("emit", "-executable"), "checked C++ emission"))
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)
        executable = work / "reference"
        checks.require_success(checks.invoke([cxx, "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2",
                                              reference, "-o", executable], cwd=work), "reference build")
        expected = checks.require_success(checks.invoke([executable], cwd=work), "reference output")
        run = command("run", "-cxx", cxx)
        if expected != "42\n" or checks.require_success(run, "pomec run") != expected or "red=0" not in run.stderr:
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
