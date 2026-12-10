#!/usr/bin/env python3
"""Verify native non-local jumps contained in a checked C++ adapter."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import tempfile


MARKERS = "/* @longjmps */ /* @longjmps_to(target) */ inline void recover"
CALL = "  recover(landing, shouldJump);"
EXPECTED = "104\n"


def rejection_cases(checks, driver, checker, fixture, work):
    catalog = work / "bindings.json"
    shutil.copyfile(fixture / catalog.name, catalog)
    program = (fixture / "main.kirsrc").read_text()
    header = (fixture / "adapter.hpp").read_text()
    native = work / "adapter.hpp"
    retained = work / "retained.cpp"
    retained.write_text("existing output\n")
    spy = work / "compiler-spy"
    spy.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    spy.chmod(0o700)

    def reject(name, text, adapter, diagnostic, tool=checker, env=None):
        source = work / (name + ".kirsrc")
        source.write_text(text)
        native.write_text(adapter)
        for args in (("emit", "-o", retained), ("run", "-cxx", spy)):
            result = checks.invoke([driver, *args, "-cpp-bindings", catalog, "-koichiro", tool, source],
                                   cwd=work, env=env)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr
                    or (work / "compiler-invoked").exists() or retained.read_text() != "existing output\n"):
                raise RuntimeError(f"{name} did not stop {args[0]} before native compilation: {result.stderr}")
        return {"case": name, "diagnostic": diagnostic, "commands": ["emit", "run"]}

    cases = (
        ("missing-declaration", program.replace("// @longjmps(recover)\n", ""), header,
         "@longjmps and @longjmps_to must name the same helper"),
        ("different-name", program.replace("@longjmps_to(recover:", "@longjmps_to(other:"), header,
         "@longjmps and @longjmps_to must name the same helper"),
        ("wrong-target", program.replace("recover: target", "recover: notTarget"), header,
         "requires std::jmp_buf& notTarget"),
        ("wrong-buffer", program, header.replace("  std::jmp_buf landing;", "  std::jmp_buf landing;\n  std::jmp_buf other;")
         .replace("recover(landing,", "recover(other,"), "requires one local std::jmp_buf"),
        ("jump-before-landing", program, header.replace(CALL + "\n", "").replace("  if (setjmp", CALL + "\n  if (setjmp"),
         "requires a matching setjmp return branch"),
        ("clobbered-state", program, header.replace(CALL, "  ++total;\n" + CALL),
         "requires a matching setjmp return branch"),
        ("second-call-site", program, header + "\ninline void redirect(std::jmp_buf& target, bool flag) noexcept { recover(target, flag); }\n",
         "requires one private helper call and one setjmp/longjmp pair"),
    )
    rejected = [reject(*case) for case in cases]
    proxy = work / "checker-proxy"
    proxy.write_text("""#!/usr/bin/env python3
import json, os, subprocess, sys

args = sys.argv[1:]
result = subprocess.run([os.environ["JUMP_TEST_KOICHIRO"], *args], capture_output=True)
target, code = os.environ["JUMP_REPORT_CHANGE"].split(":")
if args[0] == "--format=json" and any(a.endswith("/" + target) for a in args):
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
    for name, target, code in (
            ("misplaced-jump-diagnostic", "jump-undeclared.cpp", "UNDECLARED_LONGJMP"),
            ("misplaced-target-diagnostic", "jump-unknown-target.cpp", "UNKNOWN_LONGJMP_TARGET")):
        env = dict(os.environ, JUMP_TEST_KOICHIRO=str(checker), JUMP_REPORT_CHANGE=target + ":" + code)
        rejected.append(reject(name, program, header, "lacks " + code, proxy, env))
    return rejected


