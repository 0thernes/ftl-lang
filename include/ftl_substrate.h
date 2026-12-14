/* FTL verb ABI for ftl-substrate.
   A strong ftl_substrate_dispatch in the substrate replaces the weak stub
   in the FTL runtime. Status 0 is applied, 1 is absent, 2 is an unknown verb.
   Ids 0..47 are the core verbs, in catalog order. Further verbs append after
   47; 48 is not a ceiling. The weak stub applies none of them.
   Copyright 2026 Alex Donahue (0thernes).
   PolyForm Noncommercial 1.0.0. */
#ifndef FTL_SUBSTRATE_H
#define FTL_SUBSTRATE_H
#include <stdint.h>

enum {
    FTL_VERB_TRANSLATE = 0,
    FTL_VERB_ROTATE,
    FTL_VERB_SCALE,
    FTL_VERB_SHEAR,
    FTL_VERB_REFLECT,
    FTL_VERB_TWIST,
    FTL_VERB_BEND,
    FTL_VERB_FOLD,
    FTL_VERB_INVERT,
    FTL_VERB_GLUE,
    FTL_VERB_PROJECT4,
    FTL_VERB_GROW,
    FTL_VERB_CUT,
    FTL_VERB_SPLIT,
    FTL_VERB_MERGE,
    FTL_VERB_PHASE,
    FTL_VERB_DRIVE,
    FTL_VERB_DAMP,
    FTL_VERB_OSC,
    FTL_VERB_NOISE,
    FTL_VERB_DELAY,
    FTL_VERB_FEEDBACK,
    FTL_VERB_THRESH,
    FTL_VERB_SMOOTH,
    FTL_VERB_SHARPEN,
    FTL_VERB_QUANT,
    FTL_VERB_SENSE,
    FTL_VERB_ATTRACT,
    FTL_VERB_REPEL,
    FTL_VERB_ADHERE,
    FTL_VERB_ENCLOSE,
    FTL_VERB_EXCHANGE,
    FTL_VERB_EMIT,
    FTL_VERB_ABSORB,
    FTL_VERB_ALIGN,
    FTL_VERB_COUPLE,
    FTL_VERB_COLOR,
    FTL_VERB_BLEND,
    FTL_VERB_COPY,
    FTL_VERB_SELECT,
    FTL_VERB_RANK,
    FTL_VERB_ACCUM,
    FTL_VERB_SCRAMBLE,
    FTL_VERB_COMPRESS,
    FTL_VERB_DECAY,
    FTL_VERB_ADAPT,
    FTL_VERB_SYMMETRIZE,
    FTL_VERB_CA,
    FTL_VERB_COUNT
};

#define FTL_VERB_OK 0
#define FTL_VERB_ABSENT 1
#define FTL_VERB_UNKNOWN 2

/* Four int64 arguments. result is optional. Returns a status code. */
int64_t ftl_substrate_dispatch(int32_t verb, int32_t argc,
                               int64_t a0, int64_t a1, int64_t a2, int64_t a3,
                               int64_t *result);
#endif
