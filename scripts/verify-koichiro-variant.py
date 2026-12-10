#!/usr/bin/env python3
"""Verify tagged native projections for checked scalar Array reads."""
import argparse
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import tempfile


def check_rejections(checks, driver, checker, program, work):
    target = "@variant requires a single local declaration initialized by a scalar Array read"
    cases = (
        ("function", "// @variant\n" + program, target),
        ("value", program.replace("values.read(1)", "42", 1), target),
        ("strings", program.replace("  // @variant\n  const hit = values.read(1)",
                                    '  const texts: Array<string> = ["text"]\n  // @variant\n  const hit = texts.read(0)', 1),
         target),
        ("discard", program.replace("const hit = values.read(1)", "values.read(1)", 1), target),
        ("duplicate", program.replace("// @variant", "// @variant\n  // @variant", 1), "duplicate @variant"),
    )
    spy = work / "compiler-spy"
    spy.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    spy.chmod(0o700)
    artifact = work / "retained.cpp"
    artifact.write_text("previous artifact\n")

    def reject(name, text, diagnostic, tool=checker, env=None):
        source = work / (name + ".kirsrc")
        source.write_text(text)
        for command in (("emit", "-o", artifact), ("run", "-cxx", spy)):
            result = checks.invoke([driver, *command, "-koichiro", tool, source], cwd=work, env=env)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr
                    or (work / "compiler-invoked").exists() or artifact.read_text() != "previous artifact\n"):
                raise RuntimeError(f"{name} did not stop {command[0]} before native compilation: {result.stderr}")
        return {"case": name, "diagnostic": diagnostic}

    rejected = [reject(*case) for case in cases]
    proxy = work / "checker-proxy"
    proxy.write_text("""#!/usr/bin/env python3
import json
import os
import subprocess
import sys

args = sys.argv[1:]
tool = os.environ["VARIANT_KOICHIRO"]
case = os.environ["REPORT_CHANGE"]
target = "koichiro-unguarded-variant.cpp" if case == "wrong-control-line" else "program.cpp"
if args[0] != "--format=json" or not any(a.endswith("/" + target) for a in args):
    sys.exit(subprocess.run([tool, *args]).returncode)
result = subprocess.run([tool, *args], capture_output=True)
report = json.loads(result.stdout)
if case == "wrong-control-line":
    next(f for f in report["findings"] if f["code"] == "TYPE_CONFUSION")["line"] += 1
else:
    report["scope"][0]["axes"].pop("taggedUnions")
print(json.dumps(report))
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for case, diagnostic in (
            ("wrong-control-line", "Koichiro omitted an unguarded variant projection finding"),
            ("missing-tagged-axis", "koichiro taggedUnions scope is incomplete")):
        env = dict(os.environ, VARIANT_KOICHIRO=str(checker), REPORT_CHANGE=case)
        rejected.append(reject(case, program, diagnostic, proxy, env))
    return rejected


def count_marked(statements):
    return sum(int(s.get("koichiroVariant", False) and s["value"]["op"] == "dynamic-read")
               + sum(count_marked(s.get(scope, [])) for scope in ("body", "then", "else"))
               for s in statements)


def check_unguarded(checks, checker, unit, cpp, work):
    marker = "// @variant(item->payload.value: item->tag == 1)"
    types = re.findall(r"(?m)^static [^\n]+ kir_variant_project_(\w+)\(", cpp)
    accesses = [i for i, line in enumerate(cpp.splitlines(), 1) if line == "    const auto value = item->payload.value;"]
    if cpp.count(marker) != 3 or types != ["bool", "f64", "i64"] or len(accesses) != 3:
        raise RuntimeError("the expected three concrete projections are missing")
    report = checks.invoke([checker, "--format=json", unit, "--", "-std=c++20"], cwd=work)
    metadata = json.loads(checks.require_success(report, "tagged union scope"))
    scope, = metadata["scope"]
    if scope["axes"]["taggedUnions"] != {"mode": "file", "checked": scope["functions"], "unchecked": []}:
        raise RuntimeError("Koichiro omitted file-wide tagged-union analysis")

    control = work / "unguarded.cpp"
    control.write_text(cpp.replace("  if (item->tag == 1) {", "  if (true) {"))
    result = checks.invoke([checker, "--format=json", control, "--", "-std=c++20"], cwd=work)
    findings = [f for f in json.loads(result.stdout)["findings"] if f["code"] == "TYPE_CONFUSION"]
    if (result.returncode != 1 or sorted(f["line"] for f in findings) != accesses
            or any("'item->payload.value'" not in f["message"] for f in findings)):
        raise RuntimeError(f"Koichiro missed one or more unguarded projections: {findings}")
    return {"payloadTypes": types, "taggedUnionScope": scope["axes"]["taggedUnions"],
            "findings": [{"line": f["line"], "diagnostic": f["code"]} for f in findings]}


def verify(root, driver, checker, compiler, revision):
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    checks = contracts["load_checks"](root)
    source = root / "examples/koichiro-checks/variant.kirsrc"
    reference = source.with_name("variant-reference.cpp")
    inputs = (Path(__file__).resolve(), source, reference, helper, root / "scripts/verify-bootstrap.py")
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": {str(p.relative_to(root)): checks.digest(p) for p in inputs},
              "toolSHA256": hashes, "koichiroRevision": revision}
    with tempfile.TemporaryDirectory(prefix="pomec-variant-") as tmp:
        work = Path(tmp)

        def command(*args, program=source):
            return checks.require_success(checks.invoke([driver, *args, "-koichiro", checker, program], cwd=work),
                                          " ".join(args[:2]))

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        count = sum(count_marked(f["body"]) for f in module["functions"])
        if count != 9:
            raise RuntimeError(f"KIR lost marked reads: found {count}")
        report["markedReads"] = count
        unit = work / "generated.cpp"
        cpp = command("emit", "-executable")
        unit.write_text(cpp)
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)
        report["staticControl"] = check_unguarded(checks, checker, unit, cpp, work)

        native = work / "reference"
        checks.require_success(checks.invoke([compiler, "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2",
                                              reference, "-o", native], cwd=work), "handwritten C++ build")
        out = checks.require_success(checks.invoke([native], cwd=work), "handwritten C++ output")
        if out != "42\n" or command("run", "-cxx", compiler) != out or command("check", "-cxx", compiler):
            raise RuntimeError("generated C++ differs from the handwritten C++")
        report["stdout"] = out
        report["memory"] = [checks.check_program(compiler, unit, [], work, mode, out)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts["leak_sanitizer"](checks, compiler, unit, work, out))
        report["frontendMemory"] = contracts["frontend_memcheck"](checks, tools["frontend"], source, work)
        plain = work / "plain.kirsrc"
        plain.write_text(source.read_text().replace("// @variant", "// ordinary Array read"))
        baseline = work / "plain.cpp"
        baseline.write_text(command("emit", "-executable", program=plain))
        checks.gate(checker, baseline, [], work)
        report["ordinaryReadMemory"] = checks.check_program(compiler, baseline, [], work, "valgrind-O2", out)
        report["rejections"] = check_rejections(checks, driver, checker, source.read_text(), work)
    if (any(checks.digest(root / path) != digest for path, digest in report["sourceFiles"].items())
            or any(checks.digest(path) != hashes[name] for name, path in tools.items())):
        raise RuntimeError("verification inputs or binaries changed")
    return report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--koichiro-revision", required=True)
    parser.add_argument("--report", type=Path, required=True)
    args = parser.parse_args()
    root = Path(__file__).resolve().parent.parent
    data = verify(root, args.driver.resolve(), args.koichiro.resolve(),
                  Path(shutil.which("clang++")).absolute(), args.koichiro_revision)
    args.report.write_text(json.dumps(data, indent=2) + "\n")


if __name__ == "__main__":
    main()
