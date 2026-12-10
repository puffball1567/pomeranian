#!/usr/bin/env python3
"""Verify source @unique on a checked native array borrow."""
import argparse
import importlib.util
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile


def check_rejections(checks, driver, checker, source, catalog, work):
    bindings = work / "bindings.json"
    shutil.copyfile(catalog, bindings)
    adapter = work / "adapter.hpp"
    header = catalog.with_name(adapter.name).read_text()
    text = source.read_text()
    argument_line = "  for (std::size_t i"
    # These sources go only through the static check. Their native compiler is a spy.
    alias_helper = """// @koichiro
// @borrows(left)
// @borrows(right)
// @unique(left)
inline std::uint64_t compare(const std::uint64_t* left, const std::uint64_t* right) noexcept {
  return left == right ? 1 : 0;
}
"""
    escape_helper = """inline void retain(const std::uint64_t** result, const std::uint64_t* address) noexcept {
  *result = address;
}
"""
    insert = "inline std::uint64_t accumulate_buffer"
    prefix = "// @koichiro\n// @borrows(input)\n" + insert
    alias = header.replace(prefix, alias_helper + prefix).replace(
        argument_line, "  bias += compare(input, input);\n" + argument_line)
    escape = header.replace(prefix, escape_helper + prefix).replace(
        argument_line, "  const std::uint64_t* saved = nullptr;\n  retain(&saved, input);\n" + argument_line)
    cases = [
        ("aliased-native-call", text, alias, "UNIQUE_ALIASED"),
        ("escaping-parameter", text, escape, "UNIQUE_ESCAPES"),
        ("wrong-native-parameter", text.replace("@unique(input)", "@unique(bias)"),
         header, "@unique requires the borrowed native pointer"),
        ("source-function", "// @unique(input)\nfunction result(): uint64 { return 42 }\n",
         header, "@unique requires import cpp"),
        ("duplicate-annotation", "// @unique(input)\n" + text, header, "duplicate @unique annotation"),
    ]
    spy = work / "compiler-spy"
    spy.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    spy.chmod(0o700)
    marker = work / "compiler-invoked"
    output = work / "retained.cpp"
    output.write_text("previous artifact\n")

    def reject(path, tool, diagnostic, env=None):
        for args in (("emit", "-o", output), ("run", "-cxx", spy)):
            result = checks.invoke([driver, *args, "-cpp-bindings", bindings, "-koichiro", tool, path],
                                   cwd=work, env=env)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr
                    or marker.exists() or output.read_text() != "previous artifact\n"):
                raise RuntimeError(f"{path.name} did not reject during {args[0]}: {result.stderr}")

    rejected = []
    for name, program, native, diagnostic in cases:
        path = work / (name + ".kirsrc")
        path.write_text(program)
        adapter.write_text(native)
        reject(path, checker, diagnostic)
        rejected.append({"case": name, "diagnostic": diagnostic})

    proxy = work / "missing-unique-diagnostic"
    proxy.write_text(
        "#!/usr/bin/env python3\n"
        "import json, os, subprocess, sys\n"
        "run = subprocess.run([os.environ['UNIQUE_KOICHIRO'], *sys.argv[1:]], capture_output=True)\n"
        "if sys.argv[1] == '--format=json' and any(a.endswith('/unique-control.cpp') for a in sys.argv):\n"
        "    report = json.loads(run.stdout)\n"
        "    report['findings'] = [f for f in report['findings'] if f['code'] != 'UNIQUE_ESCAPES']\n"
        "    print(json.dumps(report))\n"
        "else:\n"
        "    sys.stdout.buffer.write(run.stdout)\n"
        "sys.exit(run.returncode)\n"
    )
    proxy.chmod(0o700)
    path = work / "missing-control.kirsrc"
    path.write_text(text)
    adapter.write_text(header)
    diagnostic = "@unique control did not detect UNIQUE_ESCAPES"
    reject(path, proxy, diagnostic, dict(os.environ, UNIQUE_KOICHIRO=str(checker)))
    rejected.append({"case": "checker-missed-escape-control", "diagnostic": diagnostic})
    return rejected


def verify(root, driver, checker, compiler):
    helper = root / "scripts/verify-koichiro-contracts.py"
    spec = importlib.util.spec_from_file_location("contract_checks", helper)
    contracts = importlib.util.module_from_spec(spec)
    sys.dont_write_bytecode = True
    spec.loader.exec_module(contracts)
    checks = contracts.load_checks(root)
    source = root / "examples/koichiro-checks/unique-import.kirsrc"
    catalog = source.parent / "counted-import/bindings.json"
    reference = catalog.with_name("reference.cpp")
    paths = (Path(__file__).resolve(), source, catalog, catalog.with_name("adapter.hpp"), reference,
             helper, root / "scripts/verify-bootstrap.py")
    inputs = {str(p.relative_to(root)): checks.digest(p) for p in paths}
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": compiler}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-unique-import-") as tmp:
        work = Path(tmp)

        def command(*args):
            return checks.invoke([driver, *args, "-cpp-bindings", catalog, "-koichiro", checker, source], cwd=work)

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        module = json.loads(checks.require_success(command("emit", "-emit", "kir"), "checked KIR"))
        imports = {f["name"]: f["cppUnique"] for f in module["functions"] if f.get("requireKoichiro")}
        if imports != {"Sum": "input", "Empty": "input"}:
            raise RuntimeError(f"missing exclusive pointer contracts in KIR: {imports}")
        report["uniqueImports"] = imports
        cpp = checks.require_success(command("emit", "-executable"), "checked C++")
        if cpp.count("/* @unique(input) */") != 1 or cpp.count("/* @counted_by(input: count) */") != 1:
            raise RuntimeError("combined directives did not share one frozen definition")
        if cpp.count("Koichiro checked exclusivity of input") != 2:
            raise RuntimeError("checked wrappers lost their exclusivity evidence")
        unit = work / "generated.cpp"
        unit.write_text(cpp)
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)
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
        standalone = work / "unique-only.kirsrc"
        standalone.write_text(source.read_text().replace("// @counted_by(input: count)\n", ""))
        local_catalog = work / "bindings.json"
        shutil.copyfile(catalog, local_catalog)
        native_header = catalog.with_name("adapter.hpp").read_text()
        (work / "adapter.hpp").write_text(native_header.replace(
            "inline std::uint64_t accumulate_buffer",
            "// @counted_by(input: count)\ninline std::uint64_t accumulate_buffer"))
        independent = checks.require_success(checks.invoke(
            [driver, "emit", "-cpp-bindings", local_catalog, "-koichiro", checker, standalone], cwd=work),
            "standalone source @unique")
        if independent.count("/* @unique(input) */") != 1:
            raise RuntimeError("standalone @unique lost its attachment")
        report["standaloneUnique"] = True
        report["rejections"] = check_rejections(checks, driver, checker, source, catalog, work)
        memory = checks.invoke(["valgrind", "--error-exitcode=99", "--leak-check=full",
                                tools["frontend"], "--source-file", work / "source-function.kirsrc"], cwd=work)
        if (memory.returncode != 1 or memory.stdout or "@unique requires import cpp" not in memory.stderr
                or "in use at exit: 0 bytes in 0 blocks" not in memory.stderr or "ERROR SUMMARY: 0 errors" not in memory.stderr):
            raise RuntimeError(f"frontend rejection memory check failed: {memory.stderr}")
        report["frontendMemcheck"] = {
            "exit": memory.returncode,
            "memory": [line.split("==")[-1].strip() for line in memory.stderr.splitlines()
                       if "in use at exit:" in line or "ERROR SUMMARY:" in line],
        }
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
