#!/usr/bin/env python3
"""Verify source-selected Kenbi analysis with a baseline and reference-capable checker."""
import argparse
import importlib.util
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile


def load_checks(root):
    spec = importlib.util.spec_from_file_location("bootstrap_checks", root / "scripts/verify-bootstrap.py")
    checks = importlib.util.module_from_spec(spec)
    saved = sys.dont_write_bytecode
    sys.dont_write_bytecode = True
    try:
        spec.loader.exec_module(checks)
    finally:
        sys.dont_write_bytecode = saved
    return checks


def check_scope(checks, checker, unit, work, extra):
    result = checks.invoke([checker, "--format=json", unit, "--", "-std=c++20"], cwd=work)
    report = json.loads(checks.require_success(result, "generated-unit scope"))
    scope, = report["scope"]
    axes = ("ownership", "bounds", "initialisation", *extra)
    if report["findings"] or report["coverage"]["red"] or report["coverage"]["unsafeVouches"]:
        raise RuntimeError("generated unit had findings, Red counts or vouches")
    for name in axes:
        axis = scope["axes"][name]
        if axis["mode"] != "file" or axis["checked"] != scope["functions"] or axis["unchecked"]:
            raise RuntimeError(f"{name} was not enabled across the generated file")
    return {"axes": axes, "functionEntries": scope["functions"]}


def check_incomplete_report(command, checker, work, source, axis):
    proxy = work / "partial-checker"
    proxy.write_text(
        "#!/usr/bin/env python3\n"
        "import json, os, subprocess, sys\n"
        'checked = subprocess.run([os.environ["POMEC_REAL_KENBI"], *sys.argv[1:]], capture_output=True)\n'
        "if checked.returncode == 0:\n"
        "    report = json.loads(checked.stdout)\n"
        '    report["scope"][0]["axes"][os.environ["POMEC_OMIT_AXIS"]] = {"mode": "off", "checked": 0, "unchecked": []}\n'
        "    print(json.dumps(report))\n"
        "else:\n"
        "    sys.stdout.buffer.write(checked.stdout)\n"
        "sys.exit(checked.returncode)\n"
    )
    proxy.chmod(0o700)
    env = dict(os.environ, POMEC_REAL_KENBI=str(checker), POMEC_OMIT_AXIS=axis)
    retained = work / "retained.cpp"
    retained.write_text("previous generated artifact\n")
    for args in (["emit", "-o", retained], ["run"]):
        rejected = command(*args, "-kenbi", proxy, source, env=env)
        if (rejected.returncode != 1 or rejected.stdout or f"kenbi {axis} scope" not in rejected.stderr
                or retained.read_text() != "previous generated artifact\n"):
            raise RuntimeError(f"missing required {axis} scope did not stop the command")


def check_configured_boundary(checks, checker, work):
    outcomes = {}
    for ext in ("c", "cpp"):
        filename = "entry." + ext
        (work / filename).write_text("int answer(void) { return 42; }\n")
        profile = work / (ext + "-safety.json")
        profile.write_text(json.dumps({
            "schemaVersion": 1, "kind": "project", "id": "check.effects",
            "sources": [filename], "contracts": [],
            "profiles": {"entry": {"forbid": ["heap_allocate"]}},
            "checks": [{"file": filename, "function": "answer", "profile": "entry"}],
        }))
        result = checks.invoke([checker, "--format=json", "--safety=" + str(profile)], cwd=work)
        report = json.loads(result.stdout)
        outcomes[ext] = {"status": report["status"], "accepted": report["accepted"], "exit": result.returncode}
    if (not outcomes["c"]["accepted"] or outcomes["c"]["exit"] != 0
            or outcomes["cpp"]["accepted"] or outcomes["cpp"]["status"] != "unverified"):
        raise RuntimeError(f"Configured safety capability boundary changed: {outcomes}")
    return outcomes


def owning_reference(checks, checker, cxx, unit, work):
    scope = checks.gate(checker, unit, [], work)
    program = work / "cpp-owning-reference"
    checks.require_success(checks.invoke(
        [cxx, "-std=c++20", "-Wall", "-Wextra", "-Werror", unit, "-o", program], cwd=work),
        "handwritten owning-vector build")
    expected = checks.require_success(checks.invoke([program], cwd=work), "handwritten owning-vector output")
    return expected, scope


