#!/usr/bin/env python3
"""Verify the source @owns contract for C++ Box results."""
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
        ("scalar-result", "// @owns\nfunction scalar(): int64 { return 1 }\n" + program,
         "@owns requires a Box result"),
        ("public-entry", program.replace("function result()", "// @owns\nfunction result()"),
         "@owns requires a private nongeneric source function"),
        ("duplicate-annotation", "// @owns\n" + program, "duplicate @owns annotation"),
        ("unsupported-out-parameter", program.replace("// @owns\n", "// @owns(value)\n", 1),
         "unexpected text after Koichiro comment annotation"),
        ("return-moved-owner", program.replace("  return owner", "  const moved = forward(owner)\n  return owner"),
         "used after consume"),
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
tool = os.environ["OWNS_KOICHIRO"]
change = os.environ["REPORT_CHANGE"]
control = change == "missing-returned-owner-finding" and args[0] == "--format=json"
control = control and any(a.endswith("/koichiro-positive.cpp") for a in args)
if not control and args[0] != "--emit-contracts":
    sys.exit(subprocess.run([tool, *args]).returncode)
result = subprocess.run([tool, *args], capture_output=True)
report = json.loads(result.stdout)
if control:
    report["findings"] = [f for f in report["findings"]
                          if not (f["code"] == "USE_AFTER_MOVE" and "'gateReturnedBox'" in f["message"])]
else:
    item = next(c for c in report["contracts"] if c["effect"] == "@owns")
    if change == "missing-result-contract":
        report["contracts"].remove(item)
    elif change == "parameter-instead-of-result":
        item["param"] = "p0"
    elif change == "unverified-result-contract":
        item["status"] = "green"
print(json.dumps(report))
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    for change, diagnostic in (
            ("missing-returned-owner-finding", "did not detect USE_AFTER_MOVE (gateReturnedBox)"),
            ("missing-result-contract", "omitted 1 verified @owns contracts"),
            ("parameter-instead-of-result", "unverified or unexpected @owns contract for p0"),
            ("unverified-result-contract", "unverified or unexpected @owns contract")):
        env = dict(os.environ, OWNS_KOICHIRO=str(checker), REPORT_CHANGE=change)
        rejected.append(reject(change, program, diagnostic, proxy, env))
    return rejected


def verify(root, driver, checker, compiler):
    sys.dont_write_bytecode = True
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    checks = contracts["load_checks"](root)
    source = root / "examples/koichiro-checks/owns.kirsrc"
    reference = source.with_name("owns-reference.cpp")
    paths = (Path(__file__).resolve(), source, reference, helper, root / "scripts/verify-bootstrap.py")
    inputs = {str(p.relative_to(root)): checks.digest(p) for p in paths}
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-owns-") as tmp:
        work = Path(tmp)

        def command(*args):
            return checks.require_success(checks.invoke([driver, *args, "-koichiro", checker, source], cwd=work),
                                          " ".join(args[:2]))

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        owned = [f["name"] for f in module["functions"] if f.get("koichiroOwnsResult")]
        if len(owned) != 2 or "forward" not in owned:
            raise RuntimeError(f"incorrect KIR result contracts: {owned}")
        report["kirOwnedResults"] = owned
        cpp = command("emit", "-executable")
        if (cpp.count("/* @owns */") != 2 or "/* @owns */ /* @moves(p0) */" not in cpp
                or cpp.count("return kir_owned_result_") != 2 or cpp.count("// @raii(kir_owned_scalar)") != 1):
            raise RuntimeError("generated code lost a contract or named owned return")
        unit = work / "generated.cpp"
        unit.write_text(cpp)
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)
        data = checks.require_success(checks.invoke([checker, "--emit-contracts", unit, "--", "-std=c++20"], cwd=work),
                                      "Koichiro contracts")
        ownership = [c for c in json.loads(data)["contracts"] if c["effect"] in ("@owns", "@moves")]
        if (sorted((c["effect"], c["param"]) for c in ownership) != [("@moves", "p0"), ("@owns", ""), ("@owns", "")]
                or any(c["status"] != "verified" or not c["implementationSeen"] for c in ownership)):
            raise RuntimeError(f"Koichiro did not verify the ownership contracts: {ownership}")
        report["contracts"] = [{k: v for k, v in c.items() if k != "file"} for c in ownership]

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
