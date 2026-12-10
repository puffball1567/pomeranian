#!/usr/bin/env python3
"""Verify Koichiro comment attachment, formatting and fail-closed staging."""
import argparse
import importlib.util
import json
from pathlib import Path
import sys
import tempfile


def verify(root, driver, checker):
    verifier = root / "scripts/verify-koichiro-contracts.py"
    spec = importlib.util.spec_from_file_location("koichiro_contract_checks", verifier)
    module = importlib.util.module_from_spec(spec)
    sys.dont_write_bytecode = True
    spec.loader.exec_module(module)
    checks = module.load_checks(root)
    source = root / "examples/koichiro-checks/default-contracts.kirsrc"
    borrow_header = root / "internal/cppfrontendtest/testdata/verified_borrow.hpp"
    frontend = driver.with_name("pomeranian-frontend")
    report = {
        "schemaVersion": 1,
        "sourceFiles": {str(path.relative_to(root)): checks.digest(path)
                        for path in (Path(__file__).resolve(), source, verifier, borrow_header,
                                     root / "scripts/verify-bootstrap.py")},
        "toolSHA256": {key: checks.digest(path) for key, path in
                       (("pomec", driver), ("frontend", frontend), ("koichiro", checker))},
    }
    with tempfile.TemporaryDirectory(prefix="pomec-koichiro-comments-verification-") as scratch:
        work = Path(scratch)

        def command(*args):
            return checks.invoke([driver, *args], cwd=work)

        def emit(path, kind):
            return checks.require_success(command("emit", "-emit", kind, "-koichiro", checker, path), kind)

        report["koichiroVersion"] = checks.require_success(
            checks.invoke([checker, "--version"], cwd=work), "Koichiro version").strip()
        cpp = emit(source, "cpp")
        if "// @invariant(p0 >= 10)" not in cpp or "// @invariant(value >= 10)" in cpp:
            raise RuntimeError("the comment did not use the generated parameter name")
        formatted = work / "formatted.kirsrc"
        formatted.write_bytes(source.read_bytes().replace(b"\n", b"\r\n"))
        checks.require_success(command("fmt", "-w", formatted), "format CRLF input")
        if emit(formatted, "cpp") != cpp or emit(formatted, "kir") != emit(source, "kir"):
            raise RuntimeError("formatting changed a Koichiro annotation")
        report["formattingPreservedCPPAndKIR"] = True

        ordinary = work / "ordinary.kirsrc"
        ordinary.write_text(
            "/* @unknown block comment */\n"
            "// This comment mentions @unknown.\n"
            "function result(): int64 {\n"
            "  const text = \"// @unknown\"; // @unknown inline comment\n"
            "  return len(text) + 31;\n"
            "}\n"
        )
        if any(fn.get("sourceKoichiro") for fn in json.loads(emit(ordinary, "kir"))["functions"]):
            raise RuntimeError("ordinary comments or strings activated Koichiro annotations")
        report["ordinaryCommentsIgnored"] = True
        report["verifiedImport"] = checked_import(command, checks, checker, borrow_header, work)

        cases = [
            ("bare-annotation", "@must_use\nfunction result(): int64 { return 42; }", "expected 'function'"),
            ("unknown-annotation", "// @unknown\nfunction result(): int64 { return 42; }", "unknown Koichiro annotation"),
            ("embedded-code", "// @must_use function other(): int64 { return 1; }\n"
             "function result(): int64 { return 42; }", "unexpected text after Koichiro comment annotation"),
            ("duplicate", "// @must_use\n// @must_use\n"
             "function result(): int64 { return 42; }", "duplicate @must_use annotation"),
            ("detached-type", "// @must_use\ntype Number = int64;\n"
             "function result(): int64 { return 42; }", "Koichiro comment requires a supported"),
            ("detached-export", "// @must_use\nexport {result};\n"
             "function result(): int64 { return 42; }", "Koichiro comment requires a supported"),
            ("trailing", "function result(): int64 { return 42; }\n// @koichiro",
             "Koichiro comment requires a supported"),
            ("invalid-call", "// @invariant(n >= 2)\nfunction f(n: int64): int64 { return n; }\n"
             "function result(): int64 { return f(1); }", "INVARIANT_NOT_MAINTAINED"),
        ]
        spy = work / "compiler-spy"
        spy.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
        spy.chmod(0o700)
        previous = work / "previous.cpp"
        previous.write_text("existing output\n")
        report["rejections"] = []
        for name, source_text, diagnostic in cases:
            path = work / (name + ".kirsrc")
            path.write_text(source_text + "\n")
            for args in (("emit", "-o", previous), ("run", "-cxx", spy)):
                result = command(*args, "-koichiro", checker, path)
                if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr
                        or previous.read_text() != "existing output\n" or (work / "compiler-invoked").exists()):
                    raise RuntimeError(f"{name} {args[0]} did not fail closed: {result.stderr}")
            report["rejections"].append({"case": name, "diagnostic": diagnostic, "commands": ["emit", "run"]})
        report["moduleAttachment"] = check_modules(emit, work)
    return report


def checked_import(command, checks, checker, header, work):
    local_header = work / header.name
    local_header.write_bytes(header.read_bytes())
    catalog = work / "bindings.json"
    catalog.write_text(json.dumps({
        "version": 1, "libraries": [{"name": "numbers", "functions": [{
            "name": "Sum", "parameters": [{"name": "values", "type": "array:4:i64"}], "result": "i64",
            "contract": {"header": header.name, "symbol": "checked_borrow_sum", "borrowParameter": "input",
                         "effects": "stateful", "noThrow": True, "safety": "trusted", "noEscape": True,
                         "trustReason": "The adapter sums the assigned read-only input range.",
                         "parameterPassing": ["const-buffer"]},
        }]}],
    }))
    source = work / "native.kirsrc"
    source.write_text('// @koichiro\nimport cpp {Sum} from "numbers";\n'
                      'function result(): int64 { return Sum([39, 1, 1, 1]); }\n')
    args = ("emit", "-emit", "kir", "-cpp-bindings", catalog, "-koichiro", checker, source)
    section = json.loads(checks.require_success(command(*args), "checked native import"))
    if not any(fn.get("requireKoichiro") for fn in section["functions"]):
        raise RuntimeError("native import comment lost its verification requirement")
    local_header.write_text(local_header.read_text().replace("// @borrows(input)\n", ""))
    missing = command(*args)
    if missing.returncode != 1 or missing.stdout or "verification" not in missing.stderr:
        raise RuntimeError("a native import without a verified borrow contract was accepted")
    return "required verification reached Koichiro; a missing borrow contract was rejected"


def check_modules(emit, work):
    exported = work / "module.kirsrc"
    exported.write_text("type Number = int64\n"
                        "const base: Number = 41\n"
                        "// @must_use\n"
                        "export default function answer(): Number { return base + 1 }\n")
    entry = work / "importer.kirsrc"
    entry.write_text('import answer from "./module.kirsrc"\n'
                     'function result(): int64 { return answer() }\n')
    functions = json.loads(emit(entry, "kir"))["functions"]
    if sum(bool(fn.get("mustUseResult")) for fn in functions) != 1:
        raise RuntimeError("the annotation detached from the exported function")
    return "comment after semicolonless declarations stayed on the imported default function"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    args = parser.parse_args()
    root = Path(__file__).resolve().parent.parent
    report = verify(root, args.driver.resolve(), args.koichiro.resolve())
    args.report.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
