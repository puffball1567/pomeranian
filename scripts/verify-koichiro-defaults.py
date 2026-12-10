#!/usr/bin/env python3
"""Verify preserved contracts and evaluation order for default arguments."""
import argparse
import importlib.util
import json
from pathlib import Path
import shutil
import sys
import tempfile


def helpers(root):
    path = root / "scripts/verify-koichiro-contracts.py"
    spec = importlib.util.spec_from_file_location("contracts_checks", path)
    module = importlib.util.module_from_spec(spec)
    sys.dont_write_bytecode = True
    spec.loader.exec_module(module)
    return module, module.load_checks(root)


def rejected_cases(checks, driver, checker, work):
    cases = [
        ("bad-literal-default", "\n// @invariant(n >= 10)\nfunction f(n:int64=9):int64{return n;}"
         "function result():int64{return f();}", "INVARIANT_NOT_MAINTAINED"),
        ("bad-supplied-minimum", "\n// @invariant(n >= 10)\nfunction f(n:int64,extra:int64=1):int64{return n+extra;}"
         "function result():int64{return f(9);}", "INVARIANT_NOT_MAINTAINED"),
        ("bad-projected-minimum", "\n// @invariant(n >= 3)\n\n// @invariant(copy >= 7)\n"
         "function f(n:int64,copy:int64=n):int64{return copy;}function result():int64{return f(6);}",
         "INVARIANT_NOT_MAINTAINED"),
        ("bad-projected-order", "\n// @invariant(start <= end)\n"
         "function f(start:int64,limit:int64,end:int64=limit):int64{return end-start;}"
         "function result():int64{return f(9,8);}", "INVARIANT_NOT_MAINTAINED"),
        ("bad-supplied-equality", "\n// @invariant(a == b)\nfunction f(a:int64,b:int64,pad:int64=0):int64{return a+b+pad;}"
         "function result():int64{return f(9,8);}", "INVARIANT_NOT_MAINTAINED"),
        ("collapsed-strict-order", "\n// @invariant(a < b)\nfunction f(a:int64,b:int64=a):int64{return a;}"
         "function result():int64{return f(1);}", "INVARIANT_NOT_MAINTAINED"),
        ("opaque-default", "function compute(x:int64):int64{return x-2;}"
         "\n// @invariant(guess >= 0)\nfunction f(x:int64,guess:int64=compute(x)):int64{return guess;}"
         "function result():int64{return f(1);}", "INVARIANT_NOT_MAINTAINED"),
        ("explicit-overrides-default", "\n// @invariant(n >= 10)\nfunction f(n:int64=11):int64{return n;}"
         "function result():int64{return f(9);}", "INVARIANT_NOT_MAINTAINED"),
        ("unknown-parameter", "\n// @invariant(other >= 1)\nfunction f(n:int64=11):int64{return n;}"
         "function result():int64{return f();}", "unknown parameter"),
        ("variadic-contract", "\n// @invariant(n >= 1)\nfunction f(n:int64=11,...extra:Array<int64>):int64{return n;}"
         "function result():int64{return f();}", "requires a private nongeneric function with fixed parameters"),
    ]
    compiler = work / "compiler-spy"
    compiler.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    compiler.chmod(0o700)
    marker = work / "compiler-invoked"
    output = work / "retained.cpp"
    output.write_text("previous artifact\n")
    result = []
    for name, source, diagnostic in cases:
        path = work / (name + ".kirsrc")
        path.write_text(source + "\n")
        for command in (["emit", "-o", output], ["run", "-cxx", compiler]):
            run = checks.invoke([driver, *command, "-koichiro", checker, path], cwd=work)
            if (run.returncode != 1 or run.stdout or diagnostic not in run.stderr or marker.exists()
                    or output.read_text() != "previous artifact\n"):
                raise RuntimeError(f"{name} did not reject during {command[0]}: {run.stderr}")
        result.append({"case": name, "diagnostic": diagnostic, "commands": ["emit", "run"]})
    return result


def check_adapters(module):
    functions = {fn["name"]: fn for fn in module["functions"]}
    expected = {
        "$default_folded_1": {"parameterMinimums": {"parameter_0": "7"}},
        "$default_width_2": {"parameterOrders": {"parameter_0": {"upper": "parameter_1"}}},
        "$default_score_3": {"parameterOrders": {"parameter_1": {"upper": "parameter_2"},
                                                "parameter_2": {"upper": "parameter_1"}}},
    }
    for name, fields in expected.items():
        for field, value in fields.items():
            if functions[name][field] != value:
                raise RuntimeError(f"{name} lost {field}")
    pair = functions["$default_pair_0"]["body"][-1]["value"]
    if [(arg["op"], arg.get("value")) for arg in pair["arguments"]] != [("constant", "6"), ("constant", "6")]:
        raise RuntimeError("aliased default did not forward the checked literal")
    return expected


def verify(root, driver, checker, cxx):
    contracts, checks = helpers(root)
    source = root / "examples/koichiro-checks/default-contracts.kirsrc"
    reference = source.with_name("default-contracts-reference.cpp")
    files = [source, reference, *(root / "scripts" / name for name in (
        "verify-koichiro-defaults.py", "verify-koichiro-contracts.py", "verify-bootstrap.py",
    ))]
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": cxx}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": {str(p.relative_to(root)): checks.digest(p) for p in files},
              "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-default-contracts-verification-") as scratch:
        work = Path(scratch)

        def command(*args):
            return checks.invoke([driver, *args, "-koichiro", checker, source], cwd=work)

        report["koichiroVersion"] = checks.require_success(
            checks.invoke([checker, "--version"], cwd=work), "Koichiro version").strip()
        module = json.loads(checks.require_success(command("emit", "-emit", "kir"), "KIR transport"))
        report["adapters"] = check_adapters(module)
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