def verify_unconditional(checks, driver, checker, compiler, fixture, work):
    catalog = work / "bindings.json"
    shutil.copyfile(fixture / catalog.name, catalog)
    source = work / "unconditional.kirsrc"
    source.write_text((fixture / "main.kirsrc").read_text())
    header = (fixture / "adapter.hpp").read_text()
    header = header.replace("std::jmp_buf& target, bool shouldJump", "std::jmp_buf& target")
    header = header.replace("if (shouldJump) std::longjmp", "std::longjmp")
    header = header.replace("  std::jmp_buf landing;", "  (void)shouldJump;\n  std::jmp_buf landing;")
    (work / "adapter.hpp").write_text(header.replace(CALL, "  recover(landing);"))
    result = checks.invoke([driver, "run", "-cxx", compiler, "-cpp-bindings", catalog, "-koichiro", checker, source], cwd=work)
    output = checks.require_success(result, "unconditional jump")
    if output != "114\n":
        raise RuntimeError("incorrect result for the unconditional helper")
    return output


def verify(root, driver, checker, compiler, revision):
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    locks = root / "scripts/verify-koichiro-native-locks.py"
    frontend_memcheck = runpy.run_path(str(locks))["verify_frontend_memory"]
    checks = contracts["load_checks"](root)
    fixture = root / "examples/koichiro-checks/contained-jump"
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    inputs = {str(p.relative_to(root)): checks.digest(p) for p in
              [*sorted(fixture.iterdir()), Path(__file__).resolve(), locks, helper, root / "scripts/verify-bootstrap.py"]}
    hashes = {key: checks.digest(path) for key, path in tools.items()}
    report = {"schemaVersion": 1, "koichiroRevision": revision, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-contained-jump-") as tmp:
        work = Path(tmp)
        source, bindings, reference = (fixture / name for name in ("main.kirsrc", "bindings.json", "reference.cpp"))

        def command(*args, env=None):
            cmd = [driver, *args, "-cpp-bindings", bindings, "-koichiro", checker, source]
            return checks.require_success(checks.invoke(cmd, cwd=work, env=env), args[0])

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "Koichiro version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        imports = {f["name"]: f["cppJump"] for f in module["functions"] if f.get("requireKoichiro")}
        contract = {"helper": "recover", "target": "target"}
        if imports != {"Sum": contract, "Empty": contract}:
            raise RuntimeError(f"wrong KIR jump contracts: {imports}")
        report["checkedImports"] = imports
        report["frontendMemcheck"] = frontend_memcheck(command, tools["frontend"], module, work)
        cpp = command("emit", "-executable")
        if cpp.count(MARKERS) != 1:
            raise RuntimeError("generated C++ must have one annotated helper")
        unit = work / "generated.cpp"
        unit.write_text(cpp)
        report["generatedSHA256"] = checks.digest(unit)
        report["scope"] = checks.gate(checker, unit, [], work)
        if report["scope"]["verified"] != report["scope"]["modeled"] or report["scope"]["verified"] <= 0:
            raise RuntimeError("expected fully verified generated memory functions")
        report["rejections"] = rejection_cases(checks, driver, checker, fixture, work)
        report["unconditionalStdout"] = verify_unconditional(checks, driver, checker, compiler, fixture, work)
        checks.gate(checker, reference, [], work)
        oracle = work / "reference"
        checks.require_success(checks.invoke([compiler, "-std=c++20", "-Wall", "-Wextra", "-Werror",
                                              "-O2", reference, "-o", oracle], cwd=work), "reference C++ build")
        expected = checks.require_success(checks.invoke([oracle], cwd=work), "reference C++ output")
        command("check", "-cxx", compiler)
        if expected != EXPECTED or command("run", "-cxx", compiler) != expected:
            raise RuntimeError("generated result differs from handwritten C++")
        report["stdout"] = expected
        report["commands"] = ["emit", "check", "run"]
        report["memory"] = [checks.check_program(compiler, unit, [], work, mode, expected)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts["leak_sanitizer"](checks, compiler, unit, work, expected))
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
    report = verify(Path(__file__).resolve().parent.parent, args.driver.resolve(), args.koichiro.resolve(),
                    Path(shutil.which("clang++")).absolute(), args.koichiro_revision)
    args.report.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
