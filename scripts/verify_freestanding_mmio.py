"""Exercise the checked MMIO object build without accessing physical devices."""
import json
import os


INPUTS = ("examples/freestanding-mmio/main.pome",
          "examples/freestanding-mmio/registers.json",
          "examples/freestanding-mmio/reference.cpp")


def verify_widths(command, options, work, env):
    widths = (8, 16, 32, 64)
    registers, statements = [], []
    for bits in widths:
        address = hex(0x40001000 + bits)
        registers.append({"id": f"REGISTER{bits}", "address": address,
                          "width": bits // 8, "access": "read-write"})
        statements.extend((f"const v{bits} = mmioRead<uint{bits}>({address});",
                           f"mmioWrite<uint{bits}>({address}, v{bits});"))
    source, mapping = work / "widths.pome", work / "widths.json"
    source.write_text("function result():uint64 {\n" + "\n".join(statements) + "\nreturn v64;\n}\n")
    mapping.write_text(json.dumps({"schemaVersion": 1, "kind": "protocols", "id": "widths", "version": "1",
                                   "mmio": {"assumption": "example.widths", "registers": registers}}))
    build = command("build", "-c", *options, "-mmio-map", mapping, "-mmio-assumption", "example.widths",
                    "-o", work / "widths.o", source, env=env, success="all MMIO widths")
    if 'Koichiro verified 8 MMIO access definitions conditional on "example.widths"' not in build.stderr:
        raise RuntimeError("missing configured evidence for all MMIO widths")
    return widths


def verify_mmio(command, checks, checker, cxx, work, root, env):
    source, registers, reference = (root / path for path in INPUTS)
    options = ("-freestanding", "-koichiro", checker, "-cxx", cxx)
    board = ("-mmio-map", registers, "-mmio-assumption", "example.device")
    expected = "MMIO matches handwritten C++\n"
    scope = checks.gate(checker, reference, [], work)
    objects = []
    for level in (0, 2):
        obj = work / f"mmio-O{level}.o"
        build = command("build", "-c", *options, *board, "-O", level, "-o", obj, source,
                        env=env, success="checked MMIO object")
        if 'Koichiro verified 2 MMIO access definitions conditional on "example.device"' not in build.stderr:
            raise RuntimeError("missing configured MMIO evidence")
        undefined = checks.require_success(checks.invoke(["nm", "-u", obj], cwd=work), "inspect MMIO dependencies")
        if undefined:
            raise RuntimeError("MMIO core references external symbols: " + undefined)
        exe = work / f"mmio-O{level}"
        checks.require_success(checks.invoke([cxx, "-std=c++20", "-O2", reference, obj, "-o", exe],
                                             cwd=work), "link MMIO reference")
        output = checks.require_success(checks.invoke([exe], cwd=work), "run MMIO reference")
        if output != expected:
            raise RuntimeError("MMIO object differs from handwritten C++")
        objects.append({"optimization": level, "undefinedSymbols": [], "verifiedAccesses": 2, "stdout": output})

    obj = work / "mmio-O2.o"
    memory = []
    for mode in ("asan-ubsan", "valgrind"):
        exe = work / ("mmio-" + mode)
        flags = ["-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2", "-gdwarf-4", "-fno-pie", "-no-pie"]
        if mode == "asan-ubsan":
            flags += ["-fsanitize=address,undefined", "-fno-sanitize-recover=all"]
        checks.require_success(checks.invoke([cxx, *flags, reference, obj, "-o", exe], cwd=work), "link checked MMIO")
        args = [exe]
        if mode == "valgrind":
            args = ["valgrind", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=all",
                    "--errors-for-leak-kinds=all", exe]
        tool_env = dict(os.environ, ASAN_OPTIONS="detect_leaks=0:halt_on_error=1", UBSAN_OPTIONS="halt_on_error=1")
        result = checks.invoke(args, cwd=work, env=tool_env)
        if checks.require_success(result, mode) != expected:
            raise RuntimeError(mode + " MMIO output differs from handwritten C++")
        if mode == "asan-ubsan" and result.stderr:
            raise RuntimeError("MMIO harness generated sanitizer diagnostics: " + result.stderr)
        summary = [line.split("==", 2)[-1].strip() for line in result.stderr.splitlines()
                   if any(key in line for key in ("in use at exit:", "total heap usage:", "ERROR SUMMARY:"))]
        if mode == "valgrind" and not (any("0 bytes in 0 blocks" in line for line in summary)
                                       and any("ERROR SUMMARY: 0 errors" in line for line in summary)):
            raise RuntimeError("Valgrind did not establish a clean MMIO exit")
        memory.append({"mode": mode, "stdout": result.stdout, "summary": summary})

    before = checks.digest(obj)
    rejections = {}
    for name, body, code in (
        ("width", "return uint32(mmioRead<uint16>(0x40001004));", "MMIO_ACCESS_WIDTH"),
        ("permission-read", "return mmioRead<uint32>(0x40001000);", "MMIO_WRITE_ONLY_READ"),
        ("permission-write", "mmioWrite<uint32>(0x40001004, 42); return 0;", "MMIO_READ_ONLY_WRITE"),
        ("address", "return mmioRead<uint32>(0x40001008);", "UNKNOWN_MMIO_ADDRESS"),
        ("reserved", "mmioWrite<uint32>(0x40001000, 256); return 0;", "MMIO_RESERVED_BITS"),
        ("dynamic", "const v = mmioRead<uint32>(0x40001004); mmioWrite<uint32>(0x40001000, v); return 0;",
         "UNKNOWN_MMIO_RESERVED_BITS"),
    ):
        invalid = work / ("mmio-" + name + ".pome")
        invalid.write_text("function result():uint32 { " + body + " }\n")
        rejected = command("build", "-c", *options, *board, "-o", obj, invalid, env=env)
        if rejected.returncode != 1 or rejected.stdout or code + ":" not in rejected.stderr:
            raise RuntimeError("MMIO build failed to reject " + name + ": " + rejected.stderr)
        rejections[name] = code
    missing = command("build", "-c", *options, "-o", obj, source, env=env)
    unaccepted = command("build", "-c", *options, *board[:-1], "wrong", "-o", obj, source, env=env)
    raw = command("emit", "-freestanding", "-koichiro", checker, source, env=env)
    for result, message in ((missing, "MMIO requires pomec build"),
                            (unaccepted, "unknown accepted assumption"),
                            (raw, "MMIO requires pomec build")):
        if result.returncode != 1 or result.stdout or message not in result.stderr:
            raise RuntimeError("MMIO failed to enforce the build or assumption: " + result.stderr)
    if checks.digest(obj) != before:
        raise RuntimeError("rejected MMIO build modified the previously published object")
    return {"objects": objects, "checkedWidthsInBits": verify_widths(command, options, work, env),
            "referenceKoichiro": scope, "memory": memory, "rejections": rejections,
            "requiredBuildAndAssumption": True, "outputPreserved": True}
