#!/usr/bin/env python3
"""Verify a native release review marker without granting a safety vouch."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import tempfile


RELEASE = "free(storage);"
MARKER = "/* @unsafe */"


def rejected(checks, driver, checker, fixture, work):
    program = (fixture / "main.kirsrc").read_text()
    header = (fixture / "adapter.hpp").read_text()
    adapter, catalog = work / "adapter.hpp", work / "bindings.json"
    shutil.copyfile(fixture / catalog.name, catalog)
    retained = work / "previous.cpp"
    retained.write_text("previous output\n")
    compiler = work / "compiler-spy"
    compiler.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    compiler.chmod(0o700)

    def reject(name, text, native, diagnostic, tool=checker, env=None):
        source = work / (name + ".kirsrc")
        source.write_text(text)
        adapter.write_text(native)
        for cmd in (("emit", "-o", retained), ("run", "-cxx", compiler)):
            args = [driver, *cmd, "-cpp-bindings", catalog, "-koichiro", tool, source]
            result = checks.invoke(args, cwd=work, env=env)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr
                    or (work / "compiler-invoked").exists() or retained.read_text() != "previous output\n"):
                raise RuntimeError(f"{name} did not stop {cmd[0]} before compilation: {result.stderr}")
        return {"case": name, "diagnostic": diagnostic, "commands": ["emit", "run"]}

    cases = (
        ("wrong-operand", program.replace("free(storage)", "free(other)"), header,
         "requires one direct free(other) statement"),
        ("duplicate-declaration", program.replace("// @unsafe(free(storage))\n",
                                                  "// @unsafe(free(storage))\n" * 2), header,
         "duplicate @unsafe annotation"),
        ("native-vouch", program, header.replace(RELEASE, RELEASE + " " + MARKER),
         "verified native headers must declare @unsafe review at the Pomeranian import"),
        ("double-release-through-alias", program,
         header.replace(RELEASE, "unsigned char* alias = storage;\n  free(alias);\n  " + RELEASE),
         "DOUBLE_FREE"),
        ("use-after-release", program, header.replace("  return result;", "  return *storage;"), "USE_AFTER_FREE"),
    )
    results = [reject(*case) for case in cases]
    proxy = work / "checker-proxy"
    proxy.write_text("""#!/usr/bin/env python3
import json, os, subprocess, sys
from pathlib import Path

args = sys.argv[1:]
tool = os.environ["UNSAFE_TEST_KOICHIRO"]
mode = os.environ["UNSAFE_TEST_MODE"]
files = [Path(arg) for arg in args if arg.endswith(".cpp")]
if args[0] == "--format=json" and mode == "generated" and any(
        path.name.startswith(".koichiro-unvouched-unsafe-") for path in files):
    unit, = files
    code = unit.read_text()
    release = "free(storage);"
    if "/* @unsafe */" in code or code.count(release) != 1:
        sys.exit(91)
    unit.write_text(code.replace(release, release + " " + release))
result = subprocess.run([tool, *args], capture_output=True)
if args[0] == "--format=json" and mode != "generated" and any(
        path.name == ("unsafe-0-double-free.cpp" if mode == "line" else "unsafe-review.cpp")
        for path in files):
    report = json.loads(result.stdout)
    if mode == "line":
        for finding in report["findings"]:
            finding["line"] += 1
    elif mode == "vouch":
        report["coverage"]["unsafeVouches"].append({"function": "sum_release", "line": 1})
    elif mode == "missing":
        report["findings"] = []
    print(json.dumps(report))
else:
    sys.stdout.buffer.write(result.stdout)
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for name, mode, diagnostic in (
            ("misplaced-double-free", "line", "lacks DOUBLE_FREE on line"),
            ("missing-marked-audit", "missing", "omitted 1 @unsafe review confirmations"),
            ("vouched-marked-audit", "vouch", "requires zero findings suppressed by a vouch"),
            ("double-free-in-generated-check", "generated", "DOUBLE_FREE")):
        env = dict(os.environ, UNSAFE_TEST_KOICHIRO=str(checker), UNSAFE_TEST_MODE=mode)
        results.append(reject(name, program, header, diagnostic, proxy, env))
    return results


