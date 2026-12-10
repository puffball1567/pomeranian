#!/usr/bin/env python3
"""Verify @nullable results and @nonnull buffer inputs on checked imports."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import runpy
import shutil
import sys
import tempfile


def check_rejections(checks, driver, checker, source, catalog, work):
    program = source.read_text()
    nonnull = "// @nonnull(input)\n"
    nullable = "// @nullable\n"
    cases = (
        ("wrong-input", program.replace(nonnull, "// @nonnull(index)\n"),
         "@nonnull requires the borrowed native pointer"),
        ("empty-input", program.replace('import cpp { SelectEmpty }', nonnull + 'import cpp { SelectEmpty }'),
         "@nonnull requires a nonempty fixed buffer"),
        ("unverified-result", program.replace("// @returns_into(input)\n", ""),
         "@nullable requires a checked @returns_into pointer result"),
        ("source-function", nullable + "function result(): uint64 { return 42 }\n",
         "@nullable requires import cpp"),
        ("duplicate-nullable", nullable + program, "duplicate @nullable annotation"),
        ("duplicate-nonnull", nonnull + program, "duplicate @nonnull annotation"),
    )
    spy = work / "compiler-spy"
    spy.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    spy.chmod(0o700)
    marker = work / "compiler-invoked"
    output = work / "retained.cpp"
    output.write_text("previous artifact\n")

    def reject(name, text, diagnostic, tool=checker, env=None):
        path = work / (name + ".kirsrc")
        path.write_text(text)
        for command in (("emit", "-o", output), ("run", "-cxx", spy)):
            result = checks.invoke([driver, *command, "-cpp-bindings", catalog, "-koichiro", tool, path],
                                   cwd=work, env=env)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr
                    or marker.exists() or output.read_text() != "previous artifact\n"):
                raise RuntimeError(f"{name} did not reject during {command[0]}: {result.stderr}")
        return {"case": name, "diagnostic": diagnostic}

    rejected = [reject(*case) for case in cases]
    proxy = work / "checker-proxy"
    # Modify only the one isolated static control. The compiler is a spy.
    proxy.write_text("""#!/usr/bin/env python3
import json
import os
from pathlib import Path
import subprocess
import sys

args = sys.argv[1:]
tool = os.environ["NULLABILITY_KOICHIRO"]
control = next((Path(a) for a in args if a.endswith("/nullability-control.cpp")), None)
if args[0] != "--format=json" or control is None:
    sys.exit(subprocess.run([tool, *args]).returncode)
if os.environ["REPORT_CHANGE"] == "drop":
    result = subprocess.run([tool, *args], capture_output=True)
    report = json.loads(result.stdout)
    report["findings"] = []
else:
    alternate = control.with_name("missing-nonnull.cpp")
    alternate.write_text(control.read_text().replace("// @nonnull", ""))
    result = subprocess.run([tool, *(str(alternate) if a == str(control) else a for a in args)],
                            capture_output=True)
    report = json.loads(result.stdout)
    assert any(f["code"] == "NULL_DEREF" and "'proven'" in f["message"] for f in report["findings"])
    for item in report["findings"] + report["scope"]:
        item["file"] = str(control)
print(json.dumps(report))
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for name, change in (("missing-null-finding", "drop"), ("ignored-nonnull-marker", "strip")):
        env = dict(os.environ, NULLABILITY_KOICHIRO=str(checker), REPORT_CHANGE=change)
        rejected.append(reject(name, program, "nullability control expected only NULL_DEREF on nullable_pointer",
                               proxy, env))
    return rejected


