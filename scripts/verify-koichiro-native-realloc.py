#!/usr/bin/env python3
"""Verify annotated C++ realloc without relying on the annotation as a vouch."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shlex
import shutil
import tempfile


MARKER = "/* @realloc */"
RESIZE = "unsigned char* grown = (unsigned char*)realloc(storage, 2);"
EARLY_USE = " *storage = 0;"


def rejection_cases(checks, driver, checker, fixture, work):
    catalog = work / "bindings.json"
    shutil.copyfile(fixture / catalog.name, catalog)
    program = (fixture / "main.kirsrc").read_text()
    header = (fixture / "adapter.hpp").read_text()
    native = work / "adapter.hpp"
    retained = work / "retained.cpp"
    retained.write_text("existing output\n")
    compiler = work / "compiler-spy"
    compiler.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    compiler.chmod(0o700)

    def reject(name, source, adapter, diagnostic, tool=checker, env=None):
        path = work / (name + ".kirsrc")
        path.write_text(source)
        native.write_text(adapter)
        for args in (("emit", "-o", retained), ("run", "-cxx", compiler)):
            result = checks.invoke([driver, *args, "-cpp-bindings", catalog, "-koichiro", tool, path],
                                   cwd=work, env=env)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr
                    or (work / "compiler-invoked").exists() or retained.read_text() != "existing output\n"):
                raise RuntimeError(f"{name} did not reject {args[0]} before compilation: {result.stderr}")
        return {"case": name, "diagnostic": diagnostic, "commands": ["emit", "run"]}

    cases = (
        ("same-destination", program.replace("storage: grown", "storage: storage"), header,
         "@realloc requires a distinct result pointer"),
        ("wrong-destination", program.replace("storage: grown", "storage: other"), header, "fresh result other"),
        ("zero-bytes", program, header.replace("realloc(storage, 2)", "realloc(storage, 0)"),
         "requires positive decimal byte counts"),
        ("zero-allocation", program, header.replace("malloc(1)", "malloc(0)"), "requires positive decimal byte counts"),
        ("oversized", program, header.replace("realloc(storage, 2)", "realloc(storage, 2147483648)"),
         "fitting a signed 32-bit integer"),
        ("native-vouch", program, header.replace(RESIZE, RESIZE + " " + MARKER),
         "must declare @realloc at the Pomeranian import"),
        ("unsettled-owner", program, header.replace(RESIZE, RESIZE + EARLY_USE), "REALLOC_UNVERIFIED"),
        ("inverted-adoption", program, header.replace("if (grown)", "if (!grown)"), "REALLOC_UNVERIFIED"),
    )
    rejected = [reject(*case) for case in cases]
    proxy = work / "checker-proxy"
    proxy.write_text("""#!/usr/bin/env python3
import json, os, subprocess, sys
from pathlib import Path

args = sys.argv[1:]
mode = os.environ["REALLOC_TEST_MODE"]
tool = os.environ["REALLOC_TEST_KOICHIRO"]
files = [Path(arg) for arg in args if arg.endswith(".cpp")]
if args[0] == "--format=json" and mode == "generated" and any(
        p.name.startswith(".koichiro-unvouched-realloc-") for p in files):
    unit, = files
    code = unit.read_text()
    statement = "unsigned char* grown = (unsigned char*)realloc(storage, 2);"
    if "/* @realloc */" in code or code.count(statement) != 1:
        sys.exit(91)
    unit.write_text(code.replace(statement, statement + " *storage = 0;"))
result = subprocess.run([tool, *args], capture_output=True)
if args[0] == "--format=json" and any(p.name == mode for p in files):
    report = json.loads(result.stdout)
    for finding in report["findings"]:
        finding["line"] += 1
    print(json.dumps(report))
else:
    sys.stdout.buffer.write(result.stdout)
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for name, mode, diagnostic in (
            ("misplaced-unsettled-finding", "realloc-0-unsettled.cpp", "lacks REALLOC_UNVERIFIED on line"),
            ("misplaced-leak-finding", "realloc-0-leak.cpp", "lacks LEAK on line"),
            ("unsettled-generated-copy", "generated", "REALLOC_UNVERIFIED")):
        env = dict(os.environ, REALLOC_TEST_MODE=mode, REALLOC_TEST_KOICHIRO=str(checker))
        rejected.append(reject(name, program, header, diagnostic, proxy, env))
    return rejected


