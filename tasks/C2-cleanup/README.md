---
milestone: C2
title: Cleanup
order: 65
note: "Runs after M6. C2-04 files the implementation tasks once the owner approves its proposal."
---

# C2 · Cleanup

**Goal:** after M6, turn the core into a reusable simulation core for a discrete simulation of many agents. Every agent, the player included, has a controller that decides. Every agent moves through a generated world and takes actions, and a separate rules system decides which actions are legal. The core is a few components a person can hold in their head, each owning its own state and talking to the others only through an API it defines. The game itself lives in content: its state, its rules and its tuning. Tests get content of their own, so tuning the game never breaks a test, and the game ships as one binary with its content inside.

The owner asked for this one directly, so its tasks come from his request and from C2-04's proposal, not from `/audit`. In his words: software is "a set of very simple services that interact over some API", and the engine should hold the core components "instead of allowing malleable things to seep into the engine".

**Exit criteria:**

- Every task is done or obsolete, and the lock-in is merged.
- The game-level tests C2-03 adds pass unchanged at the end: the refactor changed none of them.
- No test reads a value from the production content, and changing one changes no golden.
- The C2-03 benchmarks are no slower than they were before the refactor.

## Decisions (owner, 2026-11-27)

- C2 runs after M6. C2-01 depends on M6's last tasks and on the M6 follow-ups. If more follow-ups are triaged into M6 before C2 starts, add them to C2-01's `depends_on`.
- Production content lives in `content/data` and test content in `content/test`. Tests and goldens use only the test content. Tests may only load and validate the production content.
- The released binary embeds the production content.
- When the refactor finds a rule written in Go that a designer would tune, the same pass moves it into content. It isn't left for later.
- The engine knows no setting word. Something belongs in the engine only if it has no setting words, content can't do it well, and it's reused. Game verbs such as damage, step and afford are content, built from engine verbs.
- Content declares the state schema on generic engine shapes. Pathfinding, sight and the other hot algorithms stay in the engine and read costs and rules from content.
- The controller interface supports research-style learning agents: a percept as plain data, a legal-action mask, and a reward that content defines.
- The core stays under `internal/` for now. Making it public later isn't ruled out, so it imports nothing game-specific.
- CUE stays for declarations and parameters. Behavior may need a language of its own, because rules written in CUE are awkward, some need steps, branches and loops, and they should be easy to organize. C2-04 compares the options on the same rules, and files the choice as a question for `/decide`.
- The refactor gates on a proposal. C2-04 maps the core and proposes its new shape, and the owner approves it in that pull request. C2-04 also files the implementation tasks as `proposed`.

## Order

1. **C2-01:** split the test content from the production content, and rebuild every golden on the test content.
2. **C2-02:** embed the production content in the binary.
3. **C2-03 and C2-04, side by side.** C2-03 pins every behavior with a game-level test and adds the benchmarks. C2-04 maps the core as it is, writes the proposal and files the implementation tasks.
4. **The owner reviews C2-04's pull request,** then runs `/decide` for any questions it filed, and `/triage` to accept the implementation tasks.
5. **The implementation tasks** (C2-05 onward), in the order the proposal gives.
6. **The docs task, then the lock-in,** both filed by C2-04. The lock-in runs in the owner's session, because it changes `AGENTS.md`, `.golangci.yml` and `.claude/`.

Once the lock-in is merged, run `/optimize` for the first speed pass. From then on the benchmarks measure the new shape.

## Tasks

| ID | Title | Kind | Size | Depends on |
| --- | --- | --- | --- | --- |
| [C2-01](C2-01-test-content.md) | Test content apart from production content | debt | L | M6-27, M6-28, M1-11.F2 |
| [C2-02](C2-02-embed-content.md) | One binary: embed the production content | feature | M | C2-01 |
| [C2-03](C2-03-pin-behavior-and-benchmark.md) | Pin every behavior with a game-level test, and benchmark the slow paths | debt | L | C2-02 |
| [C2-04](C2-04-map-and-propose.md) | Map the core as it is, and propose the simulation core | debt | L | C2-02 |
| [C2-05](C2-05-simultaneity.md) | When several agents are ready on one tick, does each see the ones before it? | question | S | C2-04 |
| [C2-06](C2-06-rule-language.md) | Which language is behavior written in? | question | S | C2-04 |
| [C2-07](C2-07-entity-store.md) | How does the store hold content-declared state? | question | S | C2-04 |
| [C2-08](C2-08-kernel-and-registry.md) | The kernel and the registry | debt | L | C2-03, C2-04 |
| [C2-09](C2-09-space-owns-the-cells.md) | Space owns the cells | debt | L | C2-08 |
| [C2-10](C2-10-space-owns-positions-and-sight.md) | Space owns positions, sight and the chunk graph | debt | L | C2-09 |
| [C2-11](C2-11-generation-pipeline.md) | Generation as a pure pipeline | debt | L | C2-10 |
| [C2-12](C2-12-timeline-owns-time.md) | The timeline owns time | debt | L | C2-08 |
| [C2-13](C2-13-declared-state.md) | Content declares the state, and the store holds it | debt | L | C2-07, C2-12 |
| [C2-14](C2-14-rule-language-runtime.md) | Add the rule language and port the sample rules | debt | L | C2-06, C2-13 |
| [C2-15](C2-15-engine-verbs.md) | Engine verbs replace effect primitives | debt | L | C2-14 |
| [C2-16](C2-16-observe.md) | Observe owns beliefs and percepts | debt | M | C2-10, C2-15 |
| [C2-17](C2-17-rules-legal-sets.md) | Rules: the legal set, the mask and resolving choices | debt | L | C2-15, C2-16 |
| [C2-18](C2-18-library-movement.md) | Content library: movement and the party | debt | L | C2-17 |
| [C2-19](C2-19-library-bodies.md) | Content library: bodies, statuses and death | debt | L | C2-17 |
| [C2-20](C2-20-library-minds-and-things.md) | Content library: drives, things, telling and recruits | debt | L | C2-17 |
| [C2-21](C2-21-control-and-detail.md) | Control and detail | debt | L | C2-05, C2-18, C2-19, C2-20 |
| [C2-22](C2-22-session-and-env.md) | The session, measurement and the learning interface | debt | L | C2-11, C2-21 |
| [C2-23](C2-23-reuse-check.md) | Prove the reuse boundary with a second game | debt | M | C2-22 |
| [C2-24](C2-24-docs.md) | Rewrite the docs to the simulation core | debt | M | C2-23 |
| [C2-25](C2-25-lock-in.md) | Lock in the simulation core (owner's session) | debt | M | every C2 task |
