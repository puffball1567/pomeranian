#!/usr/bin/env python3
"""Verify source @counted_by on a native fixed-array borrow."""
import argparse
import importlib.util
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile


def check_rejections(checks, driver, checker, sample, work):
    bindings = work / "bindings.json"
    shutil.copyfile(sample / bindings.name, bindings)
    adapter = work / "adapter.hpp"
    header = (sample / adapter.name).read_text()
    source = (sample / "main.kirsrc").read_text()
    cases = [
        ("off-by-one", source, header.replace("i < count", "i <= count"), "INAPPROPRIATE_BOUND"),
        ("stale-header-bound", source, header.replace("inline std::uint64_t", "// @counted_by(input: count + 100)\ninline std::uint64_t")
         .replace("i < count", "i <= count"), "INAPPROPRIATE_BOUND"),
        ("wrong-pointer", source.replace("input: count", "wrong: count"), header, "borrowed native pointer"),
        ("wrong-count-position", source.replace("input: count", "input: bias"), header, "count argument 3"),
        ("missing-native-borrow", source, header.replace("// @borrows(input)\n", ""), "fully verified memory coverage"),
        ("ambiguous-definition-line", source, header.replace(
            "accumulate_buffer(std::uint64_t bias",
            "accumulate_buffer(/* @counted_by(input: bias)\n*/ std::uint64_t bias"),
         "conflicts with an annotation later"),
        ("source-function", "// @counted_by(input: count)\nfunction result(): uint64 { return 42 }\n",
         header, "@counted_by requires import cpp"),
    ]
    spy = work / "compiler-spy"
    spy.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    spy.chmod(0o700)
    marker = work / "compiler-invoked"
    output = work / "retained.cpp"
    output.write_text("previous output\n")

    def check(path, tool, diagnostic, env=None):
        for args in (("emit", "-o", output), ("run", "-cxx", spy)):
            result = checks.invoke([driver, *args, "-cpp-bindings", bindings, "-koichiro", tool, path],
                                   cwd=work, env=env)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr
                    or marker.exists() or output.read_text() != "previous output\n"):
                raise RuntimeError(f"{path.name} did not reject during {args[0]}: {result.stderr}")

    rejected = []
    for name, text, native, diagnostic in cases:
        path = work / (name + ".kirsrc")
        path.write_text(text)
        adapter.write_text(native)
        check(path, checker, diagnostic)
        rejected.append({"case": name, "diagnostic": diagnostic})

    mismatched = json.loads(bindings.read_text())
    mismatched["libraries"][0]["functions"][1]["contract"]["nativeArgumentOrder"] = [1, 0, 2]
    bindings.write_text(json.dumps(mismatched))
    path = work / "conflicting-alias.kirsrc"
    path.write_text(source.replace('import cpp { Sum, Empty } from "checked"',
                                   'import cpp { Sum } from "checked"\nimport cpp { Empty } from "checked"'))
    adapter.write_text(header)
    diagnostic = "disagrees with the @counted_by pointer/count positions"
    check(path, checker, diagnostic)
    rejected.append({"case": "conflicting-unannotated-binding", "diagnostic": diagnostic})
    shutil.copyfile(sample / bindings.name, bindings)

    proxy = work / "missing-native-bounds"
    proxy.write_text(
        "#!/usr/bin/env python3\n"
        "import json, os, subprocess, sys\n"
        "run = subprocess.run([os.environ['COUNTED_KOICHIRO'], *sys.argv[1:]], capture_output=True)\n"
        "if run.returncode == 0 and sys.argv[1] == '--format=json' and any(a.endswith('/checked.cpp') for a in sys.argv):\n"
        "    report = json.loads(run.stdout)\n"
        "    del report['scope'][0]['axes']['bounds']\n"
        "    print(json.dumps(report))\n"
        "else:\n"
        "    sys.stdout.buffer.write(run.stdout)\n"
        "sys.exit(run.returncode)\n"
    )
    proxy.chmod(0o700)
    path = work / "missing-scope.kirsrc"
    path.write_text(source)
    adapter.write_text(header)
    diagnostic = "requires file-wide Koichiro bounds verification"
    check(path, proxy, diagnostic, dict(os.environ, COUNTED_KOICHIRO=str(checker)))
    rejected.append({"case": "missing-native-bounds-scope", "diagnostic": diagnostic})
    return rejected


