#!/usr/bin/env python3
"""Exercise pomec build, independent C++ results and native memory checks."""
import argparse
import importlib.util
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile


def load_checks(root):
    spec = importlib.util.spec_from_file_location("bootstrap_checks", root / "scripts/verify-bootstrap.py")
    module = importlib.util.module_from_spec(spec)
    previous = sys.dont_write_bytecode
    sys.dont_write_bytecode = True
    try:
        spec.loader.exec_module(module)
    finally:
        sys.dont_write_bytecode = previous
    return module


def verify(args):
    root, driver, checker = args.root.resolve(), args.driver.resolve(), args.koichiro.resolve()
    checks = load_checks(root)
    cxx = shutil.which(args.cxx)
    if cxx is None or shutil.which("valgrind") is None:
        raise RuntimeError("Clang and Valgrind are required")
    cxx = Path(cxx).absolute()  # Preserve clang++ driver mode.
    frontend = driver.parent / "pomeranian-frontend"
    inputs = [root / "scripts/verify-native-build.py", root / "scripts/verify-bootstrap.py",
              root / checks.REFERENCE]
    inputs += [p for directory in ("examples/quickstart", "examples/native-string-arrays", "examples/native-run")
               for p in sorted((root / directory).rglob("*")) if p.is_file()]
    source_hashes = {p.relative_to(root).as_posix(): checks.digest(p) for p in inputs}
    tools = {name: checks.digest(path) for name, path in
             {"pomec": driver, "frontend": frontend, "koichiro": checker, "cxx": cxx}.items()}
    report = {"schemaVersion": 2, "profile": "linux/amd64-hosted-native-build",
              "toolSHA256": tools, "sourceFiles": source_hashes, "examples": [], "runChecks": []}
    with tempfile.TemporaryDirectory(prefix="pomec-native-smoke-") as scratch:
        work = Path(scratch)
        native = work / "native snapshot"
        native.mkdir()
        for name in ("api.hpp", "selections.json"):
            shutil.copy2(root / "examples/native-string-arrays" / name, native / name)
        header = work / "native-api.cpp"
        header.write_text((native / "api.hpp").read_text().replace("#pragma once\n", ""))
        report["nativeHeader"] = checks.gate(checker, header, [native], work)
        reference, report["referenceKoichiro"] = checks.build_reference(root, checker, cxx, [native], work)
        catalog = work / "bindings.json"
        bindings = args.bindings.resolve()
        catalog.write_text(checks.require_success(checks.invoke(
            [bindings, "-plan", native / "selections.json", "-I", native], cwd=work), "binding discovery"))
        report["toolSHA256"]["bindings"] = checks.digest(bindings)
        cases = [("quickstart", "examples/quickstart/main.kirsrc", []),
                 ("modules", "examples/quickstart/modules.kirsrc", []),
                 ("native-strings", "examples/native-string-arrays/main.kirsrc", ["-cpp-bindings", catalog])]
        output = work / "application with spaces"
        for name, source, options in cases:
            expected = checks.require_success(checks.invoke([reference, name], cwd=work), "C++ reference")
            if expected != "42\n":
                raise RuntimeError("unexpected independent result")
            entry = {"name": name, "source": source, "cppStdout": expected, "builds": [], "executions": []}
            for optimize in (0, 2):
                # Filename-first ordering also exercises the build CLI parser.
                built = checks.invoke([driver, "build", root / source, "-o", output,
                                       "-koichiro", checker, "-cxx", cxx, "-O", str(optimize),
                                       *options, "-I", native, "-L", native, "-l", "m"], cwd=work)
                checks.require_success(built, "pomec build")
                summaries = [s for s in built.stderr.splitlines() if s.startswith("koichiro positive control passed;")]
                if built.stdout or len(summaries) != 1:
                    raise RuntimeError("native build did not complete its mandatory checker gate")
                entry["builds"].append({"optimization": optimize, "binarySHA256": checks.digest(output), "koichiro": summaries[0]})
                for valgrind in (False, True):
                    command = [output]
                    mode = ("valgrind-" if valgrind else "native-") + "O" + str(optimize)
                    if valgrind:
                        command = ["valgrind", "--error-exitcode=99", "--leak-check=full",
                                   "--show-leak-kinds=all", "--errors-for-leak-kinds=all", output]
                    ran = checks.invoke(command, cwd=work)
                    if checks.require_success(ran, mode) != expected:
                        raise RuntimeError("native/C++ result mismatch")
                    result = {"mode": mode, "stdout": ran.stdout, "exit": ran.returncode}
                    if valgrind:
                        if ("in use at exit: 0 bytes in 0 blocks" not in ran.stderr
                                or "ERROR SUMMARY: 0 errors" not in ran.stderr):
                            raise RuntimeError("Valgrind did not establish clean memory results")
                        result["memory"] = [s.split("==", 2)[-1].strip() for s in ran.stderr.splitlines()
                                            if any(k in s for k in ("in use at exit:", "total heap usage:", "ERROR SUMMARY:"))]
                    elif ran.stderr:
                        raise RuntimeError("native program produced diagnostics")
                    entry["executions"].append(result)
                run_temp = work / (name + "-run-O" + str(optimize))
                run_temp.mkdir()
                run_env = os.environ.copy()
                run_env["TMPDIR"] = str(run_temp)
                ran = checks.invoke([driver, "run", root / source, "-koichiro", checker,
                                     "-cxx", cxx, "-O", str(optimize), *options,
                                     "-I", native, "--", "literal argument", "--help"], cwd=work, env=run_env)
                if checks.require_success(ran, "pomec run") != expected or list(run_temp.iterdir()):
                    raise RuntimeError("run result mismatch or retained temporary binary")
                report["runChecks"].append({"name": name, "optimization": optimize,
                                            "stdout": ran.stdout, "exit": ran.returncode, "scratch": "empty"})
            unit = work / (name + ".cpp")
            unit.write_text(checks.require_success(checks.invoke(
                [driver, "-koichiro", checker, "-I", native, *options, "-executable", root / source], cwd=work), "public source generation"))
            entry["generatedKoichiro"] = checks.gate(checker, unit, [native], work)
            entry["cppSHA256"] = checks.digest(unit)
            for mode in ("asan-O0", "asan-O2"):
                result = checks.check_program(cxx, unit, [native], work, mode, expected)
                entry["executions"].append(result)
            report["examples"].append(entry)
            print(name + ": build O0/O2, independent C++, ASan/UBSan, full Valgrind passed", flush=True)
        io_native = work / "run IO header"
        io_native.mkdir()
        for name in ("api.hpp", "selections.json"):
            shutil.copy2(root / "examples/native-run" / name, io_native / name)
        io_header = work / "run-io.cpp"
        io_header.write_text((io_native / "api.hpp").read_text().replace("#pragma once\n", ""))
        report["runHeader"] = checks.gate(checker, io_header, [io_native], work)
        io_catalog = work / "run-io.bindings.json"
        io_catalog.write_text(checks.require_success(checks.invoke(
            [bindings, "-plan", io_native / "selections.json", "-I", io_native], cwd=work), "run IO discovery"))
        for name, source, text in [("stdin-character", "read.kirsrc", "A"), ("exit-seven", "exit.kirsrc", "")]:
            expected = subprocess.run([str(reference), name], cwd=work, input=text, capture_output=True, text=True, timeout=90)
            run_temp = work / (name + "-run-scratch")
            run_temp.mkdir()
            env = os.environ.copy()
            env["TMPDIR"] = str(run_temp)
            command = [driver, "run", root / "examples/native-run" / source,
                       "-koichiro", checker, "-cxx", cxx, "-cpp-bindings", io_catalog, "-I", io_native]
            ran = subprocess.run(list(map(str, command)), cwd=work, env=env, input=text,
                                 capture_output=True, text=True, timeout=90)
            if (ran.returncode != expected.returncode or ran.stdout != expected.stdout
                    or (expected.stderr and not ran.stderr.endswith(expected.stderr))
                    or "program exited with status" in ran.stderr or list(run_temp.iterdir())):
                raise RuntimeError("native run I/O or exit code differs from handwritten C++")
            report["runChecks"].append({"name": name, "stdout": ran.stdout, "exit": ran.returncode,
                                        "cppStdout": expected.stdout, "cppExit": expected.returncode,
                                        "programStderr": expected.stderr, "scratch": "empty"})
        retained = checks.digest(output)
        invalid = work / "invalid.kirsrc"
        invalid.write_text("function result(): int64 { return true; }")
        failed = checks.invoke([driver, "build", "-o", output, "-koichiro", checker, invalid], cwd=work)
        if failed.returncode != 1 or failed.stdout or checks.digest(output) != retained:
            raise RuntimeError("invalid source replaced the previous executable")
        env = os.environ.copy()
        missing_checker = work / "missing-koichiro"
        failed = checks.invoke([driver, "build", "-koichiro", missing_checker, "-o", output, root / cases[0][1]], cwd=work, env=env)
        if (failed.returncode != 1 or failed.stdout or str(missing_checker) not in failed.stderr
                or checks.digest(output) != retained):
            raise RuntimeError("missing checker replaced the previous executable")
        if list(work.glob(".pomec-build-*")):
            raise RuntimeError("native build scratch leaked")
        report["diagnostics"] = {"invalidSource": "rejected-retained-output", "missingKoichiro": "rejected-retained-output"}
        run_temp = work / "failed-run-scratch"
        run_temp.mkdir()
        env["TMPDIR"] = str(run_temp)
        for name, options in [("invalidRunSource", ["-koichiro", checker, invalid]),
                              ("missingRunKoichiro", ["-koichiro", missing_checker, root / cases[0][1]])]:
            failed = checks.invoke([driver, "run", *options], cwd=work, env=env)
            if failed.returncode != 1 or failed.stdout or list(run_temp.iterdir()):
                raise RuntimeError("failed run executed or retained a temporary binary")
            report["diagnostics"][name] = "rejected-empty-scratch"
    if source_hashes != {p.relative_to(root).as_posix(): checks.digest(p) for p in inputs}:
        raise RuntimeError("verification inputs changed")
    for name, path in {"pomec": driver, "frontend": frontend, "koichiro": checker, "cxx": cxx, "bindings": args.bindings.resolve()}.items():
        if report["toolSHA256"][name] != checks.digest(path):
            raise RuntimeError("verification tool changed")
    return report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parent.parent)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--bindings", type=Path, required=True)
    parser.add_argument("--cxx", default="clang++")
    parser.add_argument("--report", type=Path, required=True)
    args = parser.parse_args()
    if os.uname().sysname != "Linux" or os.uname().machine != "x86_64":
        parser.error("this verification profile requires Linux x86_64")
    args.report.write_text(json.dumps(verify(args), indent=2) + "\n")


if __name__ == "__main__":
    main()
