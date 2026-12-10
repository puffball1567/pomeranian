#!/usr/bin/env python3
"""Check intrusive-list contracts, runtime equivalence and leak diagnostics."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import tempfile


LIST = "// @list PomeListNode { link: next }"
DRAINS = "// @drains(head)"


def rejections(checks, driver, checker, fixture, work):
    catalog = work / "bindings.json"
    shutil.copyfile(fixture / "bindings.json", catalog)
    adapter = work / "adapter.hpp"
    header = (fixture / adapter.name).read_text()
    program = (fixture / "main.kirsrc").read_text()
    compiler = work / "compiler-spy"
    compiler.write_text('#!/bin/sh\n: > "${0%/*}/compiler-invoked"\nexit 91\n')
    compiler.chmod(0o700)
    artifact = work / "retained.cpp"
    artifact.write_text("previous artifact\n")

    def reject(name, source, native, diagnostic, tool=checker, env=None):
        path = work / (name + ".kirsrc")
        path.write_text(source)
        adapter.write_text(native)
        for command in (("emit", "-o", artifact), ("run", "-cxx", compiler)):
            result = checks.invoke([driver, *command, "-cpp-bindings", catalog, "-koichiro", tool, path],
                                   cwd=work, env=env)
            if (result.returncode != 1 or result.stdout or diagnostic not in result.stderr
                    or (work / "compiler-invoked").exists() or artifact.read_text() != "previous artifact\n"):
                raise RuntimeError(f"{name} did not reject {command[0]} before native compilation: {result.stderr}")
        return {"case": name, "diagnostic": diagnostic, "commands": ["emit", "run"]}

    malformed = [
        ("unpaired", program.replace(DRAINS + "\n", "", 1), header,
         "@list and @drains require one annotated C++ import together"),
        ("source-function", LIST + "\n" + DRAINS + "\nfunction result(): uint64 { return 42 }\n", header,
         "@list and @drains require import cpp"),
        ("wrong-link", program.replace("link: next", "link: other"), header,
         "requires one local struct PomeListNode with self-link other"),
        ("wrong-head", program.replace("@drains(head)", "@drains(node)"), header,
         "requires a native for loop starting at that head"),
        ("duplicate-native", program, header.replace("// @initcheck", LIST + "\n// @initcheck"),
         "declare @list and @drains either at the C++ import or in its native header"),
        ("conditional-release", program, header.replace("    free(node);", "    if (node->value) {\n      free(node);\n    }"),
         "requires a straight-line loop body with an unconditional release"),
        ("release-after-early-continue", program, header.replace("    free(node);", "    if (!node->value) continue;\n    free(node);"),
         "requires a straight-line loop body with an unconditional release"),
        ("rewritten-next", program, header.replace("    free(node);", "    following = nullptr;\n    free(node);"),
         "permits only scalar accumulation between saving the link and releasing the node"),
        ("conditional-drain-loop", program, header.replace("  for (node", "  if (count > 1) for (node"),
         "requires a loop at native function scope"),
    ]
    result = [reject(*case) for case in malformed]
    proxy = work / "checker-proxy"
    proxy.write_text("""#!/usr/bin/env python3
import json
import os
import subprocess
import sys

args = sys.argv[1:]
result = subprocess.run([os.environ["LIST_KOICHIRO"], *args], capture_output=True)
if args[0] == "--format=json" and any(a.endswith("/list-0-undrained.cpp") for a in args):
    report = json.loads(result.stdout)
    for finding in report["findings"]:
        if finding["code"] == "CONTRACT_NOT_HONORED":
            finding["line"] += 1
    print(json.dumps(report))