def verify(root, driver, checker, compiler, revision):
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    locks = root / "scripts/verify-koichiro-native-locks.py"
    frontend_memcheck = runpy.run_path(str(locks))["verify_frontend_memory"]
    checks = contracts["load_checks"](root)
    fixture = root / "examples/koichiro-checks/manual-release-review"
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    inputs = {str(p.relative_to(root)): checks.digest(p) for p in
              [*sorted(fixture.iterdir()), Path(__file__).resolve(), locks, helper, root / "scripts/verify-bootstrap.py"]}
    hashes = {key: checks.digest(path) for key, path in tools.items()}
    report = {"schemaVersion": 1, "koichiroRevision": revision, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-unsafe-review-") as tmp:
        work = Path(tmp)
        source, catalog, reference = (fixture / name for name in ("main.kirsrc", "bindings.json", "reference.cpp"))

        def command(*args, env=None):
            cmd = [driver, *args, "-cpp-bindings", catalog, "-koichiro", checker, source]
            return checks.require_success(checks.invoke(cmd, cwd=work, env=env), args[0])

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "Koichiro version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        reviewed = {f["name"]: f["cppUnsafeRelease"] for f in module["functions"] if f.get("requireKoichiro")}
        if reviewed != {"Sum": "storage"}:
            raise RuntimeError(f"wrong review metadata: {reviewed}")
        report["checkedImports"] = reviewed
        report["frontendMemcheck"] = frontend_memcheck(command, tools["frontend"], module, work)
        cpp = command("emit", "-executable")
        if cpp.count(MARKER) != 1 or RELEASE + " " + MARKER not in cpp:
            raise RuntimeError("the review marker did not attach to the actual release")
        unit, unvouched = work / "generated.cpp", work / "unmarked.cpp"
        unit.write_text(cpp)
        unvouched.write_text(cpp.replace(MARKER, " " * len(MARKER)))
        report["generatedSHA256"] = checks.digest(unit)
        report["unmarkedSHA256"] = checks.digest(unvouched)
        report["scope"] = checks.gate(checker, unvouched, [], work)
        if report["scope"]["verified"] != report["scope"]["modeled"] or report["scope"]["modeled"] <= 0:
            raise RuntimeError("unmarked generated code lacks verified flows")
        probe = checks.invoke([checker, "--format=json", unit, "--", "-std=c++20"], cwd=work)
        audit = json.loads(probe.stdout)
        line = cpp[:cpp.index(MARKER)].count("\n") + 1
        if (probe.returncode != 1 or audit["coverage"]["unsafeVouches"] != [] or audit["coverage"]["red"] != 0
                or audit["findings"] != [{"file": str(unit), "line": line, "code": "STALE_UNSAFE", "severity": "warning",
                                          "message": "`@unsafe` here suppresses nothing"}]):
            raise RuntimeError(f"unexpected marked audit: {audit['findings']}")
        report["markedAudit"] = {"line": line, "code": "STALE_UNSAFE", "unsafeVouches": []}
        report["rejections"] = rejected(checks, driver, checker, fixture, work)
        checks.gate(checker, reference, [], work)
        oracle = work / "reference"
        checks.require_success(checks.invoke([compiler, "-std=c++20", "-Wall", "-Wextra", "-Werror",
                                              "-O2", reference, "-o", oracle], cwd=work), "reference C++ build")
        expected = checks.require_success(checks.invoke([oracle], cwd=work), "reference output")
        command("check", "-cxx", compiler)
        if expected != "42\n" or command("run", "-cxx", compiler) != expected:
            raise RuntimeError("generated output differed from handwritten C++")
        report["stdout"] = expected
        report["commands"] = ["emit", "check", "run"]
        report["memory"] = [checks.check_program(compiler, unit, [], work, mode, expected)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts["leak_sanitizer"](checks, compiler, unit, work, expected))
    if (any(checks.digest(root / path) != value for path, value in inputs.items())
            or any(checks.digest(path) != hashes[key] for key, path in tools.items())):
        raise RuntimeError("verification inputs changed")
    return report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", required=True, type=Path)
    parser.add_argument("--koichiro", required=True, type=Path)
    parser.add_argument("--koichiro-revision", required=True)
    parser.add_argument("--report", required=True, type=Path)
    args = parser.parse_args()
    data = verify(Path(__file__).resolve().parent.parent, args.driver.resolve(), args.koichiro.resolve(),
                  Path(shutil.which("clang++")).absolute(), args.koichiro_revision)
    args.report.write_text(json.dumps(data, indent=2) + "\n")


if __name__ == "__main__":
    main()
