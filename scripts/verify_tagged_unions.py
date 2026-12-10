"""Verify source unions, active-member guards and the handwritten C++ reference."""
import json


INPUTS = ("examples/freestanding-unions/main.pome", "examples/freestanding-unions/reference.cpp",
          "examples/freestanding-unions/library.pome", "examples/freestanding-unions/library-reference.cpp")


def verify_runtime_inputs(command, checks, checker, cxx, work, source, reference, env):
    obj, executable = work / "union-library.o", work / "union-library"
    checks.gate(checker, reference, [], work)
    command("build", "-c", "-library", "union_example", "-O", 2, "-koichiro", checker,
            "-cxx", cxx, "-o", obj, source, env=env, success="checked union C ABI library")
    checks.require_success(checks.invoke([cxx, "-std=c++20", "-O2", "-Wall", "-Wextra", "-Werror",
                                          reference, obj, "-o", executable], cwd=work), "link union C ABI reference")
    output = checks.require_success(checks.invoke([executable], cwd=work), "evaluate runtime union inputs")
    if output != "Runtime union inputs match handwritten C++\n":
        raise RuntimeError("union library differs from handwritten C++")
    return output


def verify_tagged_unions(command, checks, checker, cxx, work, root, env):
    source, reference, library, library_reference = (root / path for path in INPUTS)
    expected = "Tagged unions match handwritten C++\n"
    options = ("-freestanding", "-freestanding-max-record-fields", 2, "-koichiro", checker)
    checks.gate(checker, reference, [], work)
    objects = []
    for level in (0, 2):
        obj, executable = work / f"union-O{level}.o", work / f"union-O{level}"
        command("build", "-c", *options, "-cxx", cxx, "-O", level, "-o", obj, source, env=env,
                success="checked freestanding union object")
        undefined = checks.require_success(checks.invoke(["nm", "-u", obj], cwd=work), "inspect union object")
        if undefined:
            raise RuntimeError("union object has unresolved symbols: " + undefined)
        checks.require_success(checks.invoke([cxx, "-std=c++20", "-Wall", "-Wextra", "-Werror", reference,
                                              obj, "-o", executable], cwd=work), "link handwritten union reference")
        output = checks.require_success(checks.invoke([executable], cwd=work), "compare union results")
        if output != expected:
            raise RuntimeError("union results differ from handwritten C++")
        objects.append({"optimization": level, "stdout": output, "undefinedSymbols": []})

    cpp = command("emit", *options, source, env=env, success="checked union C++").stdout
    unit = work / "tagged-unions.cpp"
    unit.write_text(cpp + "\n" + reference.read_text())
    scope = checks.gate(checker, unit, [], work)
    memory = [checks.check_program(cxx, unit, [], work, mode, expected)
              for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]

    guards = {"  if (item->tag == 1) {", "  if (item->tag == 2) {"}
    lines = cpp.splitlines()
    accesses = {i + 2: line.strip().split(" = ", 1)[1].rstrip(";") for i, line in enumerate(lines[1:], 0)
                if lines[i] in guards and line.startswith("    const auto value = item->payload.")}
    if len(accesses) != 3:
        raise RuntimeError("expected three active-member guards")
    mutation = work / "unguarded-unions.cpp"
    mutation.write_text("\n".join("  if (true) {" if line in guards else line for line in lines) + "\n")
    rejected = checks.invoke([checker, "--format=json", mutation, "--", "-std=c++20", "-ffreestanding"], cwd=work)
    findings = json.loads(rejected.stdout)["findings"]
    if (rejected.returncode != 1 or len(findings) != len(accesses)
            or {f["line"] for f in findings} != set(accesses)
            or any(f["code"] != "TYPE_CONFUSION" or f"'{accesses[f['line']]}'" not in f["message"] for f in findings)):
        raise RuntimeError("Koichiro missed an unguarded union member access")

    too_small = command("emit", "-freestanding", "-freestanding-max-record-fields", 1,
                        "-koichiro", checker, source, env=env)
    if too_small.returncode != 1 or too_small.stdout or "freestanding core" not in too_small.stderr:
        raise RuntimeError("union bypassed its freestanding storage limit: " + too_small.stderr)
    runtime = verify_runtime_inputs(command, checks, checker, cxx, work, library, library_reference, env)
    return {"objects": objects, "memory": memory, "koichiro": scope, "unguardedAccessesRejected": len(findings),
            "runtimeLibraryStdout": runtime}
