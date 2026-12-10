"""Compare tag-free Pomeranian unions with handwritten C++ unions."""
import re


INPUTS = ("examples/native-union-members/main.pome", "examples/native-union-members/reference.cpp")


def verify_native_unions(command, checks, checker, cxx, work, root, env):
    source, reference = (root / path for path in INPUTS)
    options = ("-freestanding", "-freestanding-max-record-fields", 1, "-koichiro", checker)
    expected = "Native union layout and member access match handwritten C++\n"
    checks.gate(checker, reference, [], work)
    objects = []
    for level in (0, 2):
        obj, exe = work / f"native-union-O{level}.o", work / f"native-union-O{level}"
        command("build", "-c", *options, "-cxx", cxx, "-O", level, "-o", obj, source,
                env=env, success="checked native union object")
        unresolved = checks.require_success(checks.invoke(["nm", "-u", obj], cwd=work), "inspect native union")
        if unresolved:
            raise RuntimeError("native union object has unresolved symbols: " + unresolved)
        checks.require_success(checks.invoke([cxx, "-std=c++20", "-Wall", "-Wextra", "-Werror",
                                              reference, obj, "-o", exe], cwd=work), "link native union reference")
        output = checks.require_success(checks.invoke([exe], cwd=work), "compare native union reference")
        if output != expected:
            raise RuntimeError("native union layout or member values differ from C++")
        objects.append({"optimization": level, "stdout": output, "undefinedSymbols": []})

    cpp = command("emit", *options, source, env=env, success="checked native union C++").stdout
    union = re.search(r"(?m)^union (kir_native_union_[a-f0-9]+) \{\n(.*?)^\};", cpp, re.DOTALL)
    if union is None or union.group(2).splitlines() != ["  std::uint64_t timestamp;", "  std::int16_t errorCode;"]:
        raise RuntimeError("native union changed member order or storage")
    type_name = union.group(1)
    uninitialized = re.search(rf"\b{type_name} (l\d+);\n\s*\1\.timestamp = 41LL;", cpp)
    zeroed = re.search(rf"\b{type_name} (l\d+);\n\s*\1\.timestamp = 0;", cpp)
    if uninitialized is None or zeroed is None:
        raise RuntimeError("native union collapsed default and empty-brace initialization")
    unit = work / "native-union-instrumented.cpp"
    unit.write_text(cpp + "\n" + reference.read_text() + f"""
static_assert(sizeof({union.group(1)}) == sizeof(Payload));
static_assert(alignof({union.group(1)}) == alignof(Payload));
""")
    scope = checks.gate(checker, unit, [], work)
    memory = [checks.check_program(cxx, unit, [], work, mode, expected)
              for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]

    previous = checks.digest(obj)
    invalid = work / "invalid-native-union.pome"
    rejections = (
        ("inactive", "let p:Payload={code:-1}; p.timestamp=42; return uint64(p.code);", "not proven active"),
        ("default-init-read", "let p:Payload; return uint64(p.code);", "not proven active"),
        ("empty-braces-other-member", "let p:Payload={}; return p.timestamp;", "not proven active"),
        ("unknown-offset-member", "return uint64(offsetOf<Payload>(absent));", "unknown record field"),
        ("offset-past-scalar", "return uint64(offsetOf<Payload>(timestamp.tail));", "requires record or union"),
        ("branch-join", "let p:Payload={code:-1}; if (true) {p.timestamp=42;} return uint64(p.code);",
         "not proven active"),
        ("multiple-initializers", "let p:Payload={code:-1,timestamp:42}; return p.timestamp;", "exactly one"),
        ("constant-write", "const p:Payload={code:-1}; p.timestamp=42; return p.timestamp;", "mutable"),
    )
    for name, body, diagnostic in rejections:
        invalid.write_text("type Payload=union {code:int16; timestamp:uint64;};\n"
                           "function result():uint64 { " + body + " }\n")
        rejected = command("build", "-c", *options, "-cxx", cxx, "-o", obj, invalid, env=env)
        if rejected.returncode != 1 or rejected.stdout or diagnostic not in rejected.stderr:
            raise RuntimeError(f"native union failed to reject {name}: " + rejected.stderr)
    if checks.digest(obj) != previous:
        raise RuntimeError("rejected union build replaced an existing object")
    return {"objects": objects, "koichiro": scope, "memory": memory,
            "rejections": [case[0] for case in rejections], "outputPreserved": True}
