#!/usr/bin/env python3
"""Verify a Koichiro-checked native pointer projected into an optional value."""
import argparse
import importlib.util
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile


def reference_scope(checks, checker, unit, work):
    scope = checks.gate(checker, unit, [], work)
    result = checks.invoke([checker, "--format=json", unit, "--", "-std=c++20"], cwd=work)
    (unit_scope,) = json.loads(checks.require_success(result, "reference scope"))["scope"]
    if unit_scope["axes"]["references"] != {
            "mode": "file", "checked": scope["functions"], "unchecked": []}:
        raise RuntimeError("missing file-wide reference checking")
    scope["axes"].append("references")
    return scope


def check_rejections(checks, driver, checker, source, catalog, work):
    bindings = work / "bindings.json"
    shutil.copyfile(catalog, bindings)
    header = catalog.with_name("adapter.hpp").read_text()
    adapter = work / "adapter.hpp"
    program = source.read_text()
    directive = "// @returns_into(input)\n"
    cases = [
        ("wrong-parameter", program.replace("@returns_into(input)", "@returns_into(index)"), header,
         "@returns_into requires an optional const-pointer copy from the borrowed native pointer"),
        ("unannotated-alias", program.replace(directive + "import cpp { SelectEmpty }",
                                             "import cpp { SelectEmpty }"), header,
         "SelectEmpty also requires @returns_into"),
        ("source-function", directive + "function result(): uint64 { return 42 }\n", header,
         "@returns_into requires import cpp"),
        ("duplicate-directive", directive + program, header, "duplicate @returns_into annotation"),
        ("allocation-result", program, header.replace("return nullptr;", "return new std::uint64_t{42};"),
         "@returns_into requires a non-owning adapter without explicit allocation via new"),
        ("dangling-return", program, header.replace("return &input[index];", """{
    const std::uint64_t local = input[index];
    return &local;
  }"""), "DANGLING_RETURN"),
    ]
    spy = work / "compiler-spy"
    spy.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    spy.chmod(0o700)
    marker = work / "compiler-invoked"
    output = work / "retained.cpp"
    output.write_text("previous artifact\n")

    def reject(name, diagnostic, tool=checker, env=None):
        for command in (("emit", "-o", output), ("run", "-cxx", spy)):
            result = checks.invoke([driver, *command, "-cpp-bindings", bindings, "-koichiro", tool,
                                    work / (name + ".kirsrc")], cwd=work, env=env)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr
                    or marker.exists() or output.read_text() != "previous artifact\n"):
                raise RuntimeError(f"{name} did not reject during {command[0]}: {result.stderr}")
        return {"case": name, "diagnostic": diagnostic}

    rejected = []
    for name, text, native, diagnostic in cases:
        (work / (name + ".kirsrc")).write_text(text)
        adapter.write_text(native)
        rejected.append(reject(name, diagnostic))

    proxy = work / "checker-proxy"
    proxy.write_text("""#!/usr/bin/env python3
import json
import os
import subprocess
import sys

result = subprocess.run([os.environ["RETURNS_INTO_KOICHIRO"], *sys.argv[1:]], capture_output=True)
target = "returns-into-control.cpp" if os.environ["REPORT_CHANGE"] == "finding" else "checked.cpp"
if sys.argv[1] == "--format=json" and any(a.endswith("/" + target) for a in sys.argv):
    report = json.loads(result.stdout)
    if target == "returns-into-control.cpp":
        report["findings"] = []
    else:
        report["scope"][0]["axes"].pop("references")
    print(json.dumps(report))
else:
    sys.stdout.buffer.write(result.stdout)
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    adapter.write_text(header)
    for name, field, diagnostic in (
            ("missing-return-finding", "finding", "@returns_into control did not detect REF_RETURN_UNDECLARED"),
            ("missing-reference-axis", "scope", "@returns_into requires file-wide Koichiro references verification")):
        (work / (name + ".kirsrc")).write_text(program)
        env = dict(os.environ, RETURNS_INTO_KOICHIRO=str(checker), REPORT_CHANGE=field)
        rejected.append(reject(name, diagnostic, proxy, env))
    return rejected


def verify(root, driver, checker, compiler):
    helper = root / "scripts/verify-koichiro-contracts.py"
    spec = importlib.util.spec_from_file_location("contract_checks", helper)
    contracts = importlib.util.module_from_spec(spec)
    sys.dont_write_bytecode = True
    spec.loader.exec_module(contracts)
    checks = contracts.load_checks(root)
    source = root / "examples/koichiro-checks/returns-into.kirsrc"
    catalog = source.parent / "returns-into/bindings.json"
    reference = catalog.with_name("reference.cpp")
    paths = (Path(__file__).resolve(), source, catalog, catalog.with_name("adapter.hpp"), reference,
             helper, root / "scripts/verify-bootstrap.py")
    inputs = {str(p.relative_to(root)): checks.digest(p) for p in paths}
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-returns-into-") as tmp:
        work = Path(tmp)

        def command(*args):
            return checks.invoke([driver, *args, "-cpp-bindings", catalog, "-koichiro", checker, source], cwd=work)

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        module = json.loads(checks.require_success(command("emit", "-emit", "kir"), "checked KIR"))
        imports = {f["name"]: f["cppReturnsInto"] for f in module["functions"] if f.get("requireKoichiro")}
        if imports != {"Select": "input", "SelectEmpty": "input"}:
            raise RuntimeError(f"missing returned-pointer contracts in KIR: {imports}")
        report["checkedImports"] = imports
        cpp = checks.require_success(command("emit", "-executable"), "checked C++")
        if cpp.count("/* @returns_into(input) */") != 1 or cpp.count("/* @counted_by(input: count) */") != 1:
            raise RuntimeError("the aliases did not share one annotated definition")
        if cpp.count("Koichiro checked returned-pointer provenance for input") != 2:
            raise RuntimeError("checked wrappers lost returned-pointer evidence")
        unit = work / "generated.cpp"
        unit.write_text(cpp)
        report["scope"] = reference_scope(checks, checker, unit, work)
        report["referenceScope"] = reference_scope(checks, checker, reference, work)
        native = work / "reference"
        checks.require_success(checks.invoke([compiler, "-std=c++20", "-Wall", "-Wextra", "-Werror",
                                              "-O2", reference, "-o", native], cwd=work), "handwritten C++ build")
        out = checks.require_success(checks.invoke([native], cwd=work), "handwritten C++ output")
        if out != "42\n" or checks.require_success(command("run", "-cxx", compiler), "pomec run") != out:
            raise RuntimeError("generated result differs from handwritten C++")
        report["stdout"] = out
        report["memory"] = [checks.check_program(compiler, unit, [], work, mode, out)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts.leak_sanitizer(checks, compiler, unit, work, out))
        report["rejections"] = check_rejections(checks, driver, checker, source, catalog, work)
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
