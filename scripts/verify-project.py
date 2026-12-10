#!/usr/bin/env python3
"""Verify explicit native projects against independent C++ and CLI overrides."""
import argparse
import importlib.util
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile


def verify(args):
    root, driver, checker = args.root.resolve(), args.driver.resolve(), args.koichiro.resolve()
    previous = sys.dont_write_bytecode
    sys.dont_write_bytecode = True
    try:
        spec = importlib.util.spec_from_file_location("bootstrap_checks", root / "scripts/verify-bootstrap.py")
        checks = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(checks)
    finally:
        sys.dont_write_bytecode = previous
    files = [root / "scripts/verify-project.py", root / "scripts/verify-bootstrap.py",
             root / checks.REFERENCE, root / "examples/projects/quickstart/pomec.json",
             root / "examples/projects/override.kirsrc"]
    files += [p for directory in ("examples/quickstart", "examples/native-string-arrays")
              for p in sorted((root / directory).rglob("*")) if p.is_file()]
    identities = {p.relative_to(root).as_posix(): checks.digest(p) for p in files}
    tool_paths = {"pomec": driver, "frontend": driver.parent / "pomeranian-frontend",
                  "koichiro": checker, "bindings": args.bindings.resolve(),
                  "cxx": Path(shutil.which("clang++")).absolute()}
    tools = {name: checks.digest(path) for name, path in tool_paths.items()}
    report = {"schemaVersion": 2, "profile": "linux/amd64-explicit-project",
              "sourceFiles": identities, "toolSHA256": tools, "examples": [], "rejections": []}
    with tempfile.TemporaryDirectory(prefix="pomec-project-smoke-") as scratch:
        work = Path(scratch)
        caller = work / "caller"
        caller.mkdir()
        # An invalid local file cannot select or alter a project implicitly.
        (caller / "pomec.json").write_text('{"version":999}')
        env = os.environ.copy()
        selected = work / "selected project"
        native = selected / "native"
        native.mkdir(parents=True)
        for name in ("api.hpp", "selections.json"):
            shutil.copy2(root / "examples/native-string-arrays" / name, native / name)
        header = work / "native-api.cpp"
        header.write_text((native / "api.hpp").read_text().replace("#pragma once\n", ""))
        report["nativeHeader"] = checks.gate(checker, header, [native], work)
        reference, report["referenceKoichiro"] = checks.build_reference(root, checker, tool_paths["cxx"], [native], work)
        catalog = native / "bindings.json"
        catalog.write_text(checks.require_success(checks.invoke(
            [tool_paths["bindings"], "-plan", native / "selections.json", "-I", native], cwd=work), "binding discovery"))
        env["KIR_KOICHIRO"] = "unavailable-environment-checker"
        run_temp = work / "run scratch"
        run_temp.mkdir()
        env["TMPDIR"] = str(run_temp)
        project = selected / "pomec.json"
        cases = [("quickstart", "examples/quickstart/main.kirsrc"),
                 ("modules", "examples/quickstart/modules.kirsrc"),
                 ("native-strings", "examples/native-string-arrays/main.kirsrc")]
        for name, source in cases:
            config = {"version": 1, "target": "linux-x86_64",
                      "entry": os.path.relpath(root / source, selected), "output": "bin/app",
                      "moduleRoot": os.path.relpath((root / source).parent, selected),
                      "optimization": 0, "boxSlots": 8, "buildTimeout": "1m", "runTimeout": "10s",
                      "tools": {"koichiro": os.path.relpath(checker, selected)},
                      "includeDirs": ["native"], "libraryDirs": ["native"], "libraries": ["m"]}
            if name == "native-strings":
                config["cppBindings"] = "native/bindings.json"
            project.write_text(json.dumps(config))
            expected = checks.require_success(checks.invoke([reference, name], cwd=caller), "C++ result")
            entry = {"name": name, "source": source, "cppStdout": expected, "executions": []}
            for optimize in (0, 2):
                # Config O0 applies in the first run; explicit CLI O2 wins next.
                options = [] if optimize == 0 else ["-O", "2"]
                built = checks.invoke([driver, "build", "-project", project, *options], cwd=caller, env=env)
                checks.require_success(built, "project build")
                if built.stdout or not (selected / "bin/app").is_file() or (caller / "bin/app").exists():
                    raise RuntimeError("project output was resolved against the caller")
                ran = checks.invoke([selected / "bin/app"], cwd=caller)
                if checks.require_success(ran, "project executable") != expected:
                    raise RuntimeError("project build differs from handwritten C++")
                before = checks.digest(selected / "bin/app")
                ran_project = checks.invoke([driver, "run", "-project", project, *options,
                                             "--", "-project", "not-a-compiler-config.json"], cwd=caller, env=env)
                if checks.require_success(ran_project, "project run") != expected or list(run_temp.iterdir()):
                    raise RuntimeError("project run mismatch or leaked scratch")
                if checks.digest(selected / "bin/app") != before:
                    raise RuntimeError("run replaced the project's persistent build output")
                memory = checks.invoke(["valgrind", "--error-exitcode=99", "--leak-check=full",
                                       "--show-leak-kinds=all", "--errors-for-leak-kinds=all",
                                       selected / "bin/app"], cwd=caller)
                if (checks.require_success(memory, "project Valgrind") != expected
                        or "in use at exit: 0 bytes in 0 blocks" not in memory.stderr
                        or "ERROR SUMMARY: 0 errors" not in memory.stderr):
                    raise RuntimeError("project memory check failed")
                summary = [s.split("==", 2)[-1].strip() for s in memory.stderr.splitlines()
                           if any(k in s for k in ("in use at exit:", "total heap usage:", "ERROR SUMMARY:"))]
                entry["executions"].append({"optimization": optimize, "buildStdout": ran.stdout,
                                             "runStdout": ran_project.stdout, "exit": 0,
                                             "output": "config-relative", "runScratch": "empty",
                                             "valgrind": {"stdout": memory.stdout, "exit": memory.returncode, "memory": summary}})
            unit = work / (name + ".cpp")
            options = ["-cpp-bindings", catalog] if name == "native-strings" else []
            unit.write_text(checks.require_success(checks.invoke(
                [driver, "-koichiro", checker, "-box-slots", str(config["boxSlots"]), "-module-root", (root / source).parent,
                 *options, "-executable", root / source], cwd=caller), "project source generation"))
            entry["generatedKoichiro"] = checks.gate(checker, unit, [native], work)
            entry["cppSHA256"] = checks.digest(unit)
            entry["sanitizers"] = [checks.check_program(tool_paths["cxx"], unit, [native], work, mode, expected)
                                    for mode in ("asan-O0", "asan-O2")]
            report["examples"].append(entry)
            print(name + ": explicit project build/run O0/O2 match handwritten C++", flush=True)
        override = checks.invoke([driver, "build", "-project", project, root / "examples/projects/override.kirsrc",
                                  "-o", "caller-app", "-module-root", root / "examples/projects",
                                  "-cpp-bindings", "", "-koichiro", checker, "-O", "3", "-box-slots", "0"], cwd=caller, env=env)
        checks.require_success(override, "CLI path override")
        if not (caller / "caller-app").is_file() or (selected / "caller-app").exists():
            raise RuntimeError("CLI output override was resolved against the project")
        override_output = checks.require_success(checks.invoke([caller / "caller-app"], cwd=caller), "overridden entry")
        override_cpp = checks.require_success(checks.invoke([reference, "project-override"], cwd=caller), "override C++ reference")
        if override_output != override_cpp or override_output != "73\n":
            raise RuntimeError("CLI source override did not replace the configured entry")
        quickstart = checks.require_success(checks.invoke([reference, "quickstart"], cwd=caller), "quickstart C++ reference")
        direct = checks.invoke([driver, "run", "-koichiro", checker, root / cases[0][1]], cwd=caller, env=env)
        if checks.require_success(direct, "explicit source without project") != quickstart or list(run_temp.iterdir()):
            raise RuntimeError("local project file was selected implicitly")
        report["overrides"] = {"cliOutput": "caller-relative", "automaticDiscovery": "disabled",
                               "stdout": override_output, "cppStdout": override_cpp}
        sample = checks.invoke([driver, "run", "-project", root / "examples/projects/quickstart/pomec.json",
                                "-koichiro", checker], cwd=caller, env=env)
        if checks.require_success(sample, "committed quickstart project") != quickstart or list(run_temp.iterdir()):
            raise RuntimeError("committed project example failed")
        report["sampleProject"] = {"stdout": sample.stdout, "exit": sample.returncode, "runScratch": "empty"}
        protected = selected / "settings"
        config = {"version": 1, "entry": str(root / cases[0][1]), "output": "settings"}
        protected.write_text(json.dumps(config))
        protected.chmod(0o700)
        before = checks.digest(protected)
        failed = checks.invoke([driver, "build", "-project", protected, "-koichiro", checker], cwd=caller, env=env)
        if failed.returncode != 1 or failed.stdout or checks.digest(protected) != before:
            raise RuntimeError("project configuration was overwritten")
        report["rejections"].append("protected-project-output")
        before = checks.digest(selected / "bin/app")
        for name, data in [("unknown", '{"version":1,"skipKoichiro":true}'),
                           ("duplicate", '{"version":1,"version":1}'),
                           ("null-bound", '{"version":1,"boxSlots":null}'),
                           ("target", '{"version":1,"target":"windows-x86_64"}')]:
            project.write_text(data)
            for command in ("build", "run"):
                extra = ["-o", selected / "bin/app"] if command == "build" else []
                failed = checks.invoke([driver, command, "-project", project, *extra], cwd=caller, env=env)
                if failed.returncode != 1 or failed.stdout or not failed.stderr.startswith("project:") or list(run_temp.iterdir()) or checks.digest(selected / "bin/app") != before:
                    raise RuntimeError("invalid project executed or changed a previous output")
            report["rejections"].append(name)
        if list(selected.rglob(".pomec-build-*")):
            raise RuntimeError("project build staging leaked")
    if identities != {p.relative_to(root).as_posix(): checks.digest(p) for p in files}:
        raise RuntimeError("project verification inputs changed")
    if tools != {name: checks.digest(path) for name, path in tool_paths.items()}:
        raise RuntimeError("project verification tools changed")
    return report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parent.parent)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--bindings", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    args = parser.parse_args()
    args.report.write_text(json.dumps(verify(args), indent=2) + "\n")


if __name__ == "__main__":
    main()
