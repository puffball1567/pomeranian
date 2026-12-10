#!/usr/bin/env python3
"""Verify Box adoption in Pomeranian source and generated C++."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import tempfile


def check_rejections(checks, driver, checker, program, work):
    wrong_target = "@adopts requires a push of a freshly constructed Box"
    cases = (
        ("function", "// @adopts\n" + program, wrong_target),
        ("insert", program.replace("scores.push(box(next(counter)))", "scores.insert(0, box(next(counter)))", 1),
         wrong_target),
        ("existing-owner", program.replace("  // @adopts\n  const inserted", "  const owner = box(20)\n  // @adopts\n  const inserted")
         .replace("scores.push(box(next(counter)))", "scores.push(owner)", 1), wrong_target),
        ("duplicate", program.replace("// @adopts", "// @adopts\n  // @adopts", 1), "duplicate @adopts"),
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
                raise RuntimeError(f"{name} failed to reject {command[0]} before native compilation: {result.stderr}")
        return {"case": name, "diagnostic": diagnostic}

    rejected = [reject(*case) for case in cases]
    proxy = work / "checker-proxy"
    proxy.write_text("""#!/usr/bin/env python3
import json
import os
import subprocess
import sys

args = sys.argv[1:]
tool = os.environ["ADOPTS_KOICHIRO"]
test = os.environ["REPORT_CHANGE"]
control = args[0] == "--format=json" and any(a.endswith("/koichiro-box-adopts.cpp") for a in args)
if (test == "wrong-finding-line" and not control) or (test != "wrong-finding-line" and args[0] != "--emit-contracts"):
    sys.exit(subprocess.run([tool, *args]).returncode)
result = subprocess.run([tool, *args], capture_output=True)
report = json.loads(result.stdout)
if control:
    next(f for f in report["findings"] if f["code"] == "DOUBLE_FREE")["line"] += 1
else:
    contract = next(c for c in report["contracts"] if c["effect"] == "@adopts")
    if test == "missing-contract":
        report["contracts"].remove(contract)
    else:
        contract["status"] = "unchecked"
print(json.dumps(report))
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for case, diagnostic in (
            ("missing-contract", "Koichiro omitted the generated Box @adopts contract"),
            ("unchecked-contract", "Koichiro reported an unchecked or unexpected Box @adopts contract"),
            ("wrong-finding-line", "Koichiro missed 1 inserted releases after Box adoption")):
        env = dict(os.environ, ADOPTS_KOICHIRO=str(checker), REPORT_CHANGE=case)
        rejected.append(reject(case, program, diagnostic, proxy, env))
    return rejected


def verify(root, driver, checker, compiler, revision):
    contracts = runpy.run_path(str(root / "scripts/verify-koichiro-contracts.py"))
    checks = contracts["load_checks"](root)
    source = root / "examples/koichiro-checks/adopts.kirsrc"
    reference = source.with_name("adopts-reference.cpp")
    inputs = (Path(__file__).resolve(), source, reference, root / "scripts/verify-koichiro-contracts.py",
              root / "scripts/verify-bootstrap.py")
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": {str(p.relative_to(root)): checks.digest(p) for p in inputs},
              "toolSHA256": hashes, "koichiroRevision": revision}
    with tempfile.TemporaryDirectory(prefix="pomec-adopts-") as tmp:
        work = Path(tmp)

        def command(*args, program=source):
            return checks.require_success(checks.invoke([driver, *args, "-koichiro", checker, program], cwd=work),
                                          " ".join(args[:2]))

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        body = next(f["body"] for f in module["functions"] if f["name"] == "result")

        def marked_ops(statements):
            for statement in statements:
                if statement.get("koichiroAdopts"):
                    yield statement["op"], statement["value"]["op"]
                yield from marked_ops(statement.get("body", []))

        if list(marked_ops(body)) != [("declare", "dynamic-box-push"), ("discard", "dynamic-box-push"),
                                     ("discard", "dynamic-box-push")]:
            raise RuntimeError("KIR lost an annotated Box push")
        unit = work / "generated.cpp"
        unit.write_text(command("emit", "-executable"))
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)

        def checker_report(flag):
            return json.loads(checks.require_success(checks.invoke([checker, flag, unit, "--", "-std=c++20"], cwd=work), flag))

        expected = [value.encode().hex() for value in ("i64", "string")]
        effects = [c for c in checker_report("--emit-contracts")["contracts"] if c["effect"] == "@adopts"]
        if ([c["function"] for c in effects] != ["kir_adopt_box_" + name for name in expected]
                or any(c["status"] not in ("green", "verified") or not c["implementationSeen"] for c in effects)):
            raise RuntimeError(f"the expected adoption definitions were not checked: {effects}")
        report["contracts"] = [{key: value for key, value in item.items() if key != "file"} for item in effects]
        flows = checker_report("--format=json")["coverage"]["flows"]
        report["handoffFlows"] = [f for f in flows if f["entry"].startswith("kir_push_adopted_box_")]
        if (sorted(f["entry"] for f in report["handoffFlows"]) != ["kir_push_adopted_box_" + name for name in expected]
                or any(not f["verified"] or f["blockers"] for f in report["handoffFlows"])):
            raise RuntimeError("Koichiro did not verify both ownership hand-offs")

        native = work / "reference"
        checks.require_success(checks.invoke([compiler, "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2",
                                              reference, "-o", native], cwd=work), "handwritten C++ build")
        out = checks.require_success(checks.invoke([native], cwd=work), "handwritten C++ output")
        if out != "42\n" or command("run", "-cxx", compiler) != out or command("check", "-cxx", compiler):
            raise RuntimeError("generated code differs from the handwritten C++ reference")
        report["stdout"] = out
        report["memory"] = [checks.check_program(compiler, unit, [], work, mode, out)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts["leak_sanitizer"](checks, compiler, unit, work, out))
        report["frontendMemory"] = contracts["frontend_memcheck"](checks, tools["frontend"], source, work)
        plain = work / "plain.kirsrc"
        plain.write_text(source.read_text().replace("// @adopts", "// ordinary push"))
        baseline = work / "plain.cpp"
        baseline.write_text(command("emit", "-executable", program=plain))
        checks.gate(checker, baseline, [], work)
        report["ordinaryPushMemory"] = checks.check_program(compiler, baseline, [], work, "valgrind-O2", out)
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
