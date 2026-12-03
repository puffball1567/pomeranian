# Pomeranian

Pomeranian is an experimental, statically typed language for writing native C++ programs with TypeScript-like syntax and automatic memory management. Its compiler is called `pomec`.

## Kenbi checks in every native build

`pomec build` generates C++20 and runs Kenbi before native compilation. A Red result stops the build. The default checks cover ownership, bounds and initialization, and C++ imports can declare checked ownership and borrowing contracts. The compiler invokes an external Kenbi release.

## v0.1

The first release targets Linux x86-64 with Clang and libstdc++. The compiler and distribution are in preparation.

[Kenbi](https://github.com/puffball1567/kenbi)
