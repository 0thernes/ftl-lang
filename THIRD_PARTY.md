# Third-party designs

Nothing in this tree is a copy of another project's source. The rows below are reimplementations of designs, with the upstream commit we read.

| What | Upstream | Commit | License | Copyright | Our path | How |
| --- | --- | --- | --- | --- | --- | --- |
| Bounded bump regions, free-once, narrow-only capabilities, atomic checkpoint, backend parity manifest | [tsotchke/eshkol](https://github.com/tsotchke/eshkol) | `aae4153d70b13b168d4b676c02a91b6cd18e8052` | MIT | Copyright (c) 2025 tsotchke | `compiler/internal/gen/region.go`, `compiler/internal/check/free.go`, `tests/parity/`, `docs/MEMORY.md` | Reimplemented. Checkpoints also `fsync` the file and, on POSIX, the directory. |
| Small equality graph (`x+0`, `x*1`, `x*0`) | same, `diff_egglog.cpp` | same | MIT | Copyright (c) 2025 tsotchke | `compiler/internal/egraph` | Reimplemented. Not wired into code generation. |
| Multi-modulus exact dot (Ozaki scheme II shape) | same, `ozaki_scheme.c` | same | MIT | Copyright (c) 2025 tsotchke | `compiler/internal/exact` | Reimplemented. Different modulus pool. Paper: Ozaki, Uchino, Imamura, arXiv:2609.37693 as cited by Eshkol; that citation was not re-checked here. |

## MIT license (Eshkol)

```
MIT License

Copyright (c) 2025 tsotchke

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

The notice above is included because the designs are taken from that work. The code in this repository is not a substantial copy of Eshkol's C++.
