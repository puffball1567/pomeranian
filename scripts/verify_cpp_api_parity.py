"""Compare low-level atomic and representation operations through the C ABI."""


REFERENCE = "examples/cpp-api-parity/reference.cpp"
PAYLOADS = {"i8": "int8", "i16": "int16", "i32": "int32", "i64": "int64",
            "u8": "uint8", "u16": "uint16", "u32": "uint32", "u64": "uint64",
            "boolean": "boolean"}


def fixture_source():
    parts = []
    for suffix, payload in PAYLOADS.items():
        parts.append(f"""
export c function cas_{suffix}(initial: {payload}, guess: {payload}, desired: {payload}, mode: uint8,
    nativeExpected: {payload}, nativeStored: {payload}, nativeChanged: boolean): boolean {{
  let storage = initial;
  let expected = guess;
  let changed = false;
  switch (mode) {{
    case 0: changed = atomicCompareExchangeRef(storage, expected, desired); break;
    case 1: changed = atomicCompareExchangeRef(storage, expected, desired, "release"); break;
    case 2: changed = atomicCompareExchangeRef(storage, expected, desired, "acq_rel", "consume"); break;
    case 3: changed = atomicCompareExchangeWeakRef(storage, expected, desired, "acquire", "relaxed"); break;
    case 4: changed = atomicCompareExchangeRef(storage, expected, expected, "acquire"); break;
    default: return false;
  }}
  const stored = atomicLoad(storage, "consume");
  if (mode === 3 && initial === guess) {{
    return expected === initial && stored === (changed ? desired : initial);
  }}
  return changed === nativeChanged && expected === nativeExpected && stored === nativeStored;
}}
""")
    for width in (32, 64):
        parts.append(f"""
export c function floatBits{width}(bits: uint{width}): uint{width} {{
  return bitCast<uint{width}>(bitCast<float{width}>(bits));
}}
export c function floatByte{width}(bits: uint{width}, index: uint8): uint8 {{
  const bytes = bitCast<[{width // 8}]uint8>(bitCast<float{width}>(bits));
  return bytes[index];
}}
""")
    parts.append("export c function booleanBits(value: boolean): uint8 { return bitCast<uint8>(value); }\n")
    parts.append("""
export c function casEvaluatedDesired(initial: int64): boolean {
  let storage = initial;
  let expected = initial + 1;
  const changed = atomicCompareExchangeRef(storage, expected, atomicFetchAdd(storage, 1) + 2);
  return changed && expected === initial + 1 && atomicLoad(storage) === initial + 2;
}
""")
    return "".join(parts)


def verify_cpp_api_parity(command, checks, checker, cxx, work, root, env):
    program = work / "cpp-api-parity.pome"
    program.write_text(fixture_source())
    reference = root / REFERENCE
    expected = "261 atomic cases and 114 representation checks match C++\n"
    flags = ("-library", "cpp_api_parity", "-koichiro", checker)
    reference_scope = checks.gate(checker, reference, [], work)
    comparisons = []
    for level in (0, 2):
        obj, exe = work / f"parity-O{level}.o", work / f"parity-O{level}"
        command("build", "-c", *flags, "-cxx", cxx, "-O", level, "-o", obj, program,
                env=env, success="native C++ parity object")
        checks.require_success(checks.invoke([cxx, "-std=c++20", "-Wall", "-Wextra", "-Werror",
                                              "-O2", reference, obj, "-o", exe], cwd=work), "link parity reference")
        output = checks.require_success(checks.invoke([exe], cwd=work), "run parity reference")
        if output != expected:
            raise RuntimeError("native atomic or bit representation comparison failed")
        comparisons.append({"optimization": level, "stdout": output})

    cpp = command("emit", *flags, program, env=env, success="checked C++ parity output").stdout
    unit = work / "cpp-api-parity.cpp"
    unit.write_text(cpp + "\n" + reference.read_text())
    checks.gate(checker, unit, [], work)
    memory = [checks.check_program(cxx, unit, [], work, mode, expected)
              for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
    return {"comparisons": comparisons, "memory": memory, "referenceKoichiro": reference_scope}
