# Pomeranian 0.1.1 source extension

`pomec init` creates `main.pome` and records it as the project entry.
The default command examples and quickstart use `.pome`. Existing `.kirsrc`
files remain accepted. Relative imports use the filenames written in the
source, so both extensions can occur in the same module graph.

| Check | Result |
| --- | --- |
| Project and source modules | An initialized project used `main.pome`. A `.pome` file imported a `.kirsrc` bridge that re-exported a second `.pome` file. `pomec deps` reported all three files and `pomec test` matched the handwritten C++ reference. |
| Output protection | Source emission and native builds rejected `.pome` destinations. The release source inventory included the new quickstart file. |
| Native smoke | Quickstart, relative modules and native string arrays matched the independent C++ reference in all six Clang UBSan, ASan/UBSan and Valgrind modes. |
| Mixed-extension memory checks | A generated executable using the mixed-extension graph and a Box value printed `42` under ASan/UBSan, full Valgrind and standalone LSan. Valgrind reported zero errors and zero bytes in use at exit. Standalone LSan ran outside ptrace. |
| Kenbi | The selected checker and Linux x86-64 toolchain matched the [0.1.0 checker record](v0.1.0-candidate.md#checker-and-reproduction). The pre-compilation gate passed on the 239 frontend translation units, with ownership, bounds and initialization enabled. |

| Release evidence | SHA-256 |
| --- | --- |
| Build manifest | `4ca2eb38307b97dd0fc69a1bcdb3e288b80652bdc24953dee262b073642d409c` |
| Release smoke report | `b39ac1d649cb32a685fe0dc0bc9ddf983dd6d7d586a84f04a716f0be144e4329` |
| Workflow report | `01f4defd24ae1ee2fea8565afb8b7f7f964624c636050e2f6059e6466882e3d5` |

```sh
GOTOOLCHAIN=local go run -buildvcs=false \
  -ldflags='-X=go-to-nim/internal/buildinfo.Version=0.1.1' \
  ./tools/pomeranian-bootstrap -kenbi "$KIR_KENBI" -out build/pomeranian-v0.1.1
python3 scripts/verify-bootstrap.py --bundle build/pomeranian-v0.1.1 \
  --kenbi "$KIR_KENBI" --report build/release-smoke.json
python3 scripts/verify-workflow-commands.py --driver build/pomeranian-v0.1.1/pomec \
  --kenbi "$KIR_KENBI" --report build/workflow.json
```
