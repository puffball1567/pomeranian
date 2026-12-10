#!/usr/bin/env python3
"""Verify explicit RAII checks for the generated Box owner type."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import sys
import tempfile


OWNER_FLOW = "kir_owned_scalar<T>"


def check_rejections(checks, driver, checker, source, work):
    program = source.read_text()
    cases = (
        ("unknown-owner", program.replace("@raii(TextOwner)", "@raii(Unknown)"),
         "@raii requires Box or a Box type alias"),
        ("scalar-alias", "type Number = int64\n" + program.replace("@raii(TextOwner)", "@raii(Number)"),
         "@raii requires Box or a Box type alias"),
        ("box-unused", "// @raii(Box)\nfunction result(): int64 { return 42 }\n",
         "@raii requires Box use in the generated C++ unit"),
        ("local-variable-placement", program.replace("  const saved = owner", "  // @raii(Box)\n  const saved = owner"),
         "@raii applies to a named source function or block"),
        ("duplicate", program.replace("// @raii(TextOwner)", "// @raii(TextOwner)\n// @raii(Box)"),
         "duplicate @raii annotation"),
        ("moved-source", program.replace("boxRead(saved)", "boxRead(owner)"), "used after consume"),
    )
    spy = work / "compiler-spy"
    spy.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    spy.chmod(0o700)
    marker = work / "compiler-invoked"
    output = work / "retained.cpp"
    output.write_text("previous artifact\n")

    def reject(name, source_text, diagnostic, tool=checker, env=None):
        path = work / (name + ".kirsrc")
        path.write_text(source_text)
        for command in (("emit", "-o", output), ("run", "-cxx", spy)):
            result = checks.invoke([driver, *command, "-koichiro", tool, path], cwd=work, env=env)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr
                    or marker.exists() or output.read_text() != "previous artifact\n"):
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
tool = os.environ["RAII_KOICHIRO"]
change = os.environ["REPORT_CHANGE"]
control = change in ("missing-destructor-finding", "missing-owner-move-finding")
name = "koichiro-positive.cpp" if control else "program.cpp"
if args[0] != "--format=json" or not any(a.endswith("/" + name) for a in args):
    sys.exit(subprocess.run([tool, *args]).returncode)
result = subprocess.run([tool, *args], capture_output=True)
report = json.loads(result.stdout)
if control:
    target = ("LEAK", "'gate_raii_payload'") if change == "missing-destructor-finding" else (
        "USE_AFTER_MOVE", "'gateMovedBox'")
    report["findings"] = [f for f in report["findings"]
                          if not (f["code"] == target[0] and target[1] in f["message"])]
else:
    flows = report["coverage"]["flows"]
    if change == "missing-owner-flow":
        flows[:] = [f for f in flows if f["entry"] != "kir_owned_scalar<T>"]
    elif change == "unverified-owner-flow":
        next(f for f in flows if f["entry"] == "kir_owned_scalar<T>")["verified"] = False
print(json.dumps(report))
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for change, diagnostic in (
            ("missing-destructor-finding", "did not detect LEAK (gate_raii_payload)"),
            ("missing-owner-move-finding", "did not detect USE_AFTER_MOVE (gateMovedBox)"),
            ("missing-owner-flow", "omitted a verified @raii flow for kir_owned_scalar<T>"),
            ("unverified-owner-flow", "unverified @raii flow for kir_owned_scalar<T>")):
        env = dict(os.environ, RAII_KOICHIRO=str(checker), REPORT_CHANGE=change)
        rejected.append(reject(change, program, diagnostic, proxy, env))
    return rejected


def verify(root, driver, checker, compiler):
    sys.dont_write_bytecode = True
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    checks = contracts["load_checks"](root)
    source = root / "examples/koichiro-checks/raii.kirsrc"
    reference = source.with_name("raii-reference.cpp")
    paths = (Path(__file__).resolve(), source, reference, helper, root / "scripts/verify-bootstrap.py")
    inputs = {str(p.relative_to(root)): checks.digest(p) for p in paths}
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-raii-") as tmp:
        work = Path(tmp)

        def command(*args, program=source):
            return checks.require_success(checks.invoke([driver, *args, "-koichiro", checker, program], cwd=work),
                                          " ".join(args[:2]))

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        checked = sorted(f["name"] for f in module["functions"] if f.get("koichiroBoxRAII"))
        if checked != ["consume", "result"]:
            raise RuntimeError(f"expected the alias and lexical block requests in KIR: {checked}")
        report["kirCheckedFunctions"] = checked
        cpp = command("emit", "-executable")
        if cpp.count("// @raii(kir_owned_scalar)\n") != 1 or "// @raii(TextOwner)" in cpp:
            raise RuntimeError("RAII must target the generated Box class by its C++ name")
        unit = work / "generated.cpp"
        unit.write_text(cpp)
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)
        data = checks.require_success(checks.invoke([checker, "--format=json", unit, "--", "-std=c++20"], cwd=work),
                                      "Koichiro flow report")
        flows = [f for f in json.loads(data)["coverage"]["flows"] if f["entry"] == OWNER_FLOW]
        if not flows or any(not f["verified"] or f["blockers"] for f in flows):
            raise RuntimeError(f"Koichiro did not verify the generated Box owner: {flows}")
        report["ownerFlows"] = flows

        marker = re.search(r"std::move\(p0\);", cpp)
        if not marker:
            raise RuntimeError("fixture did not move the Box")
        control = work / "moved-owner.cpp"
        control.write_text(cpp[:marker.end()] + "\n  (void)p0.read();" + cpp[marker.end():])
        result = checks.invoke([checker, "--format=json", control, "--", "-std=c++20"], cwd=work)
        findings = json.loads(result.stdout)["findings"]
        if result.returncode != 1 or not any(f["code"] == "USE_AFTER_MOVE" and "'p0'" in f["message"] for f in findings):
            raise RuntimeError("Koichiro missed a read from the moved source Box")
        report["nativeMoveRejection"] = "USE_AFTER_MOVE"

        native = work / "reference"
        checks.require_success(checks.invoke([compiler, "-std=c++20", "-Wall", "-Wextra", "-Werror",
                                              "-O2", reference, "-o", native], cwd=work), "handwritten C++ build")
        out = checks.require_success(checks.invoke([native], cwd=work), "handwritten C++ output")
        if out != "42\n" or command("run", "-cxx", compiler) != out or command("check", "-cxx", compiler):
            raise RuntimeError("generated program differs from the handwritten reference")
        report["stdout"] = out
        report["memory"] = [checks.check_program(compiler, unit, [], work, mode, out)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts["leak_sanitizer"](checks, compiler, unit, work, out))

        asm_args = [compiler, "-std=c++20", "-O2", "-S", unit, "-o", "-"]
        marked = checks.require_success(checks.invoke(asm_args, cwd=work), "annotated assembly")
        baseline = work / "baseline.kirsrc"
        baseline.write_text(re.sub(r"^ *// @raii\(\w+\)\n", "", source.read_text(), flags=re.M))
        unit.write_text(command("emit", "-executable", program=baseline))
        checks.gate(checker, unit, [], work)
        plain = checks.require_success(checks.invoke(asm_args, cwd=work), "baseline assembly")
        if marked != plain:
            raise RuntimeError("explicit RAII checks changed optimized assembly")
        report["optimizedAssemblySHA256"] = hashlib.sha256(marked.encode()).hexdigest()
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
