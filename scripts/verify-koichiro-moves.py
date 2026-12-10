#!/usr/bin/env python3
"""Verify checked ownership transfers selected by source @moves comments."""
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
        ("unknown-parameter", program.replace("@moves(left)", "@moves(missing)"),
         "@moves names an unknown parameter"),
        ("scalar-parameter", program.replace("@moves(left)", "@moves(bias)"),
         "@moves requires a consuming Box parameter"),
        ("duplicate-parameter", "// @moves(left)\n" + program, "duplicate @moves parameter"),
        ("reuse-after-transfer", program.replace("return forward(first, second)",
                                                  "const score = forward(first, second)\n  return score + boxRead(first)"),
         "used after consume"),
        ("transfer-same-owner-twice", program.replace("forward(first, second)", "forward(first, first)"),
         "ownership alias"),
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
tool = os.environ["MOVES_KOICHIRO"]
change = os.environ["REPORT_CHANGE"]
control = change == "missing-move-finding" and args[0] == "--format=json"
control = control and any(a.endswith("/koichiro-positive.cpp") for a in args)
contracts = args[0] == "--emit-contracts"
if not control and not contracts:
    sys.exit(subprocess.run([tool, *args]).returncode)
result = subprocess.run([tool, *args], capture_output=True)
report = json.loads(result.stdout)
if control:
    report["findings"] = [f for f in report["findings"] if f["code"] != "USE_AFTER_MOVE"]
else:
    item = next(c for c in report["contracts"] if c["effect"] == "@moves")
    if change == "missing-contract":
        report["contracts"].remove(item)
    elif change == "wrong-contract-parameter":
        item["param"] = "p1"
    elif change == "unverified-contract":
        item["status"] = "declared"
print(json.dumps(report))
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for change, diagnostic in (
            ("missing-move-finding", "did not detect USE_AFTER_MOVE (gateMovedBox)"),
            ("missing-contract", "omitted 1 verified @moves contracts"),
            ("wrong-contract-parameter", "unverified or unexpected @moves contract for p1"),
            ("unverified-contract", "unverified or unexpected @moves contract")):
        env = dict(os.environ, MOVES_KOICHIRO=str(checker), REPORT_CHANGE=change)
        rejected.append(reject(change, program, diagnostic, proxy, env))
    return rejected


def verify(root, driver, checker, compiler):
    sys.dont_write_bytecode = True
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    checks = contracts["load_checks"](root)
    source = root / "examples/koichiro-checks/moves.kirsrc"
    reference = source.with_name("moves-reference.cpp")
    paths = (Path(__file__).resolve(), source, reference, helper, root / "scripts/verify-bootstrap.py")
    inputs = {str(p.relative_to(root)): checks.digest(p) for p in paths}
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-moves-") as tmp:
        work = Path(tmp)

        def command(*args, program=source):
            return checks.require_success(checks.invoke([driver, *args, "-koichiro", checker, program], cwd=work),
                                          " ".join(args[:2]))

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        functions = {f["name"]: f for f in module["functions"]}
        consume, forward = functions["consume"], functions["forward"]
        if (consume["koichiroMoves"] != ["parameter_0", "parameter_2"]
                or [p["ownership"] for p in consume["parameters"]] != ["consume", "value", "consume"]
                or [p["ownership"] for p in forward["parameters"]] != ["consume", "consume"]):
            raise RuntimeError("source ownership did not survive KIR renaming or forwarding")
        report["kirMoves"] = consume["koichiroMoves"]
        cpp = command("emit", "-executable")
        if cpp.count("/* @moves(p0) */ /* @moves(p2) */") != 1 or cpp.count("// @raii(kir_owned_scalar)") != 1:
            raise RuntimeError("expected two @moves markers on one C++ definition")
        unit = work / "generated.cpp"
        unit.write_text(cpp)
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)
        data = checks.require_success(checks.invoke([checker, "--emit-contracts", unit, "--", "-std=c++20"], cwd=work),
                                      "Koichiro contracts")
        moves = [c for c in json.loads(data)["contracts"] if c["effect"] == "@moves"]
        if (sorted(c["param"] for c in moves) != ["p0", "p2"] or len({c["function"] for c in moves}) != 1
                or any(c["status"] != "verified" or not c["implementationSeen"] for c in moves)):
            raise RuntimeError(f"Koichiro did not verify both transfers: {moves}")
        report["contracts"] = [{k: v for k, v in c.items() if k != "file"} for c in moves]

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

        defaults = work / "default-argument.kirsrc"
        defaults.write_text("""// @moves(owner)
function consume(owner: Box<int64>, bias: int64 = 2): int64 {
  return boxRead(owner) + bias
}
function result(): int64 {
  return consume(box(40))
}
""")
        if command("run", "-cxx", compiler, program=defaults) != out:
            raise RuntimeError("default argument adapter lost the ownership transfer")
        report["defaultArgumentStdout"] = out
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
