#!/usr/bin/env python3
"""Verify Pomeranian source function contracts with Koichiro and native tools."""
import argparse
import importlib.util
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile


def load_checks(root):
    spec = importlib.util.spec_from_file_location("bootstrap_checks", root / "scripts/verify-bootstrap.py")
    checks = importlib.util.module_from_spec(spec)
    sys.dont_write_bytecode = True
    spec.loader.exec_module(checks)
    return checks


def rejected_cases(checks, driver, checker, work):
    min_function = "\n// @invariant(value >= 2)\nfunction positive(value:int64):int64{return value;}"
    must_function = "\n// @must_use\nfunction status(value:int64=42):int64{return value;}"
    (work / "status-provider.kirsrc").write_text(
        "\n// @must_use\nexport function readStatus(value:int64=42):int64{return value;}\n"
    )
    cases = [
        ("unused-result", must_function + "function result():int64{status(42);return 0;}", "@must_use result"),
        ("unused-default-result", must_function + "function result():int64{status();return 0;}", "@must_use result"),
        ("unused-imported-result", 'import {readStatus as status} from "./status-provider.kirsrc";'
         "function result():int64{status();return 0;}", "@must_use result"),
        ("result-erasing-callback", must_function +
         "function result():int64{const callback:(value:int64)=>int64=status;return callback(42);}",
         "cannot preserve @must_use"),
        ("below-minimum", min_function + "function result():int64{return positive(1);}", "INVARIANT_NOT_MAINTAINED"),
        ("unproved-minimum", min_function + "function probe(value:int64):int64{return positive(value);}"
         "function result():int64{return probe(42);}", "INVARIANT_NOT_MAINTAINED"),
        ("changed-bounded-parameter", min_function + "\n// @invariant(value >= 2)\n"
         "function probe(value:int64):int64{value=1;return positive(value);}"
         "function result():int64{return probe(42);}", "UNGUARDED_INVARIANT_WRITE"),
        ("escaping-source-error", "function signal():void{throw 1;} \n// @nothrow\nfunction forward():void{signal();}"
         "function result():int64{try{forward();return 0;}catch(error){return error;}}", "@nothrow function can propagate"),
        ("void-result-contract", "\n// @must_use\nfunction ping():void{}function result():int64{return 42;}",
         "@must_use requires a nonvoid result"),
        ("wrong-minimum-type", "\n// @invariant(value >= 2)\nfunction probe(value:boolean):boolean{return value;}"
         "function result():int64{return 42;}", "@invariant requires a supported by-value fixed-width integer parameter"),
        ("deferred-minimum", "\n// @invariant(value >= 2)\nfunction probe(value:int64):void{}"
         "function result():int64{defer probe(1);return 42;}", "defer cannot preserve @invariant"),
    ]
    compiler = work / "unexpected-compiler"
    marker = work / "native-invoked"
    compiler.write_text('#!/bin/sh\n: > "${0%/*}/native-invoked"\nexit 91\n')
    compiler.chmod(0o700)
    output = work / "retained.cpp"
    output.write_text("existing artifact\n")
    report = []
    for name, source, diagnostic in cases:
        path = work / (name + ".kirsrc")
        path.write_text(source + "\n")
        for command in (["emit", "-o", output], ["run", "-cxx", compiler]):
            result = checks.invoke([driver, *command, "-koichiro", checker, path], cwd=work)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr or marker.exists()
                    or output.read_text() != "existing artifact\n"):
                raise RuntimeError(f"{name} did not stop {command[0]} before native work: {result.stderr}")
        report.append({"case": name, "diagnostic": diagnostic, "commands": ["emit", "run"]})
    return report


def public_contracts(checks, driver, checker, cxx, work):
    source = work / "api.kirsrc"
    source.write_text(
        "\n// @must_use\nexport function resultCode():int64{return 20;}\n"
        "\n// @must_use\nexport c function cResultCode():int64{return 22;}\n"
    )
    output = {}
    artifacts = [("api.cpp", []), ("api.hpp", ["-header"]), ("api.h", ["-cabi-header"])]
    for filename, extra in artifacts:
        args = [driver, "emit", "-library", "api", "-koichiro", checker, *extra, "-o", work / filename, source]
        checks.require_success(checks.invoke(args, cwd=work), "contract library emission")
        text = (work / filename).read_text()
        if "// @must_use" not in text or "[[nodiscard]]" not in text:
            raise RuntimeError(f"{filename} lost the public result contract")
        output[filename] = checks.digest(work / filename)
    client = work / "client.cpp"
    client.write_text(
        '// @koichiro\n#include "api.hpp"\n#include "api.h"\n'
        "int main() { return api::resultCode() + cResultCode() == 42 ? 0 : 1; }\n"
        "// @koichiro\n// @spatial\n// @initcheck\n"
    )
    for unit in (work / "api.cpp", client):
        checks.gate(checker, unit, [], work)
    args = [cxx, "-std=c++20", "-Wall", "-Wextra", "-Werror", work / "api.cpp", client, "-o", work / "client"]
    checks.require_success(checks.invoke(args, cwd=work), "contract library link")
    checks.require_success(checks.invoke([work / "client"], cwd=work), "contract library client")
    # C ABI clients may also consume the generated include with a C compiler.
    checks.require_success(checks.invoke(
        [cxx, "-x", "c", "-std=c11", "-fsyntax-only", work / "api.h"], cwd=work), "C ABI header")
    return output


