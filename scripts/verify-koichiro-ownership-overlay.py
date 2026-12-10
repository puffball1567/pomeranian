#!/usr/bin/env python3
"""Verify named Koichiro ownership contracts through the public compiler commands."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import runpy
import shutil
import sys
import tempfile


SEED = "// @contract seed { owns }"
COMBINE = "// @contract combine { moves: right left, owns }"


def check_modules(command, compiler, work, expected):
    helper = work / "helper.kirsrc"
    helper.write_text("""// @contract drain { moves: owner }
function drain(owner: Box<int64>): int64 {
  return boxRead(owner)
}

export function calculate(): int64 {
  return drain(box(42))
}
""")
    main = work / "main.kirsrc"
    main.write_text('import { calculate } from "./helper.kirsrc"\n\nfunction result(): int64 { return calculate() }\n')
    output = command("run", "-cxx", compiler, program=main)
    if output != expected:
        raise RuntimeError("the imported module lost its named transfer")
    library = command("emit", "-library", "named_contract", program=helper)
    marker = "// @contract kir_library_callable_0 { moves: p0 }"
    if library.count(marker) != 1:
        raise RuntimeError("the named transfer did not follow library symbol remapping")
    return {"stdout": output, "libraryMarker": marker}


def check_rejections(checks, driver, checker, source, work):
    program = source.read_text()
    cases = (
        ("wrong-function", program.replace("@contract combine", "@contract seed"),
         "@contract must name the function it annotates: combine"),
        ("unknown-clause", program.replace("{ owns }", "{ borrows: value }"),
         "@contract supports moves and owns ownership clauses"),
        ("empty-overlay", program.replace("{ owns }", "{}"),
         "@contract supports moves and owns ownership clauses"),
        ("double-move-clause", program.replace("right left", "right left right"),
         "duplicate @moves parameter: right"),
        ("inline-and-overlay", program.replace(SEED, SEED + "\n// @owns"),
         "@contract and inline ownership annotations cannot be combined"),
        ("scalar-move", program.replace("right left", "right bias"),
         "@moves requires a consuming Box parameter"),
        ("reused-owner", program.replace("return consume(combined)", "return consume(combined) + boxRead(right)"),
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
tool = os.environ["OVERLAY_KOICHIRO"]
change = os.environ["REPORT_CHANGE"]
control = change == "missing-overlay-control" and args[0] == "--format=json"
control = control and any(a.endswith("/koichiro-positive.cpp") for a in args)
if not control and args[0] != "--emit-contracts":
    sys.exit(subprocess.run([tool, *args]).returncode)
result = subprocess.run([tool, *args], capture_output=True)
report = json.loads(result.stdout)
if control:
    report["findings"] = [f for f in report["findings"]
                          if not (f["code"] == "USE_AFTER_MOVE" and "'gateOverlayMoved'" in f["message"])]
else:
    item = next(c for c in report["contracts"] if c["effect"] == "@moves"
                and c["declaredBy"] == "overlay" and c["param"] == "p2")
    if change == "missing-clause":
        report["contracts"].remove(item)
    elif change == "wrong-symbol":
        item["function"] = "different_function"
    elif change == "wrong-origin":
        item["declaredBy"] = "inline"
    elif change == "no-body-verification":
        item["implementationSeen"] = False
print(json.dumps(report))
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for change, diagnostic in (
            ("missing-overlay-control", "did not detect USE_AFTER_MOVE (gateOverlayMoved)"),
            ("missing-clause", "omitted 1 verified @moves contracts"),
            ("wrong-symbol", "unverified or unexpected @moves contract for p2"),
            ("wrong-origin", "unverified or unexpected @moves contract for p2"),
            ("no-body-verification", "unverified or unexpected @moves contract for p2")):
        env = dict(os.environ, OVERLAY_KOICHIRO=str(checker), REPORT_CHANGE=change)
        rejected.append(reject(change, program, diagnostic, proxy, env))
    return rejected


def verify(root, driver, checker, compiler):
    sys.dont_write_bytecode = True
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    checks = contracts["load_checks"](root)
    source = root / "examples/koichiro-checks/ownership-overlay.kirsrc"
    reference = source.with_name("ownership-overlay-reference.cpp")
    paths = (Path(__file__).resolve(), source, reference, helper, root / "scripts/verify-bootstrap.py")
    inputs = {str(p.relative_to(root)): checks.digest(p) for p in paths}
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-ownership-overlay-") as tmp:
        work = Path(tmp)

        def command(*args, program=source):
            return checks.require_success(checks.invoke([driver, *args, "-koichiro", checker, program], cwd=work),
                                          " ".join(args[:2]))

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        functions = {f["name"]: f for f in module["functions"]}
        seed, combine = (functions[name] for name in ("seed", "combine"))
        if ({f["name"] for f in functions.values() if f.get("koichiroOwnershipOverlay")} != {"seed", "combine"}
                or not seed["koichiroOwnsResult"] or not combine["koichiroOwnsResult"]
                or set(combine["koichiroMoves"]) != {"parameter_0", "parameter_2"}
                or [p["ownership"] for p in combine["parameters"]] != ["consume", "value", "consume"]):
            raise RuntimeError("KIR lost the named ownership clauses")
        cpp = command("emit", "-executable")
        symbols = {f["name"]: f"kir_executable_{i}" for i, f in enumerate(module["functions"])}
        seed_symbol, combine_symbol, consume_symbol = (symbols[name] for name in ("seed", "combine", "consume"))
        if (cpp.count(f"// @contract {seed_symbol} {{ owns }}") != 1
                or cpp.count(f"// @contract {combine_symbol} {{ owns, moves: p0 p2 }}") != 1
                or cpp.count("/* @moves(p0) */") != 1):
            raise RuntimeError("the annotated source names did not resolve to the generated definitions")
        unit = work / "generated.cpp"
        unit.write_text(cpp)
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)
        data = checks.require_success(checks.invoke([checker, "--emit-contracts", unit, "--", "-std=c++20"], cwd=work),
                                      "Koichiro contracts")
        actual = json.loads(data)["contracts"]
        expected = {
            (seed_symbol, "@owns", "", "overlay"),
            (combine_symbol, "@owns", "", "overlay"),
            (combine_symbol, "@moves", "p0", "overlay"),
            (combine_symbol, "@moves", "p2", "overlay"),
            (consume_symbol, "@moves", "p0", "inline"),
        }
        if ({(c["function"], c["effect"], c["param"], c["declaredBy"]) for c in actual} != expected
                or len(actual) != len(expected) or any(c["status"] != "verified" or not c["implementationSeen"] for c in actual)):
            raise RuntimeError(f"Koichiro did not verify each named and inline clause: {actual}")
        report["contracts"] = [{k: v for k, v in c.items() if k != "file"} for c in actual]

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
        report["frontendMemory"] = contracts["frontend_memcheck"](checks, tools["frontend"], source, work)

        asm_args = [compiler, "-std=c++20", "-O2", "-S", unit, "-o", "-"]
        named = checks.require_success(checks.invoke(asm_args, cwd=work), "named contract assembly")
        inline = work / "inline.kirsrc"
        inline.write_text(source.read_text().replace(SEED, "// @owns").replace(COMBINE, "// @owns\n// @moves(left)\n// @moves(right)"))
        unit.write_text(command("emit", "-executable", program=inline))
        checks.gate(checker, unit, [], work)
        if named != checks.require_success(checks.invoke(asm_args, cwd=work), "inline contract assembly"):
            raise RuntimeError("named and inline ownership clauses changed the optimized assembly")
        report["optimizedAssemblySHA256"] = hashlib.sha256(named.encode()).hexdigest()
        report["module"] = check_modules(command, compiler, work, out)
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
