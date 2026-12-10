#!/usr/bin/env python3
"""Verify relational and signed lower-bound contracts through the compiler CLI."""
import argparse
import importlib.util
import json
from pathlib import Path
import shutil
import sys
import tempfile


def load_contract_checks(root):
    path = root / "scripts/verify-koichiro-contracts.py"
    spec = importlib.util.spec_from_file_location("contract_checks", path)
    module = importlib.util.module_from_spec(spec)
    sys.dont_write_bytecode = True
    spec.loader.exec_module(module)
    return module


def rejected_cases(checks, driver, koichiro, work):
    order = "\n// @invariant(lo <= hi)\nfunction width(lo:int64,hi:int64):int64{return hi-lo;}"
    strict = "\n// @invariant(lo < hi)\nfunction width(lo:int64,hi:int64):int64{return hi-lo;}"
    cases = [
        ("reversed-literals", order + "function result():int64{return width(9,2);}",
         "INVARIANT_NOT_MAINTAINED"),
        ("strict-equality", strict + "function result():int64{return width(9,9);}",
         "INVARIANT_NOT_MAINTAINED"),
        ("reversed-strict", "\n// @invariant(hi > lo)\nfunction width(lo:int64,hi:int64):int64{return hi-lo;}"
         "function result():int64{return width(9,9);}", "INVARIANT_NOT_MAINTAINED"),
        ("missing-comparison", order + "function call(lo:int64,hi:int64):int64{return width(lo,hi);}"
         "function result():int64{return call(2,9);}", "INVARIANT_NOT_MAINTAINED"),
        ("strict-under-inclusive-guard", strict + "function call(lo:int64,hi:int64):int64{"
         "if(lo<=hi){return width(lo,hi);}return 0;}function result():int64{return call(2,2);}",
         "INVARIANT_NOT_MAINTAINED"),
        ("changed-guard-operand", order + "function call(lo:int64,hi:int64):int64{"
         "if(lo<=hi){hi=0;return width(lo,hi);}return 0;}function result():int64{return call(2,9);}",
         "a relational argument is reassigned"),
        ("changed-contract-operand", "\n// @invariant(lo <= hi)\nfunction width(lo:int64,hi:int64):int64{"
         "hi=0;return hi-lo;}function result():int64{return width(2,9);}", "must not be reassigned"),
        ("callback-erasure", order + "function result():int64{"
         "const fn:(lo:int64,hi:int64)=>int64=width;return fn(2,9);}", "cannot preserve @must_use or @invariant"),
        ("unknown-bound", "\n// @invariant(lo <= last)\nfunction width(lo:int64,hi:int64):int64{return hi-lo;}"
         "function result():int64{return width(2,9);}", "unknown parameter"),
        ("wrong-bound-type", "\n// @invariant(lo <= hi)\nfunction width(lo:int64,hi:boolean):int64{return lo;}"
         "function result():int64{return width(2,true);}", "relation requires supported by-value fixed-width integer parameters"),
        ("below-signed-minimum", "\n// @invariant(value >= -2)\nfunction echo(value:int64):int64{return value;}"
         "function result():int64{return echo(-3);}", "INVARIANT_NOT_MAINTAINED"),
    ]
    spy = work / "compiler-spy"
    spy.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    spy.chmod(0o700)
    marker = work / "compiler-invoked"
    output = work / "previous.cpp"
    output.write_text("previous artifact\n")
    results = []
    for name, source, diagnostic in cases:
        path = work / (name + ".kirsrc")
        path.write_text(source + "\n")
        for command in (["emit", "-o", output], ["run", "-cxx", spy]):
            result = checks.invoke([driver, *command, "-koichiro", koichiro, path], cwd=work)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr or marker.exists()
                    or output.read_text() != "previous artifact\n"):
                raise RuntimeError(f"{name} did not reject during {command[0]}: {result.stderr}")
        results.append({"case": name, "diagnostic": diagnostic, "commands": ["emit", "run"]})
    return results


def verify(root, driver, koichiro, cxx):
    contracts = load_contract_checks(root)
    checks = contracts.load_checks(root)
    source = root / "examples/koichiro-checks/relations.kirsrc"
    reference = source.with_name("relations-reference.cpp")
    inputs = [source, reference, root / "scripts/verify-koichiro-relations.py",
              root / "scripts/verify-koichiro-contracts.py", root / "scripts/verify-bootstrap.py"]
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": koichiro, "cxx": cxx}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": {str(p.relative_to(root)): checks.digest(p) for p in inputs},
              "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-relations-") as scratch:
        work = Path(scratch)

        def command(*args, phase):
            return checks.require_success(checks.invoke([driver, *args, "-koichiro", koichiro, source], cwd=work), phase)

        report["koichiroVersion"] = checks.require_success(
            checks.invoke([koichiro, "--version"], cwd=work), "Koichiro version").strip()
        transported = json.loads(command("emit", "-emit", "kir", phase="KIR transport"))
        contracts_ir = [order for fn in transported["functions"]
                        for order in fn.get("parameterOrders", {}).values()]
        minima = [bound for fn in transported["functions"]
                  for bound in fn.get("parameterMinimums", {}).values()]
        report["transported"] = {"inclusive": sum(not order.get("strict", False) for order in contracts_ir),
                                 "strict": sum(order.get("strict", False) for order in contracts_ir),
                                 "minima": minima}
        if report["transported"] != {"inclusive": 2, "strict": 2, "minima": ["-2", "-2147483648"]}:
            raise RuntimeError("source invariants did not reach KIR")
        unit = work / "generated.cpp"
        unit.write_text(command("emit", "-executable", phase="checked C++ emission"))
        report["scope"] = checks.gate(koichiro, unit, [], work)
        report["referenceScope"] = checks.gate(koichiro, reference, [], work)
        native = work / "reference"
        checks.require_success(checks.invoke([cxx, "-std=c++20", "-O2", reference, "-o", native], cwd=work),
                               "reference build")
        expected = checks.require_success(checks.invoke([native], cwd=work), "reference output")
        run = checks.invoke([driver, "run", "-cxx", cxx, "-koichiro", koichiro, source], cwd=work)
        if checks.require_success(run, "pomec run") != expected or "red=0" not in run.stderr:
            raise RuntimeError("Pomeranian output differs from independent C++")
        report["stdout"] = expected
        report["memory"] = [checks.check_program(cxx, unit, [], work, mode, expected)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts.leak_sanitizer(checks, cxx, unit, work, expected))
        report["frontendMemcheck"] = contracts.frontend_memcheck(checks, tools["frontend"], source, work)
        report["rejections"] = rejected_cases(checks, driver, koichiro, work)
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
