"""Mandatory frontend controls that accompany the Grade 4 wire and browser runs."""
import json
from pathlib import Path
import subprocess

from curriculum import require

# Minimum counts stop accidental skips. These named properties must also run,
# even if other tests are added. The form probe is fed by the Go replay itself.
SUITES = {
    "choices.test.ts": (12, "distinguishes diagram data on resume while ignoring reordered choices",
                        "replaces raw numeric parser error text only in Grade 4 family mode"),
    "oaPracticeVisual.test.tsx": (7, "keeps fixed stars and repeated panels countable",
                                  "separates the original border from each new group",
                                  "keeps a distant ones digit distinct from even and odd"),
    "answerFormat.test.ts": (21, "keeps both slots of an unfinished quotient",
                             "keeps decimal notation out of fraction scores without evaluating its value",
                             "guards mixed symbols and suffixes on standalone comparison prompts",
                             "agrees with the Go grader for every replayed Grade 4 section",
                             "keeps Stage 3 adaptive reteaching on-topic across every replayed Grade 4 section"),
    "assessmentDraft.test.ts": (3, "requires a matching learner, run, item, prompt and answer host"),
    "grade4EvidenceExplainability.test.tsx": (12, "renders S-tier strand map",
                                              "surfaces needs-attention skills at the top",
                                              "keeps screen and downloaded HTML aligned on live Resume guidance",
                                              "separates right, wrong and unknown starting-check counts on screen and downloaded HTML",
                                              "names two-digit multiplication in retention heading when another topic is retained and in reverse"),
    "guestRecovery.test.ts": (9, "keeps the learner restored during a delayed start",
                               "never recreates a cleared profile", "does not switch a submitted answer",
                               "does not repeat an old answer", "does not replace a newer session",
                               "preserves a newer token", "mints a bearer for the same guest"),
    "grade4AdaptiveReteach.test.tsx": (7, "shifts representation on miss 2, offers ungraded guided reconstruction on miss 3, survives reload and confirms same-facet recovery before advancing",
                                       "keeps flag-off lessons free of Grade 4 adaptive reteaching panels",
                                       "guards domain routing and disjoint active-question companions in Stage 3 reconstruction",
                                       "eliminates unrelated packs fallback on three-miss word subtraction and reload",
                                       "matches exact missed place digits and blocks frac.basics.parts completion on the wrong part role",
                                       "matches equivalent-fraction conversion direction in step check and Stage 3 across reload",
                                       "delivers upper-tier Grade 4 difficulty on screen for fluent Learn paths and carries difficulty into Section 2"),
    "grade4PlaceReteach.test.tsx": (2, "engages tenfold value shifts and place-value ratios in arith.place.thousands KP 2 across fresh and reload",
                                     "rejects unrelated leading digits in live KP 2 tenfold and ratio guided rebuilds with zero server submits"),
    "grade4RecoveryRegressions.test.tsx": (63, "keeps unfinished remainders ungraded on the starting check", "offers a look back instead of another round",
                                             "enforces protective cooldown across Night Sky",
                                             "separates measuring a checked angle from the new protractor draft",
                                             "keeps the original midpoint choice in the correction after scoring 84000",
                                             "keeps the original midpoint choice in the correction after scoring 85000",
                                             "checks an exposed remainder in the second slot with buffer work",
                                             "checks an exposed remainder in the second slot with interrupted work",
                                             "checks an exposed remainder in the second slot with saved work",
                                             "keeps a first prerequisite miss visible as practice needed on return",
                                             "retries two prices after reload before one price can finish the section",
                                             "retries the fraction decision before a different comparison can finish",
                                             "excludes the saved angle sum",
                                             "keeps a protractor setting", "keeps the last protractor adjustment",
                                             "keeps a learner midpoint mark", "explains why a finished prerequisite",
                                             "continues a required round directly", "never repeats a cleared prerequisite",
                                             "resumes the second angle decision in geo.basic.angles section 2", "resumes the second angle decision in geo.basic.angles section 3",
                                             "resumes the second angle decision in geo.basic.angle_measure section 1",
                                             "keeps a three-number list intact",
                                             "keeps the prerequisite route on Home resume", "contrasts an exposed trade count",
                                             "recovers a missing width before a direct perimeter can finish",
                                             "revisits a mixed-unit sum before a comparison can advance",
                                           "recovers the smaller equal group after reload then accepts a different comparison",
                                           "keeps an unresolved comparison after a correct answer to a different task",
                                           "keeps the chosen Sky topic fresh", "restores validated per-section recovery support",
                                           "recovers arith.dec.intro KP 2 nonzero hundredths line through reload and varied second success",
                                           "recovers frac.add.same KP 3 missing-part story through reload and varied second success",
                                           "recovers arith.dec.intro KP 1 decimal-writing decision through reload and varied second success",
                                           "recovers arith.dec.add KP 1 hundredths-to-tenths renaming through reload and varied second success",
                                           "keeps arith.dec.intro KP 2 clean pass unconstrained and blocks premature completion on non-matching retry",
                                           "recovers arith.place.thousands KP 2 ratio distance across reload then contrasts on the second success",
                                           "contrasts place value, division and regrouping on the second success and preserves a saved prompt on reload",
                                           "holds arith.mult.tables completion until a fresh upper-tables fact clears practice_recovery_focus",
                                           "holds regrouping and Group B section completion until server practice_recovery_focus clears",
                                           "requests shortcut_contrast on frac.ops.compare KP 1 second draw and reload, preserves saved prompt and requires fresh direct contradiction after a miss",
                                           "yields repeated-miss confirmed recovery to shortcut_contrast when fraction or remainder contrast is still owed, while preserving overlapping facet confirmation"),
    "lanternReview.test.tsx": (10, "honors the family review task with build flag 0",
                              "honors the family review task with build flag 1"),
    "lanternDraftEdges.test.tsx": (9, "counts the ones in each of six boxes", "checks for one set of ones", "flushes partial draft", "restores the amber correction"),
    "nightfallCalmPolish.test.tsx": (22, "removes red X on miss, keeps wrong silent, plays chime once on recovery and never replays on resume",
                                   "keeps both fractions and a neutral comparison blank",
                                     "speaks the price and bill in plain money feedback on Learn",
                                     "speaks the price and bill in plain money feedback on Review",
                                     "describes pause recovery honestly without claiming a departure",
                                     "renders estimate.sum first cue once before worked answer",
                                     "renders dec.compare first teaching move once before worked answer in Learn and Review",
                                     "renders dec.intro non-dictating first cue once before answer in Learn with opt-in speech, OFF default and fresh retry"),
    "mathInput.test.tsx": (28, "applies quiet editor settings", "restores unfinished fraction slots", "leaves the generic fraction editor unchanged",
                                 "hands the visible fraction to another control on blur with family flag 1",
                                 "hands the visible fraction to another control on blur with family flag 0",
                                 "preserves pending MathLive edits at page exit with family flag 1",
                                 "preserves pending MathLive edits at page exit with family flag 0",
                                 "reads the visible fraction on Enter", "renders the math editor for an expression-valued concept"),
    "nightfallHome.test.tsx": (34, "lets a parent sign in from a fresh browser",
                               "keeps a quiet queue separate from independent mastery",
                               "distinguishes follow-up skills with verified prior progress"),
    "nightfallLessonResume.test.tsx": (65, "shows a same-day finished round", "never ends a lesson",
                                       "restores a blank strip partition without inventing an answer",
                                       "lets a learner try the comparison cue without changing either answer",
                                       "restores earlier worked examples as closed references through completion",
                                       "repeats the printed money choice B", "repeats the printed money choice C",
                                       "shows Try it vs Show why on Think First", "hides the second prediction model until reveal",
                                       "hides worked answer behind Show worked answer when a usable cue exists"),
    "nightfallTools.test.tsx": (25, "speaks units outside math spans", "keeps transitions and emphasis",
                               "replays the complete visible split wall", "speaks visible retry teaching feedback",
                               "asks an unscored tens prediction on Lantern Light the path",
                               "hides Read aloud by default from display and tab order"),
    "quizHostCompletion.test.tsx": (5, "shows one verdict and distinguishes an empty ordinary family quiz"),
    "scrollOnNavigate.test.tsx": (4, "keeps a family task in view when it takes focus between navigation frames"),
    "quizResume.test.tsx": (15, 'binds the first edit after opening from ""', 'binds the first edit after opening from "previous"',
                            "can undo a first scratch edit", "does not claim the first edit is saved",
                            "surfaces 409 cooldown serverMessage, updates pruned questions_total on advance and shows saved done summary",
                            "treats 410 on resume-only reload as a closed quiz with Back to Learn"),
    "slice2PracticeVisual.test.tsx": (16, "removes one restored X from the chosen column",
                                      "describes a submitted drawing without asking for edits to a locked answer"),
    "timedQuizHost.test.tsx": (13, "keeps the original timed positions", "says the timed verdict once",
                                     "keeps timed choices visible on a fraction topic",
                                     "keeps unfinished remainders ungraded on timed quizzes", "guards incomplete equivalent-fraction answers"),
}


