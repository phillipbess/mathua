import json
from pathlib import Path
import tempfile
import unittest

import curriculum as c
import journey as j


class JourneyControls(unittest.TestCase):
    def test_grading_requires_the_saved_draft_to_disappear(self):
        from unittest.mock import Mock
        page = Mock()
        page.evaluate.side_effect = (True, True, False)
        j.routes.wait_for_draft_clear(page)
        self.assertEqual(page.evaluate.call_count, 3)
        page.evaluate.side_effect = None
        page.evaluate.return_value = True
        try:
            j.routes.wait_for_draft_clear(page, timeout=0)
        except ValueError as err:
            report = j.failure_details(err)
            self.assertIn("draft still present", report["error"])
            self.assertRegex(report["location"], r"^routes\.py:wait_for_draft_clear:\d+$")
        else:
            self.fail("residual draft was accepted")
        page.evaluate.return_value = None
        with self.assertRaisesRegex(ValueError, "read the assessment draft"):
            j.routes.wait_for_draft_clear(page)

    def test_browser_failure_has_a_safe_call_site(self):
        from unittest.mock import Mock
        page = Mock()
        page.evaluate.side_effect = RuntimeError("Content Security Policy: private-sample")
        try:
            j.routes.wait_for_draft_clear(page)
        except RuntimeError as err:
            report = j.failure_details(err)
        else:
            self.fail("browser exception was lost")
        self.assertEqual(report["error"], "RuntimeError")
        self.assertEqual(report["failure_kind"], "browser policy")
        self.assertRegex(report["location"], r"^routes\.py:has_assessment_draft:\d+$")
        self.assertNotIn("private-sample", json.dumps(report))
        self.assertNotIn(str(j.HERE), json.dumps(report))

    def test_browser_waits_respect_the_page_policy(self):
        import ast
        for module in (j, j.routes, j.recovery, j.presentation):
            source = Path(module.__file__).read_text(encoding="utf8")
            for node in ast.walk(ast.parse(source)):
                if isinstance(node, ast.Attribute):
                    self.assertNotEqual(node.attr, "wait_for_function", module.__name__)
                if isinstance(node, ast.keyword):
                    self.assertNotEqual(node.arg, "bypass_csp", module.__name__)

    def test_course_scan_binds_generator_output(self):
        summary = ("Course-wide Sentinel visited 74 topics (74 with active worked-example guards, "
                   "0 without worked-example guards: []), scanned 69000 generated Grade 4 items")
        replay = "Grade 4 replay seed=31 pairs=2760 digest=" + "1a"*32
        forms = "Grade 4 answer forms=2760 digest=" + "b2"*32
        choices = "Grade 4 wrong choices checked: default=1 guided=2"
        neighbors = "Grade 4 neighboring answers checked: default=3 guided=4"
        output = "\n".join([summary, forms, replay, choices, neighbors])
        scan, digest = j.course_scan(output, 31)
        self.assertEqual((scan["draws"], scan["replay_pairs"], scan["replay_digest"], digest),
                         (69000, 2760, "1a"*32, "b2"*32))
        items = [dict(KP=0, Question="A) 2\nB) 5", Answer="2"), dict(KP=1, Question="A) x\n\nB) y\n\nC) z", Answer="x"),
                 dict(KP=0, Question="8 - 8", Answer="0"), dict(KP=0, Question="8 + 1", Answer="9"),
                 dict(KP=1, Question="500 + 500", Answer="1,000"), dict(KP=1, Question="A list", Answer="1,2"),
                 dict(KP=1, Question="A fraction", Answer="1/2")]
        c.check_choice_counts(items, scan)
        with self.assertRaises(ValueError):
            c.check_choice_counts(items, dict(scan, default_choices=2, guided_choices=1))
        with self.assertRaises(ValueError):
            c.check_choice_counts(items, dict(scan, default_neighbors=4, guided_neighbors=3))
        for sample in (output+output, output.replace(choices, ""), output.replace("guided=2", "guided=0"),
                       output.replace(neighbors, ""), output.replace("default=3", "default=0"), output + "\n" + neighbors,
                       output.replace("74 with", "73 with"), output.replace("69000", "68999"),
                       output.replace("pairs=2760", "pairs=2759"), output.replace("forms=2760", "forms=2759"),
                       output.replace("seed=31", "seed=1"), output.replace(forms, ""), output.replace(replay, "")):
            with self.assertRaises(ValueError):
                j.course_scan(sample, 31)

    def test_execution_required(self):
        pkg = "./internal/server"
        ok = dict(Package="mathua/internal/server", Action="pass")
        named = dict(ok, Test="TestExample")
        j.verify_tests([named, ok], pkg, ["TestExample"])
        for events in ([ok], [named], [named, named, ok],
                       [named, dict(named, Action="fail"), ok],
                       [dict(named, Action="skip"), named, ok]):
            with self.assertRaises(ValueError):
                j.verify_tests(events, pkg, ["TestExample"])

    def test_answer_agreement(self):
        saved = [("9/15", 0, "practice")]
        j.verify_answer("9/15", "9/15", saved)
        for args in [("8/15", "9/15", saved), ("9/15", "8/15", saved),
                     ("9/15", "9/15", saved * 2), ("9/15", "9/15", []),
                     ("9/15", "9/15", [("8/15", 0, "practice")])]:
            with self.assertRaises(ValueError):
                j.verify_answer(*args)

    def test_working_save_needs_acknowledgment_and_durable_current_item(self):
        boxes = {"h": "100", "t": "20"}
        current = dict(concept_id="long", pending_question={"question": "315 ÷ 9"}, draft="12",
                       client_seq=42, visual_draft={"scratch_boxes": boxes})
        receipt = dict(saved=True, state=current)

        def check(result, state):
            j.verify_working_save(result, dict(state=state), "long", "315 ÷ 9", 42, boxes)

        check(receipt, current)
        for patch in [dict(saved=False), dict(stale=True), dict(saved=1)]:
            with self.assertRaises(ValueError):
                check(dict(receipt, **patch), current)
        for patch in [dict(concept_id="plot"), dict(client_seq=39), dict(draft=""), dict(visual_draft={}),
                      dict(pending_question={"question": "306 ÷ 9"})]:
            with self.assertRaises(ValueError):
                check(receipt, dict(current, **patch))
            with self.assertRaises(ValueError):
                check(dict(receipt, state=dict(current, **patch)), current)

    def test_multiples_list_in_mathml(self):
        rule = c.inventory()["arith.factor.multiple"][2][1]
        rest = "... 13 × 2 = 26. 13 belongs to both lists. First positive multiple. 13 × 0 = 0."
        c.evidence("13,26,39" + rest, rule, "MathML")
        for mangled in ("13,26,38", "13,260,39", "113,26,39", "13,26,390", "12,24,36,48"):
            with self.assertRaises(ValueError):
                c.evidence(mangled + rest, rule, "MathML")

    def test_receipt(self):
        info = dict(commit="candidate", tree="snapshot", dirty=False)
        ids = list(j.MAINTENANCE)
        scan = dict(visited=74, active=74, outside_worked_guards=[], draws=69000,
                    default_neighbors=1590, guided_neighbors=3350,
                    default_choices=481, guided_choices=938, replay_pairs=2760, replay_digest="3a"*32)
        good = dict(status="PASS", stage="complete", git=info, live=j.LIVE, maintenance=ids,
                    groups={p: ["TestGrade4"+n for n in v] for p, v in j.GROUPS.items()},
                    runner_sha256=j.fingerprint(), forms=2760,
                    frontend={f: spec[0] for f, spec in j.frontend.SUITES.items()},
                    curriculum=dict(topics=74, sections=156, presented=155, utterances=306, pictures=96, comparisons=616, lantern_replay=True),
                    browser=["msedge", "test"], lesson_scan=scan, replay_seed=14)
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "receipt.json"

            def status():
                return j.read_receipt(path, info, ids)["status"]

            self.assertEqual(status(), "HOLD")
            path.write_bytes(bytes([255]))
            self.assertEqual(status(), "HOLD")
            path.write_text(json.dumps(good))
            self.assertEqual(status(), "PASS")
            for delta in [dict(error="Error"), dict(location="routes.py:exercise:1"), dict(failure_kind="browser policy"),
                          dict(live=j.LIVE[:-1]), dict(groups={}),
                          dict(groups={**good["groups"], "./internal/server": good["groups"]["./internal/server"][:-1]}),
                          dict(groups={k: v for k, v in good["groups"].items() if k != "./internal/diagnostic"}),
                          dict(frontend={}),
                          dict(forms=2759), dict(curriculum=dict(good["curriculum"], lantern_replay=False)),
                          dict(curriculum=dict(good["curriculum"], comparisons=615)), dict(curriculum=dict(good["curriculum"], utterances=305)),
                          dict(maintenance=ids[:1]*4),
                          dict(git=dict(info, tree="old")), dict(runner_sha256="old"),
                          dict(replay_seed=True), dict(replay_seed=0), dict(replay_seed=1000000001),
                          dict(lesson_scan=dict(scan, replay_pairs=2759)),
                          dict(lesson_scan=dict(scan, default_choices=True)),
                          dict(lesson_scan=dict(scan, default_neighbors=0)),
                          dict(lesson_scan=dict(scan, guided_neighbors=True)),
                          dict(lesson_scan=dict(scan, guided_choices=0)),
                          dict(lesson_scan=dict(scan, replay_pairs=2760.0)),
                          dict(lesson_scan=dict(scan, replay_digest="abc")),
                          dict(lesson_scan=dict(scan, active=True)),
                          dict(lesson_scan=dict(scan, draws=69000.0)),
                          dict(lesson_scan=dict(scan, outside_worked_guards=["arith.sub.single"])),
                          dict(lesson_scan=dict(scan, active=73))]:
                path.write_text(json.dumps(dict(good, **delta)))
                self.assertEqual(status(), "HOLD", delta)

    def test_solid_action_contrast(self):
        gold, ice = "rgb(255, 224, 168)", "rgb(162, 220, 255)"
        for fill in (gold, ice):
            self.assertLess(j.recovery.contrast_ratio(ice, fill), 1.2)
            self.assertGreater(j.recovery.contrast_ratio("rgb(16, 27, 53)", fill), 9)
        with self.assertRaises(ValueError):
            j.recovery.contrast_ratio(ice, "rgba(0, 0, 0, 0)")

    def test_shortcut_required_subtests_and_diagnostic_manifest(self):
        self.assertIn("./internal/diagnostic", j.GROUPS)
        self.assertIn("DiagnosticShortcutContrast", j.GROUPS["./internal/diagnostic"])
        self.assertIn("ShortcutSequenceContrastsSentinel", j.GROUPS["./internal/server"])
        parent = "TestGrade4ShortcutSequenceContrastsSentinel"
        subs = j.REQUIRED_SUBTESTS["./internal/server"][parent]
        pkg_full = "github.com/chuma-beep/mathua/internal/server"
        base_events = [
            {"Action": "pass", "Package": pkg_full, "Test": ""},
            {"Action": "pass", "Package": pkg_full, "Test": parent},
            *[{"Action": "pass", "Package": pkg_full, "Test": f"{parent}/{s}"} for s in subs],
        ]
        j.verify_tests(base_events, "./internal/server", [parent])
        for drop in subs:
            reduced = [e for e in base_events if e["Test"] != f"{parent}/{drop}"]
            with self.assertRaises(ValueError):
                j.verify_tests(reduced, "./internal/server", [parent])

    def test_route_inventory(self):
        expected = {"Starting Check", "Learn", "Review", "Quiz", "Timed Quiz"}
        self.assertEqual({f"{r} at {w}" for w in (390, 1280) for r in expected}, set(j.routes.STAGES))
        self.assertEqual(len(set(j.LIVE)), len(j.LIVE))
        self.assertEqual(len(j.LIVE), 57)
        self.assertEqual(j.LIVE[j.LIVE.index("mobile miss")+1], "restored section help")
        self.assertIn("read aloud default and opt-in", j.LIVE)
        self.assertIn("comparison symbol guard", j.LIVE)
        self.assertIn("choice focus recovery", j.LIVE)
        self.assertIn("Lantern follow-up handoff", j.LIVE)
        self.assertEqual(j.LIVE[3:6], ["edit before reload", "scratch while opening", "real placeholder"])
        self.assertEqual(j.frontend.SUITES["mathInput.test.tsx"][0], 28)
        for flag in ("0", "1"):
            self.assertIn("hands the visible fraction to another control on blur with family flag " + flag,
                          j.frontend.SUITES["mathInput.test.tsx"][1:])
        self.assertGreaterEqual(j.frontend.SUITES["nightfallTools.test.tsx"][0], 25)
        for route in ("Learn", "Review"):
            self.assertIn(f"speaks the price and bill in plain money feedback on {route}",
                          j.frontend.SUITES["nightfallCalmPolish.test.tsx"][1:])
        self.assertIn("phone question, guidance and Sky return", j.presentation.STAGES)
        self.assertIn("equivalent fractions and diagram scale", j.presentation.STAGES)
        self.assertIn("interrupted startup", j.presentation.STAGES)
        self.assertEqual(sum(len(group) for group in j.GROUPS.values()), 80)
        self.assertIn("PlacementAccelerationSentinel", j.GROUPS["./internal/server"])
        self.assertIn("EightProfileAdaptiveEfficiencySentinel", j.GROUPS["./internal/server"])
        self.assertIn("F8LiveTimingAndPersistentDifficultySentinel", j.GROUPS["./internal/server"])
        self.assertIn("F8AssessmentTimingSentinel", j.GROUPS["./internal/engine"])
        self.assertIn("TeachingToPracticeAlignmentSentinel", j.GROUPS["./internal/server"])
        self.assertIn("UpperDifficultyAndVarietySentinel", j.GROUPS["./internal/server"])
        self.assertIn("SymmetryCountPool", j.GROUPS["./internal/generator/geometry"])
        self.assertIn("LineRelationshipChoices", j.GROUPS["./internal/generator/geometry"])
        self.assertIn("AngleChangePool", j.GROUPS["./internal/generator/geometry"])
        self.assertIn("GeometryCoherenceAndDiagnosis", j.GROUPS["./internal/engine"])
        self.assertIn("ParentGuidanceMatchesLiveResumeAndPlacementReconciliation", j.GROUPS["./internal/server"])
        self.assertIn("ExperienceSprintParentInsightAndReviewCap", j.GROUPS["./internal/server"])
        self.assertIn("lets a learner try the comparison cue without changing either answer",
                      j.frontend.SUITES["nightfallLessonResume.test.tsx"][1:])
        self.assertEqual(j.recovery.STAGES, ["quiet queue and saved lessons", "ones-digit contrast",
                                             "factor direction contrast", "interrupted product recovery",
                                             "live Sky topic continuity", "finished round after restart",
                                             "rapid fraction at Enter", "completed prerequisite route",
                                             "inclusive multiple retry", "whole list retry", "square factor retry",
                                             "restored plot removal", "fresh prerequisite check",
                                             "readable navigation links", "warm-up answer targets", "unfinished remainder",
                                             "comparison symbol guard", "choice focus recovery", "Lantern follow-up handoff",
                                             "protractor decision recovery", "short round contrast and reload"])
        for name in ("LessonStateCrossLessonOrderingAndSwitch", "InterleavedLessonDraftSentinel",
                     "PracticeDecisionRecoverySentinel", "RemainderContrastSentinel", "GraphSkillDemandAndRecoverySentinel",
                     "PlacementLevels",
                     "PracticeRestartPrefersUnseenStems",
                     "DiagramPredictionsMatchWorkedExamples",
                     "QuietQueueResumeSentinel", "CourseCompletionEvidenceSentinel", "HonestCompletionCopy",
                     "FactorContrastSentinel", "FactorMultipleKP2Integrity", "PrerequisiteActionSentinel", "PrerequisiteProofSentinel",
                     "LessonFollowUp", "FollowUpAfterOtherWork", "LessonPrivacyAndClue", "PlacementWarmups"):
            self.assertIn(name, j.GROUPS["./internal/server"])
        self.assertIn("ComparisonSymbolIntegritySentinel", j.GROUPS["./internal/engine"])
        self.assertIn("PlacementSeededSkipGuard", j.GROUPS["./internal/engine"])
        self.assertIn("SentinelNoBareSolutionFirstCue", j.GROUPS["./internal/engine"])
        self.assertIn("CompareExplanationAndWholeSizeIntegrity", j.GROUPS["./internal/generator/fractions"])
        self.assertEqual(len(j.MAINTENANCE), 4)

    def test_deployed_roles(self):
        topic = "arith.mult.double"
        rules = c.inventory()
        lesson = dict(concept_id=topic,
                      diagram_alt="6 rows of 23 lights with 120 round and 18 diamond lights.",
                      kps=[dict(label="Partial products", subgoals=["Split tens and ones"],
                                think_prompt="6 × 23. Is 6 × 20 = 120 the last step before 123?",
                                worked_example="6 × 23. 6 × 20 = 120. 6 × 3 = 18. 120 + 18 = 138.")])
        root = j.ROOT / "web/next-app/public/diagrams/arithmetic"
        chart = (root/"mult-double-nightfall.svg").read_bytes()
        self.assertEqual(chart.count(b"<circle "), 120)
        self.assertEqual(chart.count(b"6-6-6z"), 18)
        self.assertEqual(c.inspect_lesson(topic, rules[topic], lesson, chart), 3)
        for mutation in [(root/"mult-area-model-nightfall.svg").read_bytes(),
                         chart.replace(b"138", b"1138"), chart.replace(b"<circle ", b"<use "),
                         chart.replace(b"<circle ", b"<circle opacity=\"0\" ", 1),
                         chart.replace(b"<circle ", b"<circle transform=\"translate(50)\" ", 1)]:
            with self.assertRaises(ValueError):
                c.inspect_lesson(topic, rules[topic], lesson, mutation)
        for patch in [dict(think_prompt=""), dict(worked_example="23 + 6"), dict(diagram_first=True)]:
            changed = dict(lesson, kps=[dict(lesson["kps"][0], **patch)])
            with self.assertRaises(ValueError):
                c.inspect_lesson(topic, rules[topic], changed, chart)
        with self.assertRaises(ValueError):
            c.evidence("12 feet", "12 square feet", "area")

    def test_missing_marks_with_correct_labels(self):
        topic = "arith.add.carry"
        path = j.ROOT / "web/next-app/public/diagrams/arithmetic/add-carry-nightfall.svg"
        chart = path.read_text(encoding="utf8")
        art = c.inventory()[topic][0]
        c.verify_art(chart, art, topic)
        for tag in ("line", "rect"):
            missing = c.re.sub("<" + tag + "[^>]+/>", "", chart)
            self.assertEqual(c.svg_text(chart), c.svg_text(missing))
            with self.assertRaisesRegex(ValueError, "changed drawing"):
                c.verify_art(missing, art, topic)

    def test_math_units_and_remainders(self):
        good = [r"$1\text{ m} = 100\text{ cm}$", r"$3 \times \$28 = \$84$",
                r"$47 \div 6 = 7\text{ R }5$", r"$1\text{ ft} = 12\text{ in}$"]
        for equation in good:
            self.assertEqual(c.arithmetic(equation, "test"), 1)
        self.assertEqual(c.arithmetic(r"$2\text{ m } 35\text{ cm} = 2 \times 100 + 35 = 235\text{ cm}$", "test"), 2)
        for equation in [r"$1\text{ kg} = 100\text{ cm}$", r"$1\text{ m} = 10\text{ cm}$",
                         r"$47 \div 6 = 6\text{ R }11$", r"$47÷6=6 R 11$", r"$3 \times \$28 = \$82$",
                         r"$3 \text{ tens} = 3$", r"$1\text{ ft} = 10\text{ in}$"]:
            with self.assertRaises(ValueError):
                c.arithmetic(equation, "test")

    def test_display_and_inline_math_keep_boundaries(self):
        display = r"$$35^\circ + 55^\circ = 90^\circ$$"
        self.assertEqual(c.arithmetic(display + r" $\$5 + \$2 = \$7$ and $13-6=7$", "test"), 3)
        for text in (display + " $13 - 6 = 8$", r"$$35^\circ + 55^\circ = 80^\circ$$",
                     r"An item costs \$5. $$2+2=5$$ followed by $2+2=4$"):
            with self.assertRaises(ValueError):
                c.arithmetic(text, "test")

    def test_mathematical_contrasts(self):
        self.assertEqual(c.arithmetic(r"$0.4 = 0.40 > 0.38$ and $1\frac{2}{8}+2\frac{3}{8}=3\frac{5}{8}$", "test"), 3)
        for invalid in [r"$10 = 5$ pairs", r"$11 \div 4 = 2$", r"$3{,}000 - 1{,}458 = 1{,}541$",
                        r"$4\frac{5}{6}-1\frac{2}{6}=3\frac{2}{6}$", r"$2 \times 8 = 12$"]:
            with self.assertRaises(ValueError):
                c.arithmetic(invalid, "test")
        for visible, required in [("85,013", "5,013"), ("2.87", "87"), ("87/100", "87"),
                                  ("3/87", "87"), ("1,500", "1"), ("56 centimeters", "56 cent"),
                                  ("the width is 5", "id"), ("plus 1.42 seconds", "plus 1")]:
            self.assertFalse(c.contains(visible, required), visible)
        self.assertTrue(c.contains("first 87, then 65.", "87"))
        self.assertTrue(c.contains("35 centimeters.", "35 centimeters"))

    def test_spoken_mathematics(self):
        for raw, good, bad in [
            ("Start at 4 -> 4, 10, 16.", "Start at 4 to 4, 10, 16.", "Start at 4 minus is greater than 4, 10, 16."),
            ("$28 + 15 = 43$ sq ft", "28 plus 15 equals 43 square feet", "28 plus 15 equals 43 feet"),
            ("$48$ cm", "48 centimeters", "48 meters"),
            (r"$3\frac{1}{2}$ inches", "3 and 1 half inches", "3 and 1 fourth inches"),
            ("2 × 4", "2 times 4", "2 plus 4"),
            ("35° + 55°", "35 degrees plus 55 degrees", "35 degrees plus 50 degrees"),
        ]:
            c.verify_speech(raw, good, "test")
            with self.assertRaises(ValueError):
                c.verify_speech(raw, bad, "test")

    def test_place_shift_direction_matches_ordered_values_and_multiplier(self):
        good_raw = (
            "Every single step left in a base-ten number multiplies a digit's value by **$10$**:\n"
            "- In **$4{,}472$**, the left $4$ is worth **$4{,}000$** and the right $4$ is worth **$400$**. "
            "One step left means $4{,}000$ is **$10$ times** as great as $400$.\n"
            "- In **$1{,}748$**, the $7$ is worth **$700$**. In **$7{,}352$**, the $7$ is one place farther left. "
            "Now it is worth **$7{,}000$**, **$10$ times** as much. "
            "Moving $2$ steps left (from tens to thousands) makes it **$100$ times** as great.\n"
            "- Moving $3$ steps left (from ones to thousands) makes a digit **$1{,}000$ times** as great: "
            "for example, the $5$ in $4{,}325$ ($5$) compared to the $5$ in $5{,}148$ ($5{,}000$)."
        )
        good_spoken = (
            "Every single step left in a base-ten number multiplies a digit's value by 10: "
            "In 4,472, the left 4 is worth 4,000 and the right 4 is worth 400. "
            "One step left means 4,000 is 10 times as great as 400. "
            "In 1,748, the 7 is worth 700. In 7,352, the 7 is one place farther left. "
            "Now it is worth 7,000, 10 times as much. "
            "Moving 2 steps left (from tens to thousands) makes it 100 times as great. "
            "Moving 3 steps left (from ones to thousands) makes a digit 1,000 times as great: "
            "for example, the 5 in 4,325 (5) compared to the 5 in 5,148 (5,000)."
        )
        self.assertEqual(c.verify_place_shift_direction(good_raw, "raw", require_shift=True), 3)
        self.assertEqual(c.verify_place_shift_direction(good_spoken, "spoken", require_shift=True), 3)
        c.verify_speech(good_raw, good_spoken, "place shift speech")

        # Original PV-02 clauses (isolated so each detector path is verified),
        # reversed start/destination, wrong multiplier, digit-value mismatch and
        # reversed named places must all fail.
        old_between = (
            "Between **$7{,}352$** ($7{,}000$) and **$1{,}748$** ($700$), the $7$ moves $1$ step left, "
            "so its value is **$10$ times** as great."
        )
        old_named = "Moving $2$ steps left (thousands vs tens) makes it **$100$ times** as great."
        reversed_form = (
            "In **$7{,}352$**, the $7$ is worth **$7{,}000$**. In **$1{,}748$**, the $7$ is one place farther left. "
            "Now it is worth **$700$**, **$10$ times** as much."
        )
        wrong_mult = (
            "In **$1{,}748$**, the $7$ is worth **$700$**. In **$7{,}352$**, the $7$ is one place farther left. "
            "Now it is worth **$7{,}000$**, **$100$ times** as much."
        )
        wrong_digit_val = (
            "In **$1{,}748$**, the $7$ is worth **$70$**. In **$7{,}352$**, the $7$ is one place farther left. "
            "Now it is worth **$700$**, **$10$ times** as much."
        )
        reversed_named = "Moving $2$ steps left (from thousands to tens) makes it **$100$ times** as great."
        for bad in (old_between, old_named, reversed_form, wrong_mult, wrong_digit_val, reversed_named):
            with self.assertRaises(ValueError, msg=bad):
                c.verify_place_shift_direction(bad, "negative")
        two_named_only = (
            "Moving $1$ step left (from hundreds to thousands) makes it **$10$ times** as great. "
            "Moving $2$ steps left (from tens to thousands) makes it **$100$ times** as great."
        )
        two_number_only = (
            "In **$1{,}748$**, the $7$ is worth **$700$**. In **$7{,}352$**, the $7$ is one place farther left. "
            "Now it is worth **$7{,}000$**, **$10$ times** as much. "
            "In **$1{,}234$**, the $2$ is worth **$200$**. In **$2{,}519$**, the $2$ is one place farther left. "
            "Now it is worth **$2{,}000$**, **$10$ times** as much."
        )
        for incomplete in ("No shift statement here.", two_named_only, two_number_only):
            with self.assertRaises(ValueError, msg=incomplete):
                c.verify_place_shift_direction(incomplete, "incomplete", require_shift=True)

    def test_frontend_must_execute_named_controls(self):
        results = []
        for file, (n, *titles) in j.frontend.SUITES.items():
            checks = [dict(status="passed", title=t) for t in titles + ["other"]*(n-len(titles))]
            results.append(dict(status="passed", name=file, assertionResults=checks))
        total = sum(len(v["assertionResults"]) for v in results)
        data = dict(success=True, numTotalTests=total, numPassedTests=total, testResults=results)
        self.assertEqual(sum(j.frontend.verify(data).values()), total)
        for suite in results:
            for check in suite["assertionResults"]:
                original = check["title"]
                if original == "other":
                    continue
                with self.subTest(file=suite["name"], title=original):
                    check["status"] = "skipped"
                    with self.assertRaises(ValueError):
                        j.frontend.verify(data)
                    check.update(status="passed", title="unrelated passing test")
                    with self.assertRaises(ValueError):
                        j.frontend.verify(data)
                    check["title"] = original

    def test_presentation_shards_cover_all_non_lantern_sections(self):
        rules = c.inventory()
        buckets = j.presentation.split_topics(rules, 3)
        self.assertEqual(len(buckets), 3)
        flat = [t for b in buckets for t in b]
        expected = [t for t in rules if t != c.LANTERN]
        self.assertEqual(len(flat), len(set(flat)))
        self.assertEqual(set(flat), set(expected))
        self.assertEqual(sum(len(rules[t]) - 1 for t in flat), 155)
        self.assertTrue(all(len(b) > 0 for b in buckets))

    def test_web_cache_key_invalidates_on_any_input_change(self):
        env = {"MATHUA_GRADE4": "1", "NEXT_PUBLIC_GRADE4": "1", "NEXT_PUBLIC_SAME_ORIGIN_API": "1"}
        base = j.web_cache_key("web1", "data1", "v22.0.0", env, "deps1")
        self.assertEqual(base, j.web_cache_key("web1", "data1", "v22.0.0", dict(env), "deps1"))
        self.assertNotEqual(base, j.web_cache_key("web2", "data1", "v22.0.0", env, "deps1"))
        self.assertNotEqual(base, j.web_cache_key("web1", "data2", "v22.0.0", env, "deps1"))
        self.assertNotEqual(base, j.web_cache_key("web1", "data1", "v22.1.0", env, "deps1"))
        self.assertNotEqual(base, j.web_cache_key("web1", "data1", "v22.0.0", env, "deps2"))
        for override in (
            {"MATHUA_GRADE4": "0"},
            {"NEXT_PUBLIC_GRADE4": "0"},
            {"NEXT_PUBLIC_SAME_ORIGIN_API": "0"},
            {"SW_VERSION": "custom"},
            {"NODE_ENV": "development"},
            {"NEXT_PUBLIC_SITE_URL": "https://example.test"},
        ):
            self.assertNotEqual(base, j.web_cache_key("web1", "data1", "v22.0.0", {**env, **override}, "deps1"))
