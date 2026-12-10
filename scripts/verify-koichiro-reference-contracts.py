#!/usr/bin/env python3
"""Verify Array reference contracts against a real Koichiro checker."""
import argparse
import importlib.util
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile


def load(root, name):
    spec = importlib.util.spec_from_file_location(name, root / "scripts" / (name + ".py"))
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def check_rejections(checks, driver, checker, source, work):
    array = "Array<Box<int64>>"
    grow = f"function grow(items: {array}, value: int64 = 20): boolean {{ return items.push(box(value)); }}\n"
    entry = f"function result(): int64 {{ let items: {array} = []; return grow(items) ? 42 : 0; }}\n"
    cases = [
        ("false-preservation", "// @preserves(items)\n" + grow + entry, "REF_NOT_PRESERVED"),
        ("owner-replacement", "// @preserves(items)\n" +
         grow.replace("items.push(box(value))", "items.replace(0, box(value))") + entry,
         "REF_NOT_PRESERVED"),
        ("false-forwarding", "// @invalidates(items)\n" + grow +
         f"// @preserves(items)\nfunction forward(items: {array}): boolean {{ return grow(items); }}\n" +
         entry.replace("grow(items)", "forward(items)"), "REF_NOT_PRESERVED"),
        ("unknown-parameter", "// @preserves(other)\n" + grow + entry, "names an unknown parameter"),
        ("conflicting-contracts", "// @preserves(items)\n// @invalidates(items)\n" + grow + entry,
         "duplicate reference contract"),
        ("wrong-type", "// @preserves(n)\nfunction f(n: int64): int64 { return n; }\n"
         "function result(): int64 { return f(42); }\n", "@preserves requires a nonconsumed Array"),
        ("invalidates-copy", "// @invalidates(items)\n"
         "function f(items: Array<int64>): int64 { return len(items); }\n"
         "function result(): int64 { return f([42]); }\n", "@invalidates requires an Array parameter borrowed mutably"),
        ("consumption", f"// @preserves(items)\nfunction f(items: {array}): {array} {{ return items; }}\n"
         "function result(): int64 { return 42; }\n", "@preserves requires a nonconsumed Array"),
    ]
    spy = work / "compiler-spy"
    spy.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    spy.chmod(0o700)
    marker = work / "compiler-invoked"
    output = work / "retained.cpp"
    output.write_text("previous artifact\n")

    def reject(path, tool, diagnostic, env=None):
        for args in (["emit", "-o", output], ["run", "-cxx", spy]):
            run = checks.invoke([driver, *args, "-koichiro", tool, path], cwd=work, env=env)
            if (run.returncode != 1 or run.stdout or diagnostic not in run.stderr or marker.exists()
                    or output.read_text() != "previous artifact\n"):
                raise RuntimeError(f"{path.name} did not reject during {args[0]}: {run.stderr}")

    result = []
    for name, text, diagnostic in cases:
        path = work / (name + ".kirsrc")
        path.write_text(text)
        reject(path, checker, diagnostic)
        result.append({"case": name, "diagnostic": diagnostic})

    proxy = work / "incomplete-checker"
    proxy.write_text(
        "#!/usr/bin/env python3\n"
        "import json, os, pathlib, subprocess, sys\n"
        "run = subprocess.run([os.environ['REFERENCE_KOICHIRO'], *sys.argv[1:]], capture_output=True)\n"
        "if len(sys.argv) > 2 and pathlib.Path(sys.argv[2]).name == 'koichiro-positive.cpp':\n"
        "    report = json.loads(run.stdout)\n"
        "    report['findings'] = [f for f in report['findings'] if f['code'] != 'REF_NOT_PRESERVED']\n"
        "    print(json.dumps(report))\n"
        "else:\n"
        "    sys.stdout.buffer.write(run.stdout)\n"
        "sys.exit(run.returncode)\n"
    )
    proxy.chmod(0o700)
    diagnostic = "did not detect REF_NOT_PRESERVED (gatePreserved)"
    reject(source, proxy, diagnostic, dict(os.environ, REFERENCE_KOICHIRO=str(checker)))
    result.append({"case": "checker-missed-preservation-control", "diagnostic": diagnostic})
    return result