def verify(root, driver, checker, compiler, revision):
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    locks = root / "scripts/verify-koichiro-native-locks.py"
    frontend_memcheck = runpy.run_path(str(locks))["verify_frontend_memory"]
    checks = contracts["load_checks"](root)
    fixture = root / "examples/koichiro-checks/native-realloc"
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    paths = [*sorted(fixture.iterdir()), Path(__file__).resolve(), locks, helper, root / "scripts/verify-bootstrap.py"]
    inputs = {str(p.relative_to(root)): checks.digest(p) for p in paths}
    hashes = {key: checks.digest(path) for key, path in tools.items()}
    report = {"schemaVersion": 1, "koichiroRevision": revision, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-checked-realloc-") as tmp:
        work = Path(tmp)
        source, catalog, reference, failure = (fixture / name for name in
                                               ("main.kirsrc", "bindings.json", "reference.cpp", "fail-realloc.cpp"))

        def command(*args, env=None):
            cmd = [driver, *args, "-cpp-bindings", catalog, "-koichiro", checker, source]
            return checks.require_success(checks.invoke(cmd, cwd=work, env=env), args[0])

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "Koichiro version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        resize = {f["name"]: f["cppRealloc"] for f in module["functions"] if f.get("requireKoichiro")}
        if resize != {"Sum": {"owner": "storage", "result": "grown"}}:
            raise RuntimeError(f"wrong KIR resize metadata: {resize}")
        report["checkedImports"] = resize
        report["frontendMemcheck"] = frontend_memcheck(command, tools["frontend"], module, work)
        cpp = command("emit", "-executable")
        if cpp.count(MARKER) != 1 or RESIZE + " " + MARKER not in cpp:
            raise RuntimeError("generated @realloc marker did not attach to the native resize")
        unit, unvouched = work / "generated.cpp", work / "unvouched.cpp"
        unit.write_text(cpp)
        unvouched.write_text(cpp.replace(MARKER, " " * len(MARKER)))
        report["generatedSHA256"] = checks.digest(unit)
        report["unvouchedSHA256"] = checks.digest(unvouched)
        report["scope"] = checks.gate(checker, unvouched, [], work)
        if report["scope"]["verified"] != report["scope"]["modeled"] or report["scope"]["verified"] <= 0:
            raise RuntimeError("expected verified memory flow without @realloc")
        report["rejections"] = rejection_cases(checks, driver, checker, fixture, work)
        checks.gate(checker, reference, [], work)
        checks.gate(checker, failure, [], work)
        oracle = work / "reference"
        checks.require_success(checks.invoke([compiler, "-std=c++20", "-Wall", "-Wextra", "-Werror",
                                              "-O2", reference, "-o", oracle], cwd=work), "reference C++ build")
        expected = checks.require_success(checks.invoke([oracle], cwd=work), "reference success")
        failed = checks.require_success(checks.invoke([oracle, "failure"], cwd=work), "reference allocation failure")
        command("check", "-cxx", compiler)
        if (expected, failed) != ("42\n", "32\n") or command("run", "-cxx", compiler) != expected:
            raise RuntimeError("generated result differs from the reference C++")
        report["stdout"] = expected
        report["failureStdout"] = failed
        report["commands"] = ["emit", "check", "run"]
        modes = ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")
        report["successMemory"] = [checks.check_program(compiler, unit, [], work, mode, expected) for mode in modes]
        report["successMemory"].append(contracts["leak_sanitizer"](checks, compiler, unit, work, expected))
        wrapped = work / "clang-wrap-realloc"
        wrapped.write_text("#!/bin/sh\nexec " + shlex.quote(str(compiler)) + ' "$@" ' +
                           shlex.quote(str(failure)) + " -Wl,--wrap=realloc\n")
        wrapped.chmod(0o700)
        failed_unit = work / "failure.cpp"
        failed_unit.write_text(cpp)
        report["failureMemory"] = [checks.check_program(wrapped, failed_unit, [], work, mode, failed) for mode in modes]
    if (any(checks.digest(root / path) != expected for path, expected in inputs.items())
            or any(checks.digest(path) != hashes[name] for name, path in tools.items())):
        raise RuntimeError("verification inputs changed")
    return report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", required=True, type=Path)
    parser.add_argument("--koichiro", required=True, type=Path)
    parser.add_argument("--koichiro-revision", required=True)
    parser.add_argument("--report", required=True, type=Path)
    args = parser.parse_args()
    result = verify(Path(__file__).resolve().parent.parent, args.driver.resolve(), args.koichiro.resolve(),
                    Path(shutil.which("clang++")).absolute(), args.koichiro_revision)
    args.report.write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    main()
