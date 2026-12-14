# Nightfall — Adaptive Grade 4 Math on Mathua

**Nightfall** is an open-source fourth-grade mathematics program built on top of **[Mathua](https://github.com/chuma-beep/mathua)** (`family/grade4` branch, enabled with `MATHUA_GRADE4=1`).

Mathua already solves **what to teach and when to teach it** through a checked prerequisite DAG, mastery gating, FSRS-6 spaced repetition and FIRe implicit repetition credit. Nightfall focuses on **how to teach each fourth-grade concept intuitively** — pairing Mathua's native adaptive engine with concise visual storytelling, selective interactive practice, misconception-specific recovery and honest parent reporting.

> **Project status:** Active development (Stage 2 in progress). Nightfall is not yet cleared for general family release. All upstream Mathua behavior remains untouched when `MATHUA_GRADE4` is unset.

---

## Why This Fork Exists

Most elementary math tools either track mastery well with dry textbook prompts or offer playful manipulatives without rigorous progression. Nightfall combines four elements inside one local-first app:

1. **Mathua's native adaptive engine** — diagnostic placement, prerequisite gating, mastery evidence, weakness detection and spaced review stay in Mathua. Nightfall never adds a second scheduler, grader, learner state machine or analytics database.
2. **Intuitive fourth-grade instruction** — every lesson aims for the moment a nine-year-old thinks *"Oh, now I see why that works,"* then hands the thinking back quickly.
3. **Selective visual thinking** — interactive diagrams appear in Learn practice where visual intuition clarifies the mathematics (fraction number lines, equal-whole strips, comparison bars), fade on confirming practice and never appear on closed-book quizzes or reviews.
4. **Honest learning evidence** — parent reports and exports reflect Mathua's real records, distinguishing early checks, mixed performance, recent recovery, demonstrated skill and genuine delayed retention across fresh items.

---

## Repository & Branch Map

This fork (`phillipbess/mathua`) maintains three cleanly separated tracks:

| Branch | Purpose |
|---|---|
| `main` | Clean mirror of upstream [`chuma-beep/mathua`](https://github.com/chuma-beep/mathua) |
| `hardened` | Upstream-ready generator, grader and worked-solution correctness fixes prepared for upstream PRs |
| `family/grade4` | Nightfall Grade 4 curriculum overlay, visual instruction, misconception recovery and parent reporting behind `MATHUA_GRADE4=1` |

When `MATHUA_GRADE4` is not set, upstream routes, generators and UI behave identically to Mathua.

---

## Core Design & Instructional Standard

Every Grade 4 lesson is held to an eight-standard rubric (eight out of eight; no averaging):

1. **Mathematical integrity** — every explanation, diagram, worked example and grading decision is correct, including boundary cases.
2. **Perfectly positioned difficulty** — builds on mastered prerequisites and introduces one manageable step.
3. **Purposeful introduction** — opens with a concrete question, prediction or comparison before showing the rule (*Think before reveal*).
4. **Visual intuition** — diagrams reveal the mathematical relationship rather than decorating the page.
5. **Exceptional explanation** — a concise worked example makes the reasoning obvious.
6. **Active thinking** — interactive practice requires genuine reasoning and fades assistance quickly.
7. **Intelligent correction** — common misconceptions receive targeted diagnosis and a fresh comparable retry without rewarding shortcuts.
8. **Independent transfer** — fresh unaided prompts, closed-book quizzes and delayed reviews establish actual understanding.

### Quality & Verification Discipline

Changes on `family/grade4` pass multiple verification layers before acceptance:

- **Automated Nightfall Gauntlet & Distribution Gate:** verifies answer distributions, worked-example exclusions, form grading and shortcut resistance across thousands of generated draws.
- **Virtual Classroom:** replays synthetic learners through Mathua's native endpoints and disposable SQLite databases to audit placement, progression, remediation and parent-report fidelity.
- **Live Browser & Independent Review:** narrow-viewport (390 px) Edge verification plus independent QA and fourth-grade teacher review before each slice advances.

---

## Roadmap & Current Progress

| Stage | Focus | Status |
|---|---|---|
| **Curriculum Foundations** | 64-concept Grade 4 curriculum overlay, reviewed lessons, Nightfall SVGs and Gauntlet checks | Complete |
| **Stage 0 · Assessment & Reporting** | Distribution audit across generators, degenerate-generator fixes and honest parent-report retention rules | **Passed QA** |
| **Stage 1 & 1B · Virtual Classroom & Routing** | Native replay verification, single-source 64-concept routing scope, prerequisite review and remediation loop guard | **Passed QA** |
| **Stage 2 · Raise the Instructional Ceiling** | Think before reveal, selective interactive Learn visuals and misconception recovery across core Grade 4 domains | **In progress** — Slice 1 (Fractions: number line, equivalence, comparison + `QuizHost` hints) **Passed QA**; Slice 2 (Place Value & Subtraction Across Zeros), Slice 3 (Multiplication) and Slice 4 (Division & Mixed Numbers) next |
| **Stage 3 · Atlas Completion & Longitudinal** | Close remaining Grade 4 standards gaps, run multi-week Virtual Classroom simulations and complete blind end-user release checks | Queued |

---

## Quickstart (Run Nightfall Locally)

Nightfall uses Mathua's standard Go 1.26+ and Node 24 toolchain with local SQLite (`CGO_ENABLED=1`).

### 1. Build the Nightfall Web Bundle

```bash
cd web/next-app
npm ci
MATHUA_GRADE4=1 npm run build
```

> Setting `MATHUA_GRADE4=1` during the Next.js build enables the Grade 4 `/family` routes and Nightfall Learn components.

### 2. Build and Run the Server

```bash
# From the repository root
CGO_ENABLED=1 go build -o bin/mathua ./cmd/mathua
MATHUA_GRADE4=1 DATABASE_URL=sqlite:nightfall-dev.db ./bin/mathua --serve --port 8080
```

Open `http://127.0.0.1:8080/family` in your browser (use a disposable SQLite file while exploring).

### 3. Run Focused Verification Suites

```bash
# Go Grade 4 generator, routing, distribution and recovery tests
CGO_ENABLED=1 go test -count=1 ./internal/concepts ./internal/generator/fractions
CGO_ENABLED=1 go test -count=1 ./internal/server -run 'TestGrade4'

# Frontend Vitest checks
cd web/next-app
npx vitest run test/fractionPracticeVisual.test.tsx test/learnStepperDone.test.tsx test/lanternControls.test.tsx test/lanternReview.test.tsx test/nightfallLesson.test.tsx
```

---

## Attribution, License & Feedback

- **Upstream project:** Built on **[Mathua](https://github.com/chuma-beep/mathua)** by Wisdom Anwaegbu and Mathua contributors.
- **License:** MIT (see [LICENSE](LICENSE)).
- **Upstream vs fork issues:**
  - General Mathua engine, scheduler or multi-domain generator issues belong upstream at [`chuma-beep/mathua`](https://github.com/chuma-beep/mathua).
  - Feedback, bug reports or instructional ideas specific to Nightfall Grade 4 are welcome via issues on this fork.