def verify(root, driver, checker, cxx):
    sys.dont_write_bytecode = True
    contracts = load(root, "verify-koichiro-contracts")
    axes = load(root, "verify-koichiro-axes")
    checks = contracts.load_checks(root)
    source = root / "examples/koichiro-checks/reference-contracts.kirsrc"
    reference = source.with_name("reference-contracts-reference.cpp")
    scripts = ("verify-koichiro-reference-contracts.py", "verify-koichiro-contracts.py", "verify-koichiro-axes.py",
               "verify-bootstrap.py")
    files = [source, reference, *(root / "scripts" / name for name in scripts)]
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"), "koichiro": checker, "cxx": cxx}
    hashes = {key: checks.digest(path) for key, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": {str(p.relative_to(root)): checks.digest(p) for p in files},
              "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-reference-contracts-") as tmp:
        work = Path(tmp)

        def command(*args):
            return checks.invoke([driver, *args, "-koichiro", checker, source], cwd=work)

        report["koichiroVersion"] = checks.require_success(
            checks.invoke([checker, "--version"], cwd=work), "checker version").strip()
        module = json.loads(checks.require_success(command("emit", "-emit", "kir"), "KIR emission"))
        found = {fn["name"]: fn["referenceEffects"] for fn in module["functions"] if "referenceEffects" in fn}
        expected = {
            "count": {"parameter_0": "preserves", "parameter_1": "preserves"},
            "grow": {"parameter_0": "invalidates"},
            "advance": {"parameter_0": "preserves", "parameter_1": "invalidates"},
            "writeFirst": {"parameter_0": "preserves"},
            "$default_count_2": {"parameter_0": "preserves", "parameter_1": "preserves"},
            "$default_grow_1": {"parameter_0": "invalidates"},
        }
        if found != expected:
            raise RuntimeError(f"reference metadata changed through KIR: {found}")
        report["referenceEffects"] = found
        unit = work / "generated.cpp"
        generated = checks.require_success(command("emit", "-executable"), "checked C++ emission")
        if any(marker not in generated for marker in ("// @preserves(p0)", "// @invalidates(p0)",
                                                       "// @preserves(p1)", "// @invalidates(p1)", "// @refcheck")):
            raise RuntimeError("generated source lost a reference annotation")
        unit.write_text(generated)
        report["scope"] = axes.check_scope(checks, checker, unit, work, ("references",))
        report["referenceScope"] = axes.check_scope(checks, checker, reference, work, ("references",))
        binary = work / "reference"
        checks.require_success(checks.invoke([cxx, "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2",
                                              reference, "-o", binary], cwd=work), "handwritten C++ build")
        stdout = checks.require_success(checks.invoke([binary], cwd=work), "handwritten C++ run")
        run = command("run", "-cxx", cxx)
        if stdout != "42\n" or checks.require_success(run, "pomec run") != stdout or "references scope=file" not in run.stderr:
            raise RuntimeError("native result or mandatory reference scope changed")
        report["stdout"] = stdout
        report["memory"] = [checks.check_program(cxx, unit, [], work, mode, stdout)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts.leak_sanitizer(checks, cxx, unit, work, stdout))
        report["frontendMemcheck"] = contracts.frontend_memcheck(checks, tools["frontend"], source, work)
        report["rejections"] = check_rejections(checks, driver, checker, source, work)
    if (any(checks.digest(root / path) != digest for path, digest in report["sourceFiles"].items())
            or any(checks.digest(path) != hashes[key] for key, path in tools.items())):
        raise RuntimeError("verification inputs changed")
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