def verify_counts(counts):
    require(set(counts) == set(SUITES), "incomplete frontend suite list")
    for file, (minimum, *_) in SUITES.items():
        require(type(counts[file]) is int and counts[file] >= minimum, f"{file}: reduced coverage")


def verify(result):
    require(result["success"] is True, "frontend tests failed")
    counts = {}
    for suite in result["testResults"]:
        file = Path(suite["name"]).name
        require(file in SUITES and file not in counts and suite["status"] == "passed", "wrong suite: " + file)
        checks = suite["assertionResults"]
        require(all(a["status"] == "passed" for a in checks), file + ": missing, failed or skipped test")
        counts[file] = len(checks)
        for title in SUITES[file][1:]:
            require(any(a["title"].startswith(title) for a in checks), file + ": missing " + title)
    verify_counts(counts)
    require(sum(counts.values()) == result["numTotalTests"] == result["numPassedTests"], "test count mismatch")
    return counts


def run_suites(root, tmp, env, suite_names, out_name="vitest.json", max_workers=2):
    app = root / "web/next-app"
    path = tmp / out_name
    cmd = ["node", "node_modules/vitest/vitest.mjs", "run", *["test/" + f for f in suite_names],
           f"--maxWorkers={max_workers}", "--reporter=json", "--outputFile", str(path)]
    result = subprocess.run(cmd, cwd=app, env=env, timeout=480, capture_output=True)
    if result.returncode:
        if path.exists():
            for suite in json.loads(path.read_bytes())["testResults"]:
                if suite.get("status") != "passed":
                    print("Frontend failure in", Path(suite["name"]).name, flush=True)
        raise ValueError("run the Grade 4 frontend suite locally for failure details")
    return json.loads(path.read_bytes())


def merge_and_verify(results):
    merged = {
        "success": all(r.get("success") is True for r in results),
        "numTotalTests": sum(int(r.get("numTotalTests", 0)) for r in results),
        "numPassedTests": sum(int(r.get("numPassedTests", 0)) for r in results),
        "testResults": [suite for r in results for suite in r.get("testResults", [])],
    }
    counts = verify(merged)
    print("Frontend", sum(counts.values()), "passed", flush=True)
    return counts


def run(root, tmp, env):
    data = run_suites(root, tmp, env, list(SUITES), out_name="vitest.json", max_workers=2)
    counts = verify(data)
    print("Frontend", sum(counts.values()), "passed", flush=True)
    return counts