def verify(root, driver, stable, advanced, cxx):
    checks = load_checks(root)
    inputs = checks.smoke_inputs(root)
    sample = root / "examples/kenbi-checks"
    owning_source = root / "examples/owned-array-methods.kirsrc"
    owning_cpp = sample / "owning-vector.cpp"
    for path in [root / "scripts/verify-kenbi-axes.py", owning_source, owning_cpp, *sorted(sample.glob("*.kirsrc"))]:
        inputs[path.relative_to(root).as_posix()] = checks.digest(path)
    tools = {"pomec": driver, "frontend": driver.parent / "pomeranian-frontend",
             "baselineKenbi": stable, "referenceKenbi": advanced, "cxx": cxx}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 1, "sourceFiles": inputs, "toolSHA256": hashes, "examples": []}
    with tempfile.TemporaryDirectory(prefix="pomec-kenbi-axes-") as scratch:
        work = Path(scratch)

        def command(*args, env=None, success=None):
            result = checks.invoke([driver, *args], cwd=work, env=env)
            if success is not None:
                checks.require_success(result, success)
            return result

        report["checkerVersions"] = {
            name: checks.require_success(checks.invoke([tools[name], "--version"], cwd=work), name).strip()
            for name in ("baselineKenbi", "referenceKenbi")
        }
        reference, report["handwrittenScope"] = checks.build_reference(
            root, stable, cxx, [root / "examples/native-string-arrays"], work)
        annotated = sample / "main.kirsrc"
        ir = command("emit", "-kenbi", stable, "-emit", "kir", annotated, success="annotated KIR")
        functions = json.loads(ir.stdout)["functions"]
        if {check for fn in functions for check in fn.get("kenbiChecks", [])} != {"locks", "taggedUnions"}:
            raise RuntimeError("source module or block requirements were dropped")
        project = work / "pomec.json"
        project.write_text(json.dumps({"version": 1, "entry": str(root / "examples/quickstart/main.kirsrc"),
                                       "kenbiChecks": ["locks"], "tools": {"kenbi": str(stable)}}))
        project_ir = command("emit", "-project", project, "-kenbi-checks", "taggedUnions",
                             "-emit", "kir", success="additive project and CLI checks")
        if json.loads(project_ir.stdout)["kenbiChecks"] != ["locks", "taggedUnions"]:
            raise RuntimeError("project and CLI requirements were not both transported")
        check_incomplete_report(command, stable, work, annotated, "locks")
        base_source = sample / "base-axes.kirsrc"
        base_ir = command("emit", "-kenbi", advanced, "-emit", "kir", base_source,
                          success="explicit bounds and initialization")
        base_axes = {fn["name"]: fn["kenbiChecks"] for fn in json.loads(base_ir.stdout)["functions"]}
        if base_axes != {"selectAnswer": ["bounds"], "result": ["initialisation"]}:
            raise RuntimeError(f"mandatory axis comments did not attach to their source functions: {base_axes}")
        project.write_text(json.dumps({"version": 1, "entry": str(base_source), "kenbiChecks": ["bounds"],
                                       "tools": {"kenbi": str(advanced)}}))
        base_project = command("emit", "-project", project, "-kenbi-checks", "initialisation",
                               "-emit", "kir", success="explicit project and CLI bounds and initialization")
        if json.loads(base_project.stdout)["kenbiChecks"] != ["bounds", "initialisation"]:
            raise RuntimeError("mandatory checks requested in project and CLI were not transported")
        report["explicitBaseAxes"] = base_axes
        for axis in ("bounds", "initialisation"):
            check_incomplete_report(command, advanced, work, base_source, axis)
        older = command("emit", "-kenbi", stable, sample / "references.kirsrc")
        if older.returncode != 1 or older.stdout or "kenbi references scope" not in older.stderr:
            raise RuntimeError("checker without reference support incorrectly passed")
        report["rejections"] = ["missing-generated-lock-scope:emit", "missing-generated-lock-scope:run",
                                "reference-axis-missing-from-baseline",
                                *(f"missing-generated-{axis}-scope:{entry}"
                                  for axis in ("bounds", "initialisation") for entry in ("emit", "run"))]
        owning_expected, report["handwrittenOwningScope"] = owning_reference(
            checks, stable, cxx, owning_cpp, work)
        for name, source, checker, extra, case, flags in [
            ("main", annotated, stable, ("locks", "taggedUnions"), "modules", ()),
            ("references", sample / "references.kirsrc", advanced, ("references",), "quickstart", ()),
            ("owning-vector", owning_source, advanced, ("references",), None, ("-kenbi-checks", "references")),
            ("base-axes", base_source, advanced, (), "quickstart", ()),
        ]:
            unit = work / f"{name}.cpp"
            emission = command("emit", "-executable", "-kenbi", checker, *flags, source, success="checked C++ output")
            unit.write_text(emission.stdout)
            scope = check_scope(checks, checker, unit, work, extra)
            expected = owning_expected
            if case is not None:
                expected = checks.require_success(checks.invoke([reference, case], cwd=work), "handwritten C++ output")
            native = command("run", "-kenbi", checker, *flags, source, success="checked program")
            if native.stdout != expected or "red=0" not in native.stderr:
                raise RuntimeError("generated code differs from handwritten C++")
            memory = [checks.check_program(cxx, unit, [], work, mode, expected)
                      for mode in ("asan-O2", "valgrind-O2")]
            report["examples"].append({"name": name, "scope": scope, "stdout": native.stdout,
                                       "cppStdout": expected, "memory": memory})
        report["configuredSafety"] = check_configured_boundary(checks, advanced, work)
    if any(checks.digest(root / name) != expected for name, expected in inputs.items()):
        raise RuntimeError("verification inputs changed")
    if any(checks.digest(path) != hashes[name] for name, path in tools.items()):
        raise RuntimeError("verification tools changed")
    return report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parent.parent)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--baseline-kenbi", type=Path, required=True)
    parser.add_argument("--reference-kenbi", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    args = parser.parse_args()
    cxx = Path(shutil.which("clang++")).absolute()
    data = verify(args.root.resolve(), args.driver.resolve(), args.baseline_kenbi.resolve(),
                  args.reference_kenbi.resolve(), cxx)
    args.report.write_text(json.dumps(data, indent=2) + "\n")


if __name__ == "__main__":
    main()
