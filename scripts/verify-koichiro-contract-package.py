#!/usr/bin/env python3
"""Verify that a versioned ownership contract is checked under the selected build flags."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import sys
import tempfile


DEFINITIONS = ("POME_BOX_ABI=7", "POME_BOX_READY")
CLI_DEFINITIONS = tuple(arg for value in DEFINITIONS for arg in ("-D", value))
NATIVE_DEFINITIONS = tuple("-D" + value for value in DEFINITIONS)
REQUIREMENTS = [{"name": "POME_BOX_ABI", "value": "7"}, {"name": "POME_BOX_READY", "value": ""}]
MARKER = "// @contracts_for box_api { version: 1.2.0, requires: POME_BOX_ABI=7 POME_BOX_READY }"


def compiler_wrapper(path, compiler, supply):
    path.write_text(f"""#!/usr/bin/env python3
import os
import sys

compiler = {str(compiler)!r}
definitions = {NATIVE_DEFINITIONS!r}
args = sys.argv[1:]
if {supply!r}:
    args = [*definitions, *args]
elif not all(flag in args for flag in definitions):
    sys.exit("compiler did not receive the selected -D definitions")
os.execv(compiler, [compiler, *args])
""")
    path.chmod(0o700)
    return path


def check_rejections(checks, driver, checker, source, work):
    program = source.read_text()
    missing = ("-D", DEFINITIONS[0])
    mismatch = ("-D", "POME_BOX_ABI=6", "-D", DEFINITIONS[1])
    cases = (
        ("unspecified-macro", program, missing, "CONTRACT_PACKAGE_UNVERIFIED"),
        ("wrong-macro", program, mismatch, "CONTRACT_PACKAGE_MISMATCH"),
        ("overlapping-config", program, CLI_DEFINITIONS + ("-D", DEFINITIONS[0]), "duplicate C++ preprocessor definition"),
        ("detached-package", program.replace("// @contract forward { moves: owner, owns }\n", ""), CLI_DEFINITIONS,
         "@contracts_for requires a named @contract on the same function"),
        ("duplicate-requirement", program.replace("POME_BOX_ABI=7 POME_BOX_READY", "POME_BOX_ABI=7 POME_BOX_ABI=6"),
         CLI_DEFINITIONS, "duplicate C++ preprocessor definition POME_BOX_ABI"),
        ("malformed-version", program.replace('"1.2.0"', '"1.2.0, incompatible"'), CLI_DEFINITIONS,
         "@contracts_for requires a package name, a version and at least one build definition"),
    )
    spy = work / "compiler-spy"
    spy.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    spy.chmod(0o700)
    output = work / "retained.cpp"
    output.write_text("previous artifact\n")

    def reject(name, body, flags, diagnostic, tool=checker, env=None):
        path = work / (name + ".kirsrc")
        path.write_text(body)
        for command in (("emit", "-o", output), ("run", "-cxx", spy)):
            result = checks.invoke([driver, *command, *flags, "-koichiro", tool, path], cwd=work, env=env)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr
                    or (work / "compiler-invoked").exists() or output.read_text() != "previous artifact\n"):
                raise RuntimeError(f"{name} did not reject during {command[0]}: {result.stderr}")
        return {"case": name, "diagnostic": diagnostic}

    rejected = [reject(*case) for case in cases]
    proxy = work / "checker-proxy"
    proxy.write_text("""#!/usr/bin/env python3
import json
import os
import subprocess
import sys

args = sys.argv[1:]
tool = os.environ["PACKAGE_KOICHIRO"]
change = os.environ["REPORT_CHANGE"]
if args[0] != "--format=json" or not any(a.endswith("/program.cpp") for a in args):
    sys.exit(subprocess.run([tool, *args]).returncode)
result = subprocess.run([tool, *args], capture_output=True)
report = json.loads(result.stdout)
packages = report["coverage"]["contractPackages"]
item = next(p for p in packages if p["name"] == "box_api")
status = result.returncode
if change == "missing-package":
    packages.remove(item)
elif change == "wrong-version":
    item["versionDeclared"] = "2.0.0"
elif change == "uncertain-build":
    item["appliesToThisBuild"] = False
elif change == "false-applicability":
    item["appliesToThisBuild"] = True
    item["unverified"] = []
    item["mismatched"] = []
    report["findings"] = [f for f in report["findings"] if not f["code"].startswith("CONTRACT_PACKAGE_")]
    status = 0
