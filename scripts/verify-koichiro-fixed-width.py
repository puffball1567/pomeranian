#!/usr/bin/env python3
"""Verify fixed-width integer contracts through KIR, Koichiro and native execution."""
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
    return module, module.load_checks(root)


def rejected_cases(checks, driver, checker, work):
    minimum = "\n// @invariant(value >= -2)\nfunction minimum(value:int8):int8{return value;}"
    entry = "function result():int64{return 42;}"
    cases = [
        ("below-int8-range", "\n// @invariant(value >= -129)\nfunction f(value:int8):int8{return value;}" + entry,
         "outside i8"),
        ("negative-unsigned-bound", "\n// @invariant(value >= -1)\nfunction f(value:uint8):uint8{return value;}" + entry,
         "outside u8"),
        ("above-uint32-range", "\n// @invariant(value >= 4294967296)\nfunction f(value:uint32):uint32{return value;}" + entry,
         "outside u32"),
        ("uint64-contract", "\n// @invariant(value >= 0)\nfunction f(value:uint64):uint64{return value;}" + entry,
         "supported by-value fixed-width integer"),
        ("mixed-integer-types", "\n// @invariant(a < b)\nfunction f(a:int16,b:uint16):int16{return a;}" + entry,
         "same integer type"),
        ("below-int8-minimum", minimum + "function result():int8{return minimum(-3);}", "INVARIANT_NOT_MAINTAINED"),
        ("below-uint32-minimum", "\n// @invariant(value >= 4294967294)\nfunction f(value:uint32):uint32{return value;}"
         "function result():uint32{return f(2147483648);}", "INVARIANT_NOT_MAINTAINED"),
        ("strict-uint16-equality", "\n// @invariant(start < end)\nfunction f(start:uint16,end:uint16):uint16{return start;}"
         "function result():uint16{return f(65535,65535);}", "INVARIANT_NOT_MAINTAINED"),
        ("bad-int8-assignment", "\n// @invariant(value >= -2)\nfunction f(value:int8):int8{\n// @maintains\nvalue=-3;return value;}"
         "function result():int8{return f(0);}", "INVARIANT_NOT_MAINTAINED"),
        ("stale-parameter", minimum + "function stale(value:int8):int8{if(value>=-2){value=-3;"
         "const copy=value;return minimum(copy);}return value;}function result():int8{return stale(0);}",
         "INVARIANT_NOT_MAINTAINED"),
        ("stale-local", minimum + "function stale(initial:int8):int8{let value=initial;if(value>=-2){value=-3;"
         "const copy=value;return minimum(copy);}return value;}function result():int8{return stale(0);}",
         "INVARIANT_NOT_MAINTAINED"),
        ("direct-field-proof", minimum + "type Cell={value:int8};function stale(value:int8):int8{"
         "let cell:Cell={value:value};if(cell.value>=-2){cell.value=-3;return minimum(cell.value);}return value;}"
         "function result():int8{return stale(0);}", "requires a fitting integer literal or a guarded binding"),
    ]
    compiler = work / "compiler-spy"
    compiler.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    compiler.chmod(0o700)
    marker = work / "compiler-invoked"
    output = work / "retained.cpp"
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
    contracts, checks = load_contract_checks(root)
    source = root / "examples/koichiro-checks/fixed-width-contracts.kirsrc"
    reference = source.with_name("fixed-width-contracts-reference.cpp")
    inputs = [source, reference, *(root / "scripts" / name for name in (
        "verify-koichiro-fixed-width.py", "verify-koichiro-contracts.py", "verify-bootstrap.py",
    ))]
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": cxx}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": {str(p.relative_to(root)): checks.digest(p) for p in inputs},
              "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-fixed-width-verification-") as scratch:
        work = Path(scratch)

        def command(*args):
            return checks.invoke([driver, *args, "-koichiro", checker, source], cwd=work)

        report["koichiroVersion"] = checks.require_success(
            checks.invoke([checker, "--version"], cwd=work), "Koichiro version").strip()
        module = json.loads(checks.require_success(command("emit", "-emit", "kir"), "KIR transport"))
        report["contractTypes"] = sorted({param["type"] for fn in module["functions"]
                                          if fn.get("parameterMinimums") or fn.get("parameterOrders")
                                          for param in fn["parameters"]})
        if report["contractTypes"] != ["i16", "i32", "i8", "u16", "u32", "u8"]:
            raise RuntimeError("fixed-width types did not survive KIR transport")
        unit = work / "generated.cpp"
        unit.write_text(checks.require_success(command("emit", "-executable"), "checked C++ emission"))
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)
        executable = work / "reference"
        checks.require_success(checks.invoke([cxx, "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2", reference,
                                              "-o", executable], cwd=work), "reference build")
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
