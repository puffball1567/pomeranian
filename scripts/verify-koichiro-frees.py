#!/usr/bin/env python3
"""Verify automatic release of Box parameters selected by @frees."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import sys
import tempfile


def check_rejections(checks, driver, checker, source, work):
    program = source.read_text()
    cases = (
        ("unknown-parameter", program.replace("@frees(right)", "@frees(other)"), "@frees names an unknown parameter"),
        ("scalar-parameter", program.replace("@frees(right)", "@frees(mode)"), "@frees requires a consuming Box parameter"),
        ("duplicate", "// @frees(left)\n" + program, "duplicate @frees parameter"),
        ("conflicting-transfer", "// @moves(left)\n" + program, "@frees and @moves name the same parameter"),
        ("unguarded-throwing-parameter", program.replace("// @frees(owner)\n", ""),
         "throwing function parameters require copied scalars or @frees Box parameters"),
        ("escape-to-local", program.replace("    return boxRead(right)", "    const escaped = right\n    return boxRead(escaped)"),
         "cannot be consumed"),
        ("rebind-parameter", program.replace("    return boxRead(right)", "    right = box(15)\n    return boxRead(right)"),
         "cannot rebind borrowed parameter"),
        ("use-after-call", program.replace("  const early = finish(box(text),", "  const owned = box(text)\n  const early = finish(owned,")
         .replace("return early + failed + normal", "return early + failed + normal + (boxRead(owned) == text ? 1 : 0)"),
         "used after consume"),
    )
    spy = work / "compiler-spy"
    spy.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    spy.chmod(0o700)
    output = work / "retained.cpp"
    output.write_text("previous artifact\n")

    def reject(name, body, diagnostic, tool=checker, env=None):
        path = work / (name + ".kirsrc")
        path.write_text(body)
        for command in (("emit", "-o", output), ("run", "-cxx", spy)):
            result = checks.invoke([driver, *command, "-koichiro", tool, path], cwd=work, env=env)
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
tool = os.environ["FREES_KOICHIRO"]
change = os.environ["REPORT_CHANGE"]
control = change in ("missing-release-finding", "wrong-release-line")
intercept = args[0] == "--format=json" and any(a.endswith("/koichiro-box-frees.cpp") for a in args) if control else args[0] == "--emit-contracts"
if not intercept:
    sys.exit(subprocess.run([tool, *args]).returncode)
result = subprocess.run([tool, *args], capture_output=True)
report = json.loads(result.stdout)
if control:
    finding = next(f for f in report["findings"] if f["code"] == "CONTRACT_NOT_HONORED")
    if change == "missing-release-finding":
        report["findings"].remove(finding)
    else:
        finding["line"] += 1
else:
    item = next(c for c in report["contracts"] if c["function"] == "kir_release_box_payload")
    if change == "missing-release-contract":
        report["contracts"].remove(item)
    else:
        item["status"] = "red"
print(json.dumps(report))
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for change, diagnostic in (
            ("missing-release-contract", "Koichiro omitted the generated Box @frees contract"),
            ("unverified-release-contract", "Koichiro reported an unverified generated Box @frees contract"),
            ("missing-release-finding", "Koichiro missed the unfulfilled Box @frees contract"),
            ("wrong-release-line", "Koichiro missed the unfulfilled Box @frees contract")):
        env = dict(os.environ, FREES_KOICHIRO=str(checker), REPORT_CHANGE=change)
        rejected.append(reject(change, program, diagnostic, proxy, env))
    return rejected


def verify(root, driver, checker, compiler):
    sys.dont_write_bytecode = True
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    checks = contracts["load_checks"](root)
    source = root / "examples/koichiro-checks/frees.kirsrc"
    reference = source.with_name("frees-reference.cpp")
    paths = (Path(__file__).resolve(), source, reference, helper, root / "scripts/verify-bootstrap.py")
    inputs = {str(p.relative_to(root)): checks.digest(p) for p in paths}
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-frees-") as tmp:
        work = Path(tmp)

        def command(*args, program=source):
            return checks.require_success(checks.invoke([driver, *args, "-koichiro", checker, program], cwd=work),
                                          " ".join(args[:2]))

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        checked = {f["name"]: f for f in module["functions"] if f.get("koichiroFrees")}
        finish, fail = checked["finish"], checked["fail"]
        if (len(checked) != 2 or sorted(finish["koichiroFrees"]) != ["parameter_0", "parameter_2"]
                or [p["ownership"] for p in finish["parameters"]] != ["consume", "value", "consume"]
                or fail["koichiroFrees"] != ["parameter_0"] or fail["parameters"][0]["ownership"] != "consume"):
            raise RuntimeError("@frees did not retain both consumed Box parameters")
        cpp = command("emit", "-executable")
        if (cpp.count("// @frees(payload)") != 1 or cpp.count("kir_box_release_p0{p0}") != 2
                or cpp.count("kir_box_release_p2{p2}") != 1 or "kir_box_release_p1{p1}" in cpp):
            raise RuntimeError("the generated release guards are missing or attached to the wrong arguments")
        unit = work / "generated.cpp"
        unit.write_text(cpp)
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)
        data = checks.require_success(checks.invoke([checker, "--emit-contracts", unit, "--", "-std=c++20"], cwd=work),
                                       "Box release contract")
        release, = [c for c in json.loads(data)["contracts"] if c["effect"] == "@frees"]
        if (release["function"] != "kir_release_box_payload" or release["param"] != "payload"
                or release["status"] != "verified" or not release["implementationSeen"]):
            raise RuntimeError(f"the release contract was not verified: {release}")
        report["contract"] = {key: value for key, value in release.items() if key != "file"}

        control = work / "missing-release.cpp"
        control.write_text(cpp.replace("\n  delete payload;\n", "\n  (void)payload;\n"))
        result = checks.invoke([checker, "--format=json", control, "--", "-std=c++20"], cwd=work)
        findings = json.loads(result.stdout)["findings"]
        if result.returncode != 1 or not any(f["code"] == "CONTRACT_NOT_HONORED" and "'payload'" in f["message"] for f in findings):
            raise RuntimeError(f"Koichiro accepted an unfulfilled release contract: {findings}")
        report["missingReleaseDiagnostic"] = "CONTRACT_NOT_HONORED"

        native = work / "reference"
        checks.require_success(checks.invoke([compiler, "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2",
                                              reference, "-o", native], cwd=work), "handwritten C++ build")
        out = checks.require_success(checks.invoke([native], cwd=work), "handwritten C++ output")
        if out != "42\n" or command("run", "-cxx", compiler) != out or command("check", "-cxx", compiler):
            raise RuntimeError("generated output differs from the handwritten C++ reference")
        report["stdout"] = out
        report["memory"] = [checks.check_program(compiler, unit, [], work, mode, out)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts["leak_sanitizer"](checks, compiler, unit, work, out))
        report["frontendMemory"] = contracts["frontend_memcheck"](checks, tools["frontend"], source, work)

        plain = work / "move-only.kirsrc"
        plain.write_text(source.read_text().replace("// @frees(", "// @moves(")
                         .replace("// @moves(owner)\nfunction fail(owner: Box<int64>): void {", "function fail(value: int64): void {\n  const owner = box(value)")
                         .replace("    fail(box(14))", "    fail(14)"))
        baseline = work / "move-only.cpp"
        baseline.write_text(command("emit", "-executable", program=plain))
        checks.gate(checker, baseline, [], work)
        report["moveOnlyMemory"] = checks.check_program(compiler, baseline, [], work, "valgrind-O2", out)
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