print(json.dumps(report))
sys.stderr.buffer.write(result.stderr)
sys.exit(status)
""")
    proxy.chmod(0o700)
    for change, flags, diagnostic in (
            ("missing-package", CLI_DEFINITIONS, "Koichiro omitted @contracts_for package box_api"),
            ("wrong-version", CLI_DEFINITIONS, "invalid build applicability for @contracts_for box_api"),
            ("uncertain-build", CLI_DEFINITIONS, "invalid build applicability for @contracts_for box_api"),
            ("false-applicability", mismatch, "build flags do not satisfy @contracts_for box_api requirement POME_BOX_ABI=7")):
        env = dict(os.environ, PACKAGE_KOICHIRO=str(checker), REPORT_CHANGE=change)
        rejected.append(reject(change, program, flags, diagnostic, proxy, env))
    return rejected


def check_native(checks, checker, unit, work, report):
    data = checks.require_success(checks.invoke([checker, "--format=json", unit, "--", "-std=c++20", *NATIVE_DEFINITIONS], cwd=work),
                                  "Koichiro build applicability")
    checked = json.loads(data)
    coverage = checked["coverage"]
    if checked["findings"] or coverage["red"] or coverage["verified"] != coverage["memoryFunctions"]:
        raise RuntimeError(f"build did not verify: {checked}")
    package, = coverage["contractPackages"]
    line = unit.read_text().splitlines()[package["line"] - 1]
    if (package["name"] != "box_api" or package["versionDeclared"] != "1.2.0" or line != MARKER
            or package["requires"] != REQUIREMENTS or not package["appliesToThisBuild"]
            or package["mismatched"] or package["unverified"]):
        raise RuntimeError(f"unexpected build applicability: {package}")
    report["package"] = {k: v for k, v in package.items() if k != "file"}
    report["scope"] = {"functions": checked["scope"][0]["functions"], "modeled": coverage["memoryFunctions"],
                       "verified": coverage["verified"]}


def verify(root, driver, checker, compiler):
    sys.dont_write_bytecode = True
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    checks = contracts["load_checks"](root)
    source = root / "examples/koichiro-checks/contract-package.kirsrc"
    reference = source.with_name("contract-package-reference.cpp")
    paths = (Path(__file__).resolve(), source, reference, helper, root / "scripts/verify-bootstrap.py")
    inputs = {str(p.relative_to(root)): checks.digest(p) for p in paths}
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-contract-package-") as tmp:
        work = Path(tmp)

        def command(*args, program=source, definitions=CLI_DEFINITIONS):
            files = [program] if program is not None else []
            return checks.require_success(checks.invoke([driver, *args, *definitions, "-koichiro", checker, *files], cwd=work),
                                          " ".join(args[:2]))

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        function, = [f for f in module["functions"] if "koichiroContractPackage" in f]
        if function["name"] != "forward" or function["koichiroContractPackage"] != {
                "name": "box_api", "version": "1.2.0", "requires": REQUIREMENTS}:
            raise RuntimeError("KIR did not preserve the versioned build conditions")
        cpp = command("emit", "-executable")
        unit = work / "generated.cpp"
        unit.write_text(cpp)
        check_native(checks, checker, unit, work, report)

        native = work / "reference"
        checks.require_success(checks.invoke([checker, "--format=json", reference, "--", "-std=c++20", *NATIVE_DEFINITIONS], cwd=work),
                               "handwritten C++ Koichiro check")
        checks.require_success(checks.invoke([compiler, "-std=c++20", "-Wall", "-Wextra", "-Werror",
                                              "-O2", *NATIVE_DEFINITIONS, reference, "-o", native], cwd=work), "handwritten C++ build")
        out = checks.require_success(checks.invoke([native], cwd=work), "handwritten C++ output")
        gate_compiler = compiler_wrapper(work / "check-compiler-flags", compiler, supply=False)
        if out != "42\n" or command("run", "-cxx", gate_compiler) != out or command("check", "-cxx", gate_compiler):
            raise RuntimeError("generated output differs from the handwritten C++ reference")
        report["stdout"] = out

        project = work / "pomeranian.json"
        project.write_text(json.dumps({"version": 1, "entry": str(source), "cppDefines": [DEFINITIONS[0]]}))
        if command("run", "-project", project, "-cxx", gate_compiler, program=None,
                   definitions=("-D", DEFINITIONS[1])) != out:
            raise RuntimeError("CLI and project did not share verified build definitions")
        report["projectAndCLISharedDefinitions"] = list(DEFINITIONS)

        instrumented_compiler = compiler_wrapper(work / "supply-compiler-flags", compiler, supply=True)
        report["memory"] = [checks.check_program(instrumented_compiler, unit, [], work, mode, out)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts["leak_sanitizer"](checks, instrumented_compiler, unit, work, out))
        report["frontendMemory"] = contracts["frontend_memcheck"](checks, tools["frontend"], source, work)

        plain = work / "plain.kirsrc"
        plain.write_text(source.read_text().split("\n", 1)[1])
        if cpp.count(MARKER + "\n") != 1 or cpp.replace(MARKER + "\n", "") != command("emit", "-executable", program=plain):
            raise RuntimeError("the package declaration changed C++ beyond the Koichiro comment")
        report["commentOnlyCodeDifference"] = True
        report["rejections"] = check_rejections(checks, driver, checker, source, work)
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
