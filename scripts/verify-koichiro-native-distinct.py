#!/usr/bin/env python3
"""Verify the native-helper @distinct contract and its fail-closed checks."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import tempfile


MARKER = "/* @distinct(left, right) */ inline std::uint64_t combine"
CALL = "combine(&total, &bonus)"


def rejection_cases(checks, driver, checker, fixture, work):
    catalog = work / "bindings.json"
    shutil.copyfile(fixture / catalog.name, catalog)
    program = (fixture / "main.kirsrc").read_text()
    header = (fixture / "adapter.hpp").read_text()
    adapter, output = work / "adapter.hpp", work / "existing.cpp"
    output.write_text("previous output\n")
    compiler = work / "compiler-spy"
    compiler.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    compiler.chmod(0o700)

    def reject(name, source, native, diagnostic, tool=checker, env=None):
        path = work / (name + ".kirsrc")
        path.write_text(source)
        adapter.write_text(native)
        for args in (("emit", "-o", output), ("run", "-cxx", compiler)):
            result = checks.invoke([driver, *args, "-cpp-bindings", catalog, "-koichiro", tool, path],
                                   cwd=work, env=env)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr
                    or (work / "compiler-invoked").exists() or output.read_text() != "previous output\n"):
                raise RuntimeError(f"{name} did not reject {args[0]} before native compilation: {result.stderr}")
        return {"case": name, "diagnostic": diagnostic, "commands": ["emit", "run"]}

    cases = (
        ("duplicate-parameter", program.replace("left, right", "left, left"), header,
         "requires two distinct native parameter names"),
        ("unknown-helper", program.replace("@distinct(combine:", "@distinct(unavailable:"), header,
         "requires an inline noexcept definition of unavailable"),
        ("unknown-parameter", program.replace("left, right", "left, missing"), header,
         "const scalar pointers named left, missing"),
        ("uninitialized-local", program, header.replace("std::uint64_t bonus = 10;", "std::uint64_t bonus;"),
         "requires one initialized local std::uint64_t named bonus"),
        ("same-object", program, header.replace(CALL, "combine(&total, &total)"), "DISTINCT_ALIASED"),
        ("missing-helper-borrow", program, header.replace("// @borrows(right)\n", ""),
         "lacks one verified implementation borrow contract for right"),
        ("extra-call", program, header.replace("return " + CALL, "(void)" + CALL + ";\n  return " + CALL),
         "requires one private call to combine"),
        ("duplicate-native-directive", program, header.replace("inline std::uint64_t combine", MARKER),
         "declare @distinct at the Pomeranian import"),
    )
    rejected = [reject(*case) for case in cases]
    proxy = work / "checker-proxy"
    proxy.write_text("""#!/usr/bin/env python3
import json, os, subprocess, sys

args = sys.argv[1:]
name, code = os.environ["DISTINCT_CONTROL"].split(":")
result = subprocess.run([os.environ["DISTINCT_TEST_KOICHIRO"], *args], capture_output=True)
if args[0] == "--format=json" and any(arg.endswith("/" + name) for arg in args):
    report = json.loads(result.stdout)
    for finding in report["findings"]:
        if finding["code"] == code:
            finding["line"] += 1
    print(json.dumps(report))
else:
    sys.stdout.buffer.write(result.stdout)
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for name, target, code in (("misplaced-alias", "distinct-0-aliased.cpp", "DISTINCT_ALIASED"),
                               ("misplaced-unproven", "distinct-0-unproven.cpp", "DISTINCT_UNPROVEN")):
        env = dict(os.environ, DISTINCT_CONTROL=target + ":" + code, DISTINCT_TEST_KOICHIRO=str(checker))
        rejected.append(reject(name, program, header, "lacks " + code + " on line", proxy, env))
    return rejected


def verify(root, driver, checker, compiler, revision):
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    locks = root / "scripts/verify-koichiro-native-locks.py"
    frontend_memcheck = runpy.run_path(str(locks))["verify_frontend_memory"]
    checks = contracts["load_checks"](root)
    fixture = root / "examples/koichiro-checks/native-distinct"
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    inputs = {str(p.relative_to(root)): checks.digest(p) for p in
              [*sorted(fixture.iterdir()), Path(__file__).resolve(), locks, helper, root / "scripts/verify-bootstrap.py"]}
    hashes = {key: checks.digest(path) for key, path in tools.items()}
    report = {"schemaVersion": 1, "koichiroRevision": revision, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-native-distinct-") as tmp:
        work = Path(tmp)
        source, catalog, reference = (fixture / name for name in ("main.kirsrc", "bindings.json", "reference.cpp"))

        def command(*args, env=None):
            cmd = [driver, *args, "-cpp-bindings", catalog, "-koichiro", checker, source]
            return checks.require_success(checks.invoke(cmd, cwd=work, env=env), args[0])

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "Koichiro version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        contracts_by_import = {f["name"]: f["cppDistinct"] for f in module["functions"] if f.get("requireKoichiro")}
        distinct = {"helper": "combine", "first": "left", "second": "right"}
        if contracts_by_import != {"Sum": distinct, "Empty": distinct}:
            raise RuntimeError(f"wrong distinct metadata: {contracts_by_import}")
        report["checkedImports"] = contracts_by_import
        report["frontendMemcheck"] = frontend_memcheck(command, tools["frontend"], module, work)
        cpp = command("emit", "-executable")
        if cpp.count(MARKER) != 1 or cpp.count(CALL) != 1:
            raise RuntimeError("expected one annotated native definition and call")
        unit = work / "generated.cpp"
        unit.write_text(cpp)
        report["generatedSHA256"] = checks.digest(unit)
        report["scope"] = checks.gate(checker, unit, [], work)
        if report["scope"]["verified"] != report["scope"]["modeled"] or report["scope"]["verified"] <= 0:
            raise RuntimeError("expected the whole modeled flow to verify")
        inspected = checks.invoke([checker, "--format=json", unit, "--", "-std=c++20"], cwd=work)
        flows = json.loads(checks.require_success(inspected, "native distinct flow"))["coverage"]["flows"]
        required = {"sum_distinct", "combine"}
        if not required.issubset({f["entry"] for f in flows if f["verified"] and not f["blockers"]}):
            raise RuntimeError("expected verified helper and adapter flows")
        report["verifiedFlows"] = sorted(required)
        report["rejections"] = rejection_cases(checks, driver, checker, fixture, work)
        checks.gate(checker, reference, [], work)
        oracle = work / "reference"
        checks.require_success(checks.invoke([compiler, "-std=c++20", "-Wall", "-Wextra", "-Werror",
                                              "-O2", reference, "-o", oracle], cwd=work), "reference C++ build")
        expected = checks.require_success(checks.invoke([oracle], cwd=work), "reference C++ output")
        command("check", "-cxx", compiler)
        if expected != "42\n" or command("run", "-cxx", compiler) != expected:
            raise RuntimeError("generated output differs from handwritten C++")
        report["stdout"] = expected
        report["commands"] = ["emit", "check", "run"]
        report["memory"] = [checks.check_program(compiler, unit, [], work, mode, expected)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts["leak_sanitizer"](checks, compiler, unit, work, expected))
    if (any(checks.digest(root / path) != value for path, value in inputs.items())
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
