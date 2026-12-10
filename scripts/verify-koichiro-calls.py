#!/usr/bin/env python3
"""Verify callback target sets before C++ compilation."""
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


def check_rejections(checks, driver, checker, source, work):
    program = source.read_text()
    cases = (
        ("initializer-outside-set", program.replace("Score = first", "Score = other"),
         "outside the declared @calls set"),
        ("assignment-outside-set", program.replace("score = second", "score = other"),
         "outside the declared @calls set"),
        ("unproven-rebind", program.replace("  if (useSecond)", "  const alias: Score = second\n  if (useSecond)")
         .replace("score = second", "score = alias"), "@calls requires a direct named function on every write"),
        ("duplicate-target", program.replace("@calls(first, second)", "@calls(first, first)"), "duplicate @calls target"),
        ("wrong-signature", program.replace("@calls(first, second)", "@calls(first, select)"),
         "@calls requires named functions with the declared callback signature"),
        ("bad-placement", program.replace("  // @calls(first, second)\n  let score", "  let score")
         .replace("  return score(text)", "  // @calls(first, second)\n  return score(text)"),
         "@calls requires a single local callback declaration"),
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
tool = os.environ["CALLS_KOICHIRO"]
change = os.environ["REPORT_CHANGE"]
target = "program.cpp" if change == "missing-lock-scope" else "koichiro-call-targets.cpp"
if args[0] != "--format=json" or not any(a.endswith("/" + target) for a in args):
    sys.exit(subprocess.run([tool, *args]).returncode)
result = subprocess.run([tool, *args], capture_output=True)
report = json.loads(result.stdout)
if change == "missing-lock-scope":
    del report["scope"][0]["axes"]["locks"]
elif change == "missing-initializer-finding":
    report["findings"] = [f for f in report["findings"] if f["code"] != "UNDECLARED_FN_TARGET"]
elif change == "wrong-initializer-line":
    next(f for f in report["findings"] if f["code"] == "UNDECLARED_FN_TARGET")["line"] += 1
print(json.dumps(report))
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for change, diagnostic in (
            ("missing-lock-scope", "koichiro locks scope is incomplete"),
            ("missing-initializer-finding", "Koichiro missed 1 disallowed initializers"),
            ("wrong-initializer-line", "Koichiro missed 1 disallowed initializers")):
        env = dict(os.environ, CALLS_KOICHIRO=str(checker), REPORT_CHANGE=change)
        rejected.append(reject(change, program, diagnostic, proxy, env))
    return rejected


def verify(root, driver, checker, compiler):
    sys.dont_write_bytecode = True
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    checks = contracts["load_checks"](root)
    source = root / "examples/koichiro-checks/calls.kirsrc"
    reference = source.with_name("calls-reference.cpp")
    paths = (Path(__file__).resolve(), source, reference, helper, root / "scripts/verify-bootstrap.py")
    inputs = {str(p.relative_to(root)): checks.digest(p) for p in paths}
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-calls-") as tmp:
        work = Path(tmp)

        def command(*args, program=source):
            return checks.require_success(checks.invoke([driver, *args, "-koichiro", checker, program], cwd=work),
                                          " ".join(args[:2]))

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        functions = {f["name"]: f for f in module["functions"]}
        declared, = [s["koichiroCalls"] for s in functions["select"]["body"] if "koichiroCalls" in s]
        if declared != [functions[name]["symbol"] for name in ("first", "second")]:
            raise RuntimeError("KIR lost the resolved callback targets")
        cpp = command("emit", "-executable")
        symbols = {f["name"]: f"kir_executable_{i}" for i, f in enumerate(module["functions"])}
        marker = f"// @calls({symbols['first']}, {symbols['second']})"
        if cpp.count(marker) != 2 or not re.search(re.escape(marker) + r"\n\s*auto kir_callee =", cpp):
            raise RuntimeError("the resolved set must reach both the local and the call snapshot")
        report["nativeTargets"] = [symbols["first"], symbols["second"]]
        unit = work / "generated.cpp"
        unit.write_text(cpp)
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)
        data = checks.require_success(checks.invoke([checker, "--format=json", unit, "--", "-std=c++20"], cwd=work),
                                      "callback lock scope")
        scope, = json.loads(data)["scope"]
        locks = scope["axes"]["locks"]
        if locks != {"mode": "file", "checked": scope["functions"], "unchecked": []}:
            raise RuntimeError(f"the callback was outside the lock-checking scope: {locks}")
        report["scope"]["axes"].append("locks")

        control = work / "callback-control.cpp"
        original = f" = &{symbols['second']};"
        mutated = cpp.replace(original, f" = &{symbols['other']};")
        if cpp.count(original) != 1:
            raise RuntimeError("expected one assignment to the second callback")
        control.write_text(mutated)
        result = checks.invoke([checker, "--format=json", control, "--", "-std=c++20"], cwd=work)
        findings = json.loads(result.stdout)["findings"]
        if result.returncode != 1 or not any(f["code"] == "UNDECLARED_FN_TARGET" and
                                             f"assigned '{symbols['other']}'" in f["message"] for f in findings):
            raise RuntimeError(f"Koichiro accepted a disallowed target on the generated assignment: {findings}")
        report["generatedAssignmentRejection"] = "UNDECLARED_FN_TARGET"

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

        asm_args = [compiler, "-std=c++20", "-O2", "-S", unit, "-o", "-"]
        annotated = checks.require_success(checks.invoke(asm_args, cwd=work), "annotated callback assembly")
        plain = work / "plain.kirsrc"
        plain.write_text(source.read_text().replace("  // @calls(first, second)\n", ""))
        unit.write_text(command("emit", "-executable", program=plain))
        checks.gate(checker, unit, [], work)
        if annotated != checks.require_success(checks.invoke(asm_args, cwd=work), "unannotated callback assembly"):
            raise RuntimeError("@calls changed the optimized assembly")
        report["optimizedAssemblySHA256"] = hashlib.sha256(annotated.encode()).hexdigest()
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