def verify(root, driver, checker, compiler):
    helper = root / "scripts/verify-koichiro-contracts.py"
    spec = importlib.util.spec_from_file_location("contract_checks", helper)
    contracts = importlib.util.module_from_spec(spec)
    sys.dont_write_bytecode = True
    spec.loader.exec_module(contracts)
    checks = contracts.load_checks(root)
    sample = root / "examples/koichiro-checks/counted-import"
    files = (Path(__file__).resolve(), helper, root / "scripts/verify-bootstrap.py", *sorted(sample.iterdir()))
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    inputs = {str(f.relative_to(root)): checks.digest(f) for f in files}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-counted-import-") as temporary:
        work = Path(temporary)
        source = sample / "main.kirsrc"
        binding_args = ("-cpp-bindings", sample / "bindings.json", "-koichiro", checker, source)

        def command(*args):
            return checks.invoke([driver, *args, *binding_args], cwd=work)

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        data = json.loads(checks.require_success(command("emit", "-emit", "kir"), "checked KIR"))
        imported = {f["name"]: f["cppCountedBy"] for f in data["functions"] if f.get("requireKoichiro")}
        expected = {"pointer": "input", "count": "count"}
        if imported != {"Sum": expected, "Empty": expected}:
            raise RuntimeError(f"counted native mapping missing from KIR: {imported}")
        report["countedImports"] = imported
        unit = work / "generated.cpp"
        cpp = checks.require_success(command("emit", "-executable"), "checked C++")
        if cpp.count("/* @counted_by(input: count) */") != 1 or cpp.count("Koichiro checked bounds for input using count") != 2:
            raise RuntimeError("generated C++ lost the frozen adapter or its bounds evidence")
        unit.write_text(cpp)
        report["scope"] = checks.gate(checker, unit, [], work)
        reference = sample / "reference.cpp"
        report["referenceScope"] = checks.gate(checker, reference, [], work)
        binary = work / "reference"
        checks.require_success(checks.invoke([compiler, "-std=c++20", "-Wall", "-Wextra", "-Werror",
                                              "-O2", reference, "-o", binary], cwd=work), "handwritten C++ build")
        stdout = checks.require_success(checks.invoke([binary], cwd=work), "handwritten C++ output")
        if checks.require_success(command("run", "-cxx", compiler), "pomec run") != stdout or stdout != "42\n":
            raise RuntimeError("counted native adapter differed from handwritten C++")
        report["stdout"] = stdout
        report["memory"] = [checks.check_program(compiler, unit, [], work, mode, stdout)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts.leak_sanitizer(checks, compiler, unit, work, stdout))
        report["rejections"] = check_rejections(checks, driver, checker, sample, work)
        memory = checks.invoke(["valgrind", "--error-exitcode=99", "--leak-check=full",
                                tools["frontend"], "--source-file", work / "source-function.kirsrc"], cwd=work)
        if (memory.returncode != 1 or memory.stdout or "@counted_by requires import cpp" not in memory.stderr
                or "in use at exit: 0 bytes in 0 blocks" not in memory.stderr or "ERROR SUMMARY: 0 errors" not in memory.stderr):
            raise RuntimeError(f"frontend rejection memory check failed: {memory.stderr}")
        report["frontendMemcheck"] = {
            "exit": memory.returncode,
            "memory": [line.split("==")[-1].strip() for line in memory.stderr.splitlines()
                       if "in use at exit:" in line or "ERROR SUMMARY:" in line],
        }
    if (any(checks.digest(root / path) != digest for path, digest in inputs.items())
            or any(checks.digest(path) != hashes[name] for name, path in tools.items())):
        raise RuntimeError("verification inputs changed")
    return report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    options = parser.parse_args()
    root = Path(__file__).resolve().parent.parent
    compiler = Path(shutil.which("clang++")).absolute()
    result = verify(root, options.driver.resolve(), options.koichiro.resolve(), compiler)
    options.report.write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    main()