def verify(root, driver, checker, compiler):
    sys.dont_write_bytecode = True
    scripts = root / "scripts"
    helper = scripts / "verify-koichiro-contracts.py"
    ref_helper = scripts / "verify-koichiro-returns-into.py"
    contracts = runpy.run_path(str(helper))
    reference_scope = runpy.run_path(str(ref_helper))["reference_scope"]
    checks = contracts["load_checks"](root)
    source = root / "examples/koichiro-checks/pointer-nullability.kirsrc"
    catalog = source.parent / "returns-into/bindings.json"
    reference = catalog.with_name("reference.cpp")
    scalar_sample = source.parent / "counted-import"
    paths = (Path(__file__).resolve(), source, catalog, catalog.with_name("adapter.hpp"), reference,
             *(scalar_sample / name for name in ("main.kirsrc", "bindings.json", "adapter.hpp")),
             helper, ref_helper, scripts / "verify-bootstrap.py")
    inputs = {str(p.relative_to(root)): checks.digest(p) for p in paths}
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-pointer-nullability-") as tmp:
        work = Path(tmp)

        def command(*args, program=source):
            return checks.invoke([driver, *args, "-cpp-bindings", catalog, "-koichiro", checker, program], cwd=work)

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        module = json.loads(checks.require_success(command("emit", "-emit", "kir"), "checked KIR"))
        marked = {f["name"]: {"nonnull": f.get("cppNonnull"), "nullable": f.get("cppNullable", False)}
                  for f in module["functions"] if f.get("requireKoichiro")}
        if marked != {"Select": {"nonnull": "input", "nullable": True},
                      "SelectEmpty": {"nonnull": None, "nullable": True}}:
            raise RuntimeError(f"incorrect nullability in KIR: {marked}")
        report["checkedImports"] = marked
        cpp = checks.require_success(command("emit", "-executable"), "checked C++")
        if (cpp.count("const kir_native_input = p0.data(); // @nonnull") != 1
                or "kir_target(p1, kir_native_input, p0.size()); // @nullable" not in cpp
                or "kir_target(p1, nullptr, p0.size()); // @nullable" not in cpp
                or cpp.count("// @nullable") != 2):
            raise RuntimeError("nullability markers did not attach to the generated pointer declarations")
        unit = work / "generated.cpp"
        unit.write_text(cpp)
        report["scope"] = reference_scope(checks, checker, unit, work)
        report["referenceScope"] = reference_scope(checks, checker, reference, work)
        native = work / "reference"
        checks.require_success(checks.invoke([compiler, "-std=c++20", "-Wall", "-Wextra", "-Werror",
                                              "-O2", reference, "-o", native], cwd=work), "handwritten C++ build")
        out = checks.require_success(checks.invoke([native], cwd=work), "handwritten C++ output")
        if out != "42\n" or checks.require_success(command("run", "-cxx", compiler), "pomec run") != out:
            raise RuntimeError("generated result differs from handwritten C++")
        report["stdout"] = out
        report["memory"] = [checks.check_program(compiler, unit, [], work, mode, out)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts["leak_sanitizer"](checks, compiler, unit, work, out))

        asm_command = [compiler, "-std=c++20", "-O2", "-S", unit, "-o", "-"]
        before = checks.require_success(checks.invoke(asm_command, cwd=work), "annotated assembly")
        baseline = work / "without-nullability.kirsrc"
        baseline.write_text(source.read_text().replace("// @nullable\n", "").replace("// @nonnull(input)\n", ""))
        unit.write_text(checks.require_success(command("emit", "-executable", program=baseline), "baseline C++"))
        reference_scope(checks, checker, unit, work)
        after = checks.require_success(checks.invoke(asm_command, cwd=work), "baseline assembly")
        if before != after:
            raise RuntimeError("nullability annotations changed optimized assembly for the comparison fixture")
        report["optimizedAssemblySHA256"] = hashlib.sha256(before.encode()).hexdigest()

        scalar = work / "scalar-result.kirsrc"
        scalar.write_text("// @nonnull(input)\n" + (scalar_sample / "main.kirsrc").read_text().replace(
            'import cpp { Sum, Empty } from "checked"',
            'import cpp { Sum } from "checked"\nimport cpp { Empty } from "checked"'))
        result = checks.invoke([driver, "run", "-cxx", compiler, "-cpp-bindings", scalar_sample / "bindings.json",
                                "-koichiro", checker, scalar], cwd=work)
        scalar_out = checks.require_success(result, "@nonnull without a pointer result")
        if scalar_out != "42\n":
            raise RuntimeError("non-null input changed the ordinary scalar result")
        report["scalarResultStdout"] = scalar_out
        report["rejections"] = check_rejections(checks, driver, checker, source, catalog, work)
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
    args.report.write_text(json.dumps(data, indent=2) + "\n")


if __name__ == "__main__":
    main()
