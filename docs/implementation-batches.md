# Implementation and verification batches

## Usable increments

Prioritize a small end-to-end usable feature over adding disconnected backend
operations. A partial feature may limit accepted types or forms, but its
documented ordinary use must work before the entire language is complete.
For each user-facing increment, deliver:

1. Ordinary Kinmokusei source accepted by the checked frontend, without
   constructing KIR by hand or relying on test-only adapters.
2. A documented development command that produces a runnable program or a
   consumable library. State the required driver/link step explicitly; a
   manually written test harness alone is not a user execution path.
3. At least one useful composition with existing features, such as calling a
   function that transforms an array inside a loop.
4. Independent handwritten-Go result comparisons and applicable native-safety
   gates through the supported path, including adjacent invalid inputs.
5. A small reproducible example, explicit limitations and diagnostics for
   unsupported forms. Do not silently change behavior to make a form run.

Advance shared language features through both Go and C++ output. For an
intentionally target-specific feature, identify the usable target and reject
the other target clearly; do not invent an unsafe or semantically different
fallback. Common foundations may require backend-only intermediate work, but
that work is an internal prerequisite, not a newly usable source feature.
Complete its smallest useful frontend-to-consumer path before expanding
unrelated backend-only functionality.

Prioritize missing source/command/consumer connections ahead of additional
edge forms of already deep partial implementations. The current development
bridge emits checked KIR or Go/C++ source. Its `-executable` mode now supplies
a hosted scalar-result entry driver for both targets; the frontend's normal
build/run integration and general program entry remain pending. Connect
backend-only capabilities through supported source forms in bounded increments;
general language completeness is not a prerequisite for using each increment.

## Batch verification

Related features should be implemented as one coherent batch. Do not run a full
regression after every small feature. During implementation, use formatting,
build checks and narrowly selected validator/unit tests. At a batch boundary:

1. Run independent handwritten-Go differential tests for the changed semantics,
   including boundaries, invalid inputs and observable evaluation effects.
2. Run the affected C++ workloads under Valgrind, ASan, UBSan and standalone
   LSan. Keep skips/failures visible; verify LSan with a positive leak control.
3. Run regressions selected by shared lowering, ownership and emitter impact.
4. Update planned capability scope, remaining work and actual run evidence.

Run broad/full regressions at major integration milestones and before release,
or sooner when a shared change has sufficiently broad risk. A batch is not
permission to defer a known failure. Do not describe a targeted run as a full
regression, or conflate a test inventory with executed evidence.

The legacy compiler regression builds and instruments many native executables.
Allow a suite-level timeout appropriate to that workload, for example
`go test -count=1 -timeout 30m ./...`. This test-runner budget is not a
generated-program latency bound. If the runner times out, keep that result
visible and rerun the unfinished package; completed packages and separate
frontend-module runs must be identified explicitly.

Choose a batch large enough to cover related features or the principal paths
of a substantial feature before running the expensive integration gates.
Batch scope is a scheduling choice, not a language-completion percentage.
Maintain readability as the implementation grows: separate syntax lowering,
type/constant analysis, control-flow validation, ownership and backend emission
by responsibility. Keep new syntax tests alongside dedicated feature files;
shared harnesses should not absorb every feature's fixtures and test cases.
Do not split by arbitrary line counts or add indirection without a clear role.

Reuse an explicitly supplied temporary build cache within a batch where the
harness supports it. Clean the batch's temporary files and cache after all its
processes finish, including failed runs. Never remove unrelated task caches.

## Progress accounting

Do not shrink goals, change denominators or count partial implementations as
complete to meet a release target. Broadening a partial family's accepted shapes
does not promote it until its full recorded goal is met. Report fully supported
and supported-plus-partial counts separately; source connection and the legacy
Go-to-Nim syntax metric are separate measures.

Reports must also identify what a user can newly write and execute, the actual
command or consumer path, and remaining limitations. Distinguish:

- Source-usable within an explicit scope, with an end-to-end example.
- Source-to-code connected, but missing a supported execution/consumer step.
- Backend-only internal foundations, with source connection still pending.
- Planned work with no connected implementation.

These usability descriptions supplement the fixed capability checklist; they
do not relabel existing backend partial rows as complete, inflate reach, or
claim a new execution path without running it.