else:
    sys.stdout.buffer.write(result.stdout)
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
""")
    proxy.chmod(0o700)
    result.append(reject("misplaced-drain-finding", program, header,
                         "lacks the expected @drains(head) diagnostic", proxy,
                         dict(os.environ, LIST_KOICHIRO=str(checker))))
    return result


def static_controls(checks, checker, unit, cpp, work):
    line = cpp[:cpp.index("/* @drains(head) */")].count("\n") + 1
    cases = (
        ("unlisted", cpp.replace(LIST, "// removed list declaration"), "names no intrusive collection"),
        ("undrained", cpp.replace("free(node);", "(void)node;"), "no element is released"),
    )
    evidence = {}
    for name, code, detail in cases:
        path = work / (name + ".cpp")
        path.write_text(code)
        result = checks.invoke([checker, "--format=json", path, "--", "-std=c++20"], cwd=work)
        findings = json.loads(result.stdout)["findings"]
        matches = [f for f in findings if f["file"] == str(path) and f["line"] == line
                   and f["code"] == "CONTRACT_NOT_HONORED" and f["severity"] == "error"
                   and "@drains(head)" in f["message"] and detail in f["message"]]
        if result.returncode != 1 or len(matches) != 1:
            raise RuntimeError(f"{name} control did not reject the drain in {unit.name}: {findings}")
        evidence[name] = {key: matches[0][key] for key in ("line", "code", "severity", "message")}
    return evidence


def frontend_memcheck(command, frontend, module, work):
    wrapper = work / "frontend-valgrind"
    wrapper.write_text('''#!/bin/sh
exec valgrind --error-exitcode=99 --leak-check=full --show-leak-kinds=all \\
  --errors-for-leak-kinds=all --log-file="$LIST_FRONTEND_LOG" "$LIST_FRONTEND" "$@"
''')
    wrapper.chmod(0o700)
    log = work / "frontend-valgrind.log"
    env = dict(os.environ, LIST_FRONTEND=str(frontend), LIST_FRONTEND_LOG=str(log))
    result = json.loads(command("emit", "-emit", "kir", "-frontend", wrapper, env=env))
    expected = ("in use at exit: 0 bytes in 0 blocks", "ERROR SUMMARY: 0 errors")
    if result != module or not all(text in log.read_text() for text in expected):
        raise RuntimeError("Valgrind did not establish a clean frontend parse and lowering")
    return {"exit": 0, "memory": list(expected)}


def verify(root, driver, checker, compiler, revision):
    helper = root / "scripts/verify-koichiro-contracts.py"
    contracts = runpy.run_path(str(helper))
    checks = contracts["load_checks"](root)
    fixture = root / "examples/koichiro-checks/intrusive-list"
    tools = {"pomec": driver, "frontend": driver.with_name("pomeranian-frontend"),
             "koichiro": checker, "cxx": compiler}
    paths = [Path(__file__).resolve(), *sorted(fixture.iterdir()), helper, root / "scripts/verify-bootstrap.py"]
    inputs = {str(path.relative_to(root)): checks.digest(path) for path in paths}
    hashes = {key: checks.digest(path) for key, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": inputs, "toolSHA256": hashes, "koichiroRevision": revision}
    with tempfile.TemporaryDirectory(prefix="pomec-intrusive-list-") as tmp:
        work = Path(tmp)
        source = fixture / "main.kirsrc"
        catalog = fixture / "bindings.json"
        reference = fixture / "reference.cpp"

        def command(*args, env=None):
            return checks.require_success(checks.invoke(
                [driver, *args, "-cpp-bindings", catalog, "-koichiro", checker, source], cwd=work, env=env), args[0])

        report["koichiroVersion"] = checks.require_success(checks.invoke([checker, "--version"], cwd=work), "version").strip()
        module = json.loads(command("emit", "-emit", "kir"))
        imports = {f["name"]: f["cppList"] for f in module["functions"] if f.get("requireKoichiro")}
        metadata = {"nodeType": "PomeListNode", "link": "next", "head": "head"}
        if imports != {"Sum": metadata, "Empty": metadata}:
            raise RuntimeError(f"incorrect native list contracts in KIR: {imports}")
        report["checkedImports"] = imports
        report["frontendMemcheck"] = frontend_memcheck(command, tools["frontend"], module, work)
        cpp = command("emit", "-executable")
        if cpp.count(LIST) != 1 or cpp.count("/* @drains(head) */") != 1:
            raise RuntimeError("the two imports did not share one annotated definition")
        if cpp.count("Koichiro checked the intrusive list PomeListNode::next and drain of head") != 2:
            raise RuntimeError("generated wrappers did not retain check evidence")
        unit = work / "generated.cpp"
        unit.write_text(cpp)
        report["generatedSHA256"] = checks.digest(unit)
        report["scope"] = checks.gate(checker, unit, [], work)
        report["referenceScope"] = checks.gate(checker, reference, [], work)
        results = checks.invoke([checker, "--format=json", unit, "--", "-std=c++20"], cwd=work)
        flows = json.loads(checks.require_success(results, "Koichiro list flow"))["coverage"]["flows"]
        if sum(flow["entry"] == "sum_list" and flow["verified"] and not flow["blockers"] for flow in flows) != 1:
            raise RuntimeError("Koichiro lacks a verified flow for sum_list")
        report["verifiedFlow"] = "sum_list"
        report["staticControls"] = static_controls(checks, checker, unit, cpp, work)
        report["rejections"] = rejections(checks, driver, checker, fixture, work)
        native = work / "reference"
        checks.require_success(checks.invoke([compiler, "-std=c++20", "-Wall", "-Wextra", "-Werror",
                                              "-O2", reference, "-o", native], cwd=work), "reference C++ build")
        expected = checks.require_success(checks.invoke([native], cwd=work), "reference C++")
        if expected != "42\n" or command("run", "-cxx", compiler) != expected:
            raise RuntimeError("generated result differs from handwritten C++")
        report["stdout"] = expected
        report["memory"] = [checks.check_program(compiler, unit, [], work, mode, expected)
                            for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        report["memory"].append(contracts["leak_sanitizer"](checks, compiler, unit, work, expected))
    if (any(checks.digest(root / path) != digest for path, digest in inputs.items())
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
    report = verify(root, args.driver.resolve(), args.koichiro.resolve(),
                    Path(shutil.which("clang++")).absolute(), args.koichiro_revision)
    args.report.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