def leak_sanitizer(checks, cxx, unit, work, expected):
    binary = work / "generated-lsan"
    args = [cxx, "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2", "-g",
            "-fsanitize=leak", "-fno-pie", "-no-pie", unit, "-o", binary]
    checks.require_success(checks.invoke(args, cwd=work), "LeakSanitizer compilation")
    result = checks.invoke([binary], cwd=work, env=dict(os.environ, LSAN_OPTIONS="exitcode=23"))
    if result.returncode and "LeakSanitizer does not work under ptrace" in result.stderr:
        return {"mode": "lsan-O2", "status": "skipped", "reason": "LeakSanitizer blocked by ptrace"}
    if checks.require_success(result, "LeakSanitizer") != expected or result.stderr:
        raise RuntimeError("LeakSanitizer result differs from the C++ reference or contains diagnostics")
    return {"mode": "lsan-O2", "exit": result.returncode, "stdout": result.stdout}


def frontend_memcheck(checks, frontend, source, work):
    args = ["valgrind", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=all",
            "--errors-for-leak-kinds=all", frontend, "--source-file", source]
    result = checks.invoke(args, cwd=work)
    json.loads(checks.require_success(result, "frontend Valgrind"))
    keys = ("in use at exit: 0 bytes in 0 blocks", "ERROR SUMMARY: 0 errors")
    if any(key not in result.stderr for key in keys):
        raise RuntimeError("frontend Valgrind did not establish a clean exit")
    return {"exit": result.returncode, "memory": [
        line.split("==", 2)[-1].strip() for line in result.stderr.splitlines() if any(key in line for key in keys)
    ]}


def verify(root, driver, checker, cxx):
    checks = load_checks(root)
    source = root / "examples/koichiro-checks/contracts.kirsrc"
    oracle = source.with_name("contracts-reference.cpp")
    paths = [source, oracle, root / "scripts/verify-bootstrap.py", root / "scripts/verify-koichiro-contracts.py"]
    inputs = {str(p.relative_to(root)): checks.digest(p) for p in paths}
    tools = {"pomec": driver, "frontend": driver.parent / "pomeranian-frontend", "koichiro": checker, "cxx": cxx}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-contract-verification-") as scratch:
        work = Path(scratch)

        def emit(*flags):
            command = [driver, "emit", "-koichiro", checker, *flags, source]
            return checks.require_success(checks.invoke(command, cwd=work), "contract emission")

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "Koichiro version").strip()
        m = json.loads(emit("-emit", "kir"))
        report["transported"] = {
            "mustUseResult": sum(f.get("mustUseResult", False) for f in m["functions"]),
            "noSourceThrow": sum(f.get("noSourceThrow", False) for f in m["functions"]),
            "parameterMinimums": sum(len(f.get("parameterMinimums", {})) for f in m["functions"]),
        }
        if report["transported"] != {"mustUseResult": 3, "noSourceThrow": 1, "parameterMinimums": 3}:
            raise RuntimeError("KIR lost contracts declared on functions or derived default adapters")
        unit = work / "generated.cpp"
        unit.write_text(emit("-executable"))
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, oracle, [], work)
        reference = work / "cpp-reference"
        checks.require_success(checks.invoke([cxx, "-std=c++20", "-O2", oracle, "-o", reference], cwd=work),
                               "handwritten C++ build")
        expected = checks.require_success(checks.invoke([reference], cwd=work), "handwritten C++ output")
        run = checks.invoke([driver, "run", "-cxx", cxx, "-koichiro", checker, source], cwd=work)
        if checks.require_success(run, "Pomeranian result") != expected or "red=0" not in run.stderr:
            raise RuntimeError("Pomeranian behavior differs from the checked C++ reference")
        report["stdout"] = expected
        report["memory"] = [checks.check_program(cxx, unit, [], work, mode, expected)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(leak_sanitizer(checks, cxx, unit, work, expected))
        report["frontendMemcheck"] = frontend_memcheck(checks, tools["frontend"], source, work)
        report["rejections"] = rejected_cases(checks, driver, checker, work)
        report["publicArtifacts"] = public_contracts(checks, driver, checker, cxx, work)
    if any(checks.digest(root / name) != expected for name, expected in inputs.items()):
        raise RuntimeError("verification inputs changed")
    if any(checks.digest(path) != hashes[name] for name, path in tools.items()):
        raise RuntimeError("verification tools changed")
    return report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    args = parser.parse_args()
    root = Path(__file__).resolve().parent.parent
    data = verify(root, args.driver.resolve(), args.koichiro.resolve(), Path(shutil.which("clang++")).absolute())
    args.report.write_text(json.dumps(data, indent=2) + "\n")


if __name__ == "__main__":
    main()
