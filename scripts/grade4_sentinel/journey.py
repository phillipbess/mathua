"""Grade 4 production journey. Uses a disposable local database and test profiles."""
import argparse
from concurrent.futures import ThreadPoolExecutor
from contextlib import closing, contextmanager
import datetime as dt
import hashlib
import json
import os
from pathlib import Path
import re
import secrets
import shutil
import socket
import sqlite3
import subprocess
import tempfile
import time
import zipfile

import curriculum
import frontend
import presentation
import recovery
import routes

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
MAINTENANCE = {
    "G4-FORM-001": ("./internal/engine", "TestGrade4AnswerIntegrityFormatAndGradingSentinel", ""),
    "G4-EVID-004": ("./internal/server", "TestGrade4DiagnosticReplayIntegritySentinel", ""),
    "G4-CONT-004": ("./internal/server", "TestGrade4VisualDraftCompareAndSubZerosSentinel", ""),
    "G4-REPT-001": ("./internal/server", "TestGrade4PlacementProbeIdentityAndRetryReportingSentinel", ""),
}


def identity(root):
    def git(*args):
        return subprocess.check_output(["git", *args], cwd=root, timeout=60).strip().decode("utf8")
    return {"commit": git("rev-parse", "HEAD"), "tree": git("rev-parse", "HEAD^{tree}"),
            "branch": git("rev-parse", "--abbrev-ref", "HEAD"),
            "dirty": bool(git("status", "--porcelain", "--untracked-files=normal"))}


def fingerprint():
    result = hashlib.sha256()
    for path in sorted([*HERE.glob("*.py"), HERE / "lesson-meaning.txt"]):
        result.update(path.name.encode() + b"\0" + path.read_bytes().replace(b"\r\n", b"\n") + b"\0")
    return result.hexdigest()


def check_manifest(catalog, validate):
    if catalog is None:
        require(validate is None, "missing maintenance catalog")
        return
    data = json.loads(catalog.read_bytes())
    require(isinstance(data, dict) and callable(validate), "invalid maintenance catalog")
    valid, _, entries = validate(data.get("defects"))
    require(valid and len(entries) == len(MAINTENANCE) and {
        d["id"]: (d["go_package"], d["go_test"], d.get("go_subtest", "")) for d in entries
    } == MAINTENANCE, "maintenance catalog and journey disagree")


def verify_curriculum(result):
    require(result["lantern_replay"] is True, "missing custom studio evidence")
    for k, v in dict(topics=74, sections=156, presented=155, utterances=306, pictures=96).items():
        require(type(result[k]) is int and result[k] == v, "incomplete presentation: " + k)
    require(type(result["comparisons"]) is int and result["comparisons"] >= 616, "reduced arithmetic coverage")


# Each case runs against its own fixture. Never combine different learners into
# a single assertion. Each Go group also checks more than its short name implies.
GROUPS = {
    "./cmd/mathua": ["FamilyRestartGuestSentinel"],
    "./internal/diagnostic": ["DiagnosticShortcutContrast"],
    "./internal/generator/arithmetic": ["CountOnOrderAndDoubles"],
    "./internal/generator/fractions": ["CompareDistinctReasoning", "CompareExplanationAndWholeSizeIntegrity"],
    "./internal/generator/geometry": ["SymmetryCountPool", "LineRelationshipChoices", "AngleChangePool"],
    "./internal/engine": [
        "MCShortcutIntegrity", "GeometryCoherenceAndDiagnosis", "PracticeCooldownLocalDayDSTAndMidnight",
        "PlacementCoreDelayedConfirmationAndMasteryIntegrity", "BlindReviewHoldRepairsAndSentinelGuards",
        "PlacementSeededSkipGuard",
        "DistributionIntegrity", "AnswerIntegrityFormatAndGradingSentinel", "ComparisonSymbolIntegritySentinel",
        "SentinelFirstProof", "F8AssessmentTimingSentinel",
        "SentinelNegatedStemMisrouting", "SentinelNoUnobservedAttribution",
        "SentinelNoFirstCueAnswerReveal", "SentinelNoBareSolutionFirstCue", "SentinelNoBlanketOperationBans",
    ],
    "./internal/server": [
        "CooledLessonBookmarkYieldsToScheduledAlternative", "ElapsedPredictionMatchesTimeline",
        "FourDigitKP4RoundingConsistency", "LessonStateRecoverySupportAndRegroupFocus",
        "PracticeDecisionRecoverySentinel", "RemainderContrastSentinel", "ShortcutSequenceContrastsSentinel",
        "GraphSkillDemandAndRecoverySentinel", "PlacementLevels", "PlacementAccelerationSentinel",
        "EightProfileAdaptiveEfficiencySentinel", "F8LiveTimingAndPersistentDifficultySentinel",
        "ParentGuidanceMatchesLiveResumeAndPlacementReconciliation", "ExperienceSprintParentInsightAndReviewCap",
        "ParentMCMissShowsSelectedOptionText",
        "BlindHouseholdRecoveryAndReportIdentity", "BlindReviewLessonBatchAndMetadataGuards",
        "SentinelWall23CountedOnce", "SentinelSkyChartedDistinguishesInferredFromDirect",
        "Batch1Lessons", "LanternLessonKPFallbackAvoidsAdultTextbook",
        "PatternPredictionMatchesWorkedJumps", "DiagramPredictionsMatchWorkedExamples",
        "PredictionQuantitiesReachReveal", "MoneyThinkPromptMathAndEscaping",
        "CourseWide74LessonLeakSentinel", "TeachingToPracticeAlignmentSentinel", "UpperDifficultyAndVarietySentinel", "StartingCheckAndQuizNextFormatMetadataSentinel",
        "DiagnosticReplayIntegritySentinel", "ParentPauseVsOutageAndResumeSentinel",
        "ResumePendingQuestionGradesOnceAfterServerRestart", "EligibilityTransitionBeforeNextInputSentinel",
        "PracticeOnlyMasteryPreservesUnfinishedBookmarkSentinel", "SkyRetentionParityWithParent",
        "FamilyRecoveryDistinctProfileCodesAndFreshCounts", "SkyChartedReasonDistinction",
        "SentinelGuidedPracticeNeverEarnsIndependentCredit", "WeeklyWindowMembership",
        "WeeklyPracticeRecoveryGuidance", "PlacementProbeIdentityAndRetryReportingSentinel",
        "VisualDraftCompareAndSubZerosSentinel", "PracticeRestartPrefersUnseenStems",
        "LessonStateCrossLessonOrderingAndSwitch", "InterleavedLessonDraftSentinel",
        "QuietQueueResumeSentinel", "CourseCompletionEvidenceSentinel", "HonestCompletionCopy",
        "FactorContrastSentinel", "FactorMultipleKP2Integrity", "PrerequisiteActionSentinel", "PrerequisiteProofSentinel",
        "LessonFollowUp", "FollowUpAfterOtherWork", "LessonPrivacyAndClue", "PlacementWarmups",
    ],
}
CID = "frac.basics.equivalent"
LIVE = ["diagnostic replay", "parent pause", "restart and recovery", "edit before reload",
        "scratch while opening", "real placeholder", "rapid strip draft", "mobile miss", "restored section help",
        "saved answer", "paper topic parity", "parent and HTML",
        "parent profile handoff", "unfinished plot fraction", "spoken worked example",
        "ungraded working boxes", "prediction and picture", "section correction"] + routes.STAGES + recovery.STAGES + presentation.STAGES + ["read aloud default and opt-in", "late guest handoff"]


def require(ok, message):
    if not ok:
        raise ValueError(message)


REQUIRED_SUBTESTS = {
    "./internal/server": {
        "TestGrade4ShortcutSequenceContrastsSentinel": [
            "frac-compare-oracle-and-batches",
            "frac-compare-reload-and-miss",
            "sibling-sequence-contrasts",
            "direct-placement-shortcut-contrast",
            "flag-off-parity",
        ],
    },
}


def verify_tests(events, pkg, names):
    passed = []
    passed_sub = {}
    for e in events:
        if e.get("Action") in ("skip", "fail", "build-fail"):
            raise ValueError(f"{pkg}: {e['Action']} {e.get('Test', '')}")
        if e.get("Action") == "pass":
            test_name = e.get("Test", "")
            if "/" not in test_name:
                require(e.get("Package", "").endswith(pkg[1:]), "wrong test package")
                passed.append(test_name)
            else:
                require(e.get("Package", "").endswith(pkg[1:]), "wrong test package")
                parent, sub = test_name.split("/", 1)
                if "/" not in sub:
                    passed_sub.setdefault(parent, set()).add(sub)
    require(sorted(passed) == sorted(["", *names]), f"{pkg}: missing or duplicate test result")
    for parent, required in REQUIRED_SUBTESTS.get(pkg, {}).items():
        if parent in names:
            missing = [s for s in required if s not in passed_sub.get(parent, set())]
            require(not missing, f"{pkg}: {parent} missing required subtests {missing}")


def course_scan(lines, seed):
    """Bind the coverage summary and both independent artifacts to the same sample."""
    summaries = re.findall(r"visited 74 topics \(74 with active worked-example guards, "
                           r"0 without worked-example guards: \[\]\), scanned (\d+) generated Grade 4 items", lines)
    require(len(summaries) == 1 and int(summaries[0]) == 69000, "missing or reduced course scan")
    draws = int(summaries[0])
    proof = re.findall(r"Grade 4 replay seed=(\d+) pairs=(\d+) digest=([0-9a-f]{64})\b", lines)
    require(len(proof) == 1, "missing or duplicate replay")
    replay_seed, pairs, digest = proof[0]
    require(int(replay_seed) == seed and int(pairs)*25 == draws, "missing or incomplete paired replay")
    forms = re.findall(r"Grade 4 answer forms=(\d+) digest=([0-9a-f]{64})\b", lines)
    require(len(forms) == 1 and forms[0][0] == pairs, "missing Go/TS form evidence")
    counts = re.findall(r"Grade 4 wrong choices checked: default=(\d+) guided=(\d+)\b", lines)
    require(len(counts) == 1 and all(int(n) > 0 for n in counts[0]), "missing or duplicate choice checks")
    neighbors = re.findall(r"Grade 4 neighboring answers checked: default=(\d+) guided=(\d+)\b", lines)
    require(len(neighbors) == 1 and all(int(n) > 0 for n in neighbors[0]), "missing or duplicate neighboring-answer checks")
    return dict(visited=74, active=74, outside_worked_guards=[], draws=draws,
                default_choices=int(counts[0][0]), guided_choices=int(counts[0][1]),
                default_neighbors=int(neighbors[0][0]), guided_neighbors=int(neighbors[0][1]),
                replay_pairs=int(pairs), replay_digest=digest), forms[0][1]


def tests(root, env, report):
    def run_pkg(item):
        pkg, suffixes = item
        names = ["TestGrade4" + name for name in suffixes]
        result = subprocess.run(["go", "test", "-json", "-count=1", "-run",
                                 "^(" + "|".join(names) + ")$", pkg],
                                cwd=root, env=env, capture_output=True, timeout=360)
        events = [json.loads(line) for line in result.stdout.splitlines()]
        verify_tests(events, pkg, names)
        result.check_returncode()
        scan_info = None
        forms_count = None
        if pkg == "./internal/server":
            lines = "".join(e.get("Output", "") for e in events
                            if e.get("Test") == "TestGrade4CourseWide74LessonLeakSentinel")
            scan_info, digest = course_scan(lines, report["replay_seed"])
            forms_count = curriculum.forms(Path(env["NIGHTFALL_SENTINEL_FORMS"]), digest, scan_info)
        print(pkg, len(names), "passed", flush=True)
        return pkg, names, scan_info, forms_count

    with ThreadPoolExecutor(max_workers=3) as pool:
        results = list(pool.map(run_pkg, GROUPS.items()))
    for pkg, names, scan_info, forms_count in results:
        if scan_info is not None:
            report["lesson_scan"] = scan_info
            report["forms"] = forms_count
        report["groups"][pkg] = names


def _copy_node_modules(src, dst):
    if os.name == "nt":
        try:
            proc = subprocess.run(
                ["robocopy", str(src), str(dst), "/E", "/SL", "/R:2", "/W:1",
                 "/NFL", "/NDL", "/NJH", "/NJS", "/NC", "/NS", "/NP", "/MT:16",
                 "/XD", ".cache", ".vite", ".vite-temp", ".turbo"],
                stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=300,
            )
            if proc.returncode < 8 and dst.is_dir():
                return
        except (OSError, subprocess.TimeoutExpired):
            pass
        shutil.rmtree(dst, ignore_errors=True)
    shutil.copytree(src, dst, symlinks=True,
                    ignore=shutil.ignore_patterns(".cache", ".vite", ".vite-temp", ".turbo"))


def web_cache_key(web_tree, data_tree, node_version, env, deps_digest=""):
    parts = [
        web_tree,
        data_tree,
        node_version,
        os.name,
        deps_digest,
        f"MATHUA_GRADE4={env.get('MATHUA_GRADE4', '')}",
        f"SW_VERSION={env.get('SW_VERSION', '')}",
        f"NODE_ENV={env.get('NODE_ENV', '')}",
    ]
    for key in sorted(k for k in env if k.startswith("NEXT_PUBLIC_")):
        parts.append(f"{key}={env[key]}")
    return hashlib.sha256("\0".join(parts).encode("utf8")).hexdigest()


def build(root, tmp, env, rev):
    # Work only on a clean committed snapshot. Avoid rebuilding in a running Next dev tree.
    app = tmp / "web/next-app"
    archive = tmp / "src.zip"
    binary = tmp / ("mathua.exe" if os.name == "nt" else "mathua")

    def build_go():
        subprocess.run(["go", "build", "-o", str(binary), "./cmd/mathua"], cwd=root,
                       env=env, check=True, timeout=300)

    def build_web():
        deps = root / "web/next-app/node_modules"
        use_cache = env.get("NIGHTFALL_SENTINEL_NO_WEB_CACHE") != "1"
        cache_dir = None
        cache_key = ""
        if use_cache:
            try:
                web_tree = subprocess.check_output(
                    ["git", "rev-parse", f"{rev}:web/next-app"], cwd=root, timeout=60
                ).strip().decode("utf8")
                data_tree = subprocess.check_output(
                    ["git", "rev-parse", f"{rev}:data"], cwd=root, timeout=60
                ).strip().decode("utf8")
                node_ver = subprocess.check_output(
                    ["node", "--version"], cwd=root, env=env, timeout=30
                ).strip().decode("utf8")
                lock = deps / ".package-lock.json"
                deps_digest = hashlib.sha256(lock.read_bytes()).hexdigest() if lock.is_file() else ""
                cache_key = web_cache_key(web_tree, data_tree, node_ver, env, deps_digest)
                cache_dir = Path(tempfile.gettempdir()) / "nightfall-sentinel-web-cache" / cache_key[:24]
                manifest = cache_dir / "manifest.json"
                if (cache_dir / "out/learn.html").exists() and manifest.exists():
                    if json.loads(manifest.read_text(encoding="utf8")).get("key") == cache_key:
                        subprocess.run(["git", "archive", "--format=zip", "-o", str(archive), rev,
                                        "data"], cwd=root, check=True, timeout=180)
                        with zipfile.ZipFile(archive) as z:
                            z.extractall(tmp)
                        app.mkdir(parents=True, exist_ok=True)
                        shutil.copytree(cache_dir / "out", app / "out")
                        require((app / "out/learn.html").exists(), "missing cached production lesson")
                        print("Web build cache hit", cache_key[:12], flush=True)
                        return
            except (OSError, subprocess.SubprocessError, ValueError):
                shutil.rmtree(app / "out", ignore_errors=True)
                cache_dir = None

        subprocess.run(["git", "archive", "--format=zip", "-o", str(archive), rev,
                        "web/next-app", "data"], cwd=root, check=True, timeout=180)
        with zipfile.ZipFile(archive) as z:
            z.extractall(tmp)
        require(deps.is_dir(), "install the worktree frontend dependencies")
        # Default Next builds must resolve their dependencies inside the snapshot.
        # A junction plus --webpack changes the font filenames from the packaged build.
        _copy_node_modules(deps, app / "node_modules")
        for script in ["scripts/copy-mathlive-fonts.mjs", "scripts/build-graph.mjs",
                       "scripts/build-flow-layout.mjs", "node_modules/next/dist/bin/next",
                       "scripts/stamp-sw.mjs"]:
            args = ["build"] if script.endswith("/next") else []
            subprocess.run(["node", script, *args], cwd=app, env=env, check=True,
                           stdout=subprocess.DEVNULL, timeout=420)
        require((app / "out/learn.html").exists(), "missing production lesson")
        if cache_dir is not None:
            staging = cache_dir.parent / f".tmp-{cache_key[:12]}-{secrets.token_hex(4)}"
            try:
                cache_dir.parent.mkdir(parents=True, exist_ok=True)
                shutil.copytree(app / "out", staging / "out")
                (staging / "manifest.json").write_text(json.dumps({"key": cache_key}), encoding="utf8")
                if cache_dir.exists():
                    shutil.rmtree(cache_dir, ignore_errors=True)
                os.replace(staging, cache_dir)
            except OSError:
                shutil.rmtree(staging, ignore_errors=True)

    with ThreadPoolExecutor(max_workers=2) as pool:
        go_fut = pool.submit(build_go)
        web_fut = pool.submit(build_web)
        go_fut.result()
        web_fut.result()
    return binary


@contextmanager
def serve(binary, port, db, env):
    proc = subprocess.Popen([str(binary), "-port", str(port)], cwd=binary.parent,
                            env={**env, "DATABASE_URL": str(db)},
                            stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    try:
        for _ in range(450):
            require(proc.poll() is None, "isolated server failed to start")
            try:
                with socket.create_connection(("127.0.0.1", port), timeout=0.25):
                    break
            except OSError:
                time.sleep(0.1)
        else:
            raise TimeoutError("server startup")
        yield
    finally:
        if proc.poll() is None:
            proc.terminate()
        proc.wait(timeout=15)


def verify_answer(displayed, sent, rows):
    require(displayed == sent == "9/15", "widget and submitted answer differ")
    require(rows == [("9/15", 0, "practice")], "expected one matching saved practice miss")


def _reserve_ports(count):
    sockets = []
    ports = []
    try:
        for _ in range(count):
            sock = socket.socket()
            sock.bind(("127.0.0.1", 0))
            sockets.append(sock)
            ports.append(sock.getsockname()[1])
    finally:
        for sock in sockets:
            sock.close()
    return ports


def _setup_shard(binary, env, name, port):
    # Each shard keeps its profile folder as a direct child of binary.parent
    # so db.parent.parent resolves to the production snapshot root.
    folder = binary.parent / f"profile-{name}"
    db = folder / "family.db"
    password = secrets.token_hex(18) + "Aa9!"
    subprocess.run([str(binary), "family", "setup", str(folder)], input=password.encode(),
                   cwd=binary.parent, env=env, check=True, capture_output=True)
    return folder, db, port, f"http://127.0.0.1:{port}", password


def _make_wire(ctx, base):
    def wire(path, token="", body=None, status=200):
        r = ctx.request.fetch(base + "/api/" + path, method="GET" if body is None else "POST",
                              headers={"Authorization": "Bearer " + token} if token else {},
                              data=body, max_redirects=0)
        require(r.status == status, f"{path}: HTTP {r.status}, expected {status}")
        return r.json()
    return wire


def live(binary, env, channel, report):
    from playwright.sync_api import sync_playwright
    core_port, routes_port, rec_port, pres0_port, pres1_port, pres2_port = _reserve_ports(6)
    pres_rules = presentation.inventory()
    pres_slices = presentation.split_topics(pres_rules, 3)

    def run_core_shard():
        srep = {"live": [], "stage": "diagnostic replay"}
        tail = []
        try:
            folder, db, port, base, password = _setup_shard(binary, env, "core", core_port)
            with sync_playwright() as pw:
                browser = pw.chromium.launch(channel=channel)
                srep["browser"] = [channel, browser.version]
                ctx = browser.new_context(viewport={"width": 390, "height": 844})
                ctx.set_default_timeout(10000)
                try:
                    p = ctx.new_page()
                    wire = _make_wire(ctx, base)

                    def parent():
                        return wire("auth/login", body=dict(username="localparent", password=password))["token"]

                    def saved(concept=CID):
                        with closing(sqlite3.connect(db.as_uri()+"?mode=ro", uri=True)) as c:
                            return c.execute("SELECT answer, correct, source FROM attempts WHERE student_id=? AND concept_id=?",
                                             (uid, concept)).fetchall()

                    done = srep["live"]
                    diag = "goal/diagnostic"
                    with serve(binary, port, db, env):
                        p.goto(base + "/learn")
                        p.locator('a[href*="onboard"]').first.wait_for()
                        uid, tok = p.evaluate("[localStorage.mathua_guest_id,localStorage.mathua_guest_token]")
                        other = wire("auth/guest", body={"name": "Guest"})
                        oid, otok = other["student_id"], other["token"]
                        require(uid != oid, "guest profiles collided")
                        owner = parent()
                        q = wire(diag, otok, {"concept_ids": ["arith.mult.double", "arith.sub.zeros", "frac.ops.compare"]})
                        ans = dict(session_id=q["session_id"], work_id=q["work_id"], concept_id=q["concept_id"],
                                   elapsed=3, answer="", dont_know=True)
                        nxt = wire(diag+"/answer", otok, ans)
                        replay = wire(diag+"/answer", otok, ans)
                        require(nxt["work_id"] == replay["work_id"] != q["work_id"] and
                                nxt["question"] == replay["question"], "replayed Next changed")
                        wire(diag+"/answer", otok, dict(ans, answer="3", dont_know=False), 409)
                        done.append("diagnostic replay")
                        srep["stage"] = "parent pause"
                        ctrl = "admin/lantern/controls"
                        resume = {"session_id": q["session_id"]}
                        wire(ctrl, owner, dict(student_id=oid, action="pause",
                                               until=str(dt.date.today()+dt.timedelta(days=3))))
                        paused = wire(diag+"/resume", otok, resume, 409)
                        require(paused["code"] == "FAMILY_PAUSED", "pause mistaken for stale work")
                        done.append("parent pause")

                    # Only set eligibility for the other, untouched widget learner. No synthetic credit.
                    with closing(sqlite3.connect(db)) as c:
                        require(c.execute("select count(*) from attempts where student_id=?", (oid,)).fetchone() == (1,),
                                "retry or pause created an extra attempt")
                        c.execute("update students set diagnostic_completed=1 where id=?", (uid,))
                        for pre in ("frac.basics.parts", "arith.mult.tables",
                                    "frac.basics.number_line", "frac.mixed.add", "frac.mixed.sub",
                                    "arith.div.partial_quotients", "arith.mult.triple", "arith.sub.zeros",
                                    "frac.sub.same", "arith.div.remainder"):
                            c.execute("insert into concept_progress(student_id,concept_id,status,attempts) values(?,?,'MASTERED',5)",
                                      (uid, pre))
                        c.commit()
                    with serve(binary, port, db, env):
                        srep["stage"] = "restart and recovery"
                        owner = parent()
                        learners = wire("admin/family/learners", owner)["learners"]
                        require({x["student_id"] for x in learners} == {uid, oid}
                                and len({x["profile_code"] for x in learners}) == 2, "guest recovery after restart")
                        recovered = wire("admin/family/recover", owner, dict(student_id=oid))
                        require(recovered["student_id"] == oid, "wrong recovered guest")
                        wire(ctrl, owner, dict(student_id=oid, action="resume"))
                        current = wire(diag+"/resume", recovered["token"], resume)
                        require(current["work_id"] == nxt["work_id"] and current["question"] == nxt["question"],
                                "restart changed current question")
                        done.append("restart and recovery")
                        srep["stage"] = "core widget and report"
                        widget(p, wire, tok, uid, owner, base, saved, done)
                        export_check(ctx, base, password, done, folder)
                        plot_fraction(ctx.new_page(), wire, tok, base, saved, done)
                        working_boxes(ctx.new_page(), wire, tok, base, saved, done)
                        mixed_picture(ctx.new_page(), wire, tok, base, saved, done)
                        section_history(ctx.new_page(), wire, tok, base, saved, done)
                    with serve(binary, port, db, env):
                        srep["stage"] = "read aloud default and opt-in"
                        read_aloud_preference(browser, base, password, tail)
                        srep["stage"] = "late guest handoff"
                        late_guest_handoff(browser, base, password, uid, db)
                        tail.append("late guest handoff")
                finally:
                    ctx.close()
                    browser.close()
            return {"browser": srep["browser"], "head": srep["live"], "tail": tail}
        except Exception as err:
            err._sentinel_stage = srep["stage"]
            raise

    def run_routes_shard():
        srep = {"live": [], "stage": routes.STAGES[0]}
        try:
            _, db, port, base, _ = _setup_shard(binary, env, "routes", routes_port)
            with sync_playwright() as pw:
                browser = pw.chromium.launch(channel=channel)
                try:
                    with serve(binary, port, db, env):
                        routes.run(browser, base, db, srep)
                finally:
                    browser.close()
            return srep
        except Exception as err:
            err._sentinel_stage = srep["stage"]
            raise

    def run_recovery_shard():
        srep = {"live": [], "stage": recovery.STAGES[0]}
        try:
            folder, db, port, base, password = _setup_shard(binary, env, "recovery", rec_port)
            with sync_playwright() as pw:
                browser = pw.chromium.launch(channel=channel)
                ctx = browser.new_context(viewport={"width": 390, "height": 844})
                ctx.set_default_timeout(10000)
                wire = _make_wire(ctx, base)
                try:
                    # Separate server lifetimes keep the guest creation rate realistic.
                    # Keep the normal auth, write and throttling policies enabled.
                    with serve(binary, port, db, env):
                        recovery.run(browser, base, db, wire, srep)
                    with serve(binary, port, db, env):
                        recovery.run_interactions(browser, base, db, wire, srep)
                    with serve(binary, port, db, env):
                        recovery.run_handoffs(browser, base, db, wire, srep, password, folder)
                finally:
                    ctx.close()
                    browser.close()
            return srep
        except Exception as err:
            err._sentinel_stage = srep["stage"]
            raise

    def run_presentation_primary():
        srep = {"live": [], "stage": presentation.STAGES[0]}
        try:
            _, db, port, base, _ = _setup_shard(binary, env, "presentation-0", pres0_port)
            with sync_playwright() as pw:
                browser = pw.chromium.launch(channel=channel)
                ctx = browser.new_context(viewport={"width": 390, "height": 844})
                ctx.set_default_timeout(10000)
                wire = _make_wire(ctx, base)
                try:
                    with serve(binary, port, db, env):
                        cur, count, sections, spoken, pictures = presentation.run_primary(
                            browser, base, db, wire, capture_speech, srep, pres_rules, pres_slices[0]
                        )
                        srep["meta"] = (cur, count, sections, spoken, pictures)
                finally:
                    ctx.close()
                    browser.close()
            return srep
        except Exception as err:
            err._sentinel_stage = srep["stage"]
            raise

    def run_presentation_worker(idx, port_num, topic_names):
        srep = {"live": [], "stage": presentation.STAGES[1]}
        try:
            _, db, port, base, _ = _setup_shard(binary, env, f"presentation-{idx}", port_num)
            with sync_playwright() as pw:
                browser = pw.chromium.launch(channel=channel)
                ctx = browser.new_context(viewport={"width": 390, "height": 844})
                ctx.set_default_timeout(10000)
                wire = _make_wire(ctx, base)
                try:
                    with serve(binary, port, db, env):
                        srep["counts"] = presentation.run_worker(
                            browser, base, db, wire, capture_speech, srep, pres_rules, topic_names
                        )
                finally:
                    ctx.close()
                    browser.close()
            return srep
        except Exception as err:
            err._sentinel_stage = srep["stage"]
            raise

    def stagger(delay, fn):
        if delay:
            time.sleep(delay)
        return fn()

    with ThreadPoolExecutor(max_workers=5) as pool:
        f_pres1 = pool.submit(stagger, 0.0, lambda: run_presentation_worker(1, pres1_port, pres_slices[1]))
        f_pres2 = pool.submit(stagger, 0.5, lambda: run_presentation_worker(2, pres2_port, pres_slices[2]))
        f_pres0 = pool.submit(stagger, 1.0, run_presentation_primary)
        f_rec = pool.submit(stagger, 1.5, run_recovery_shard)
        f_routes = pool.submit(stagger, 2.0, run_routes_shard)
        f_core = pool.submit(run_core_shard)
        try:
            pres0_res = f_pres0.result()
            pres1_res = f_pres1.result()
            pres2_res = f_pres2.result()
            rec_res = f_rec.result()
            routes_res = f_routes.result()
            core_res = f_core.result()
        except Exception as err:
            stage = getattr(err, "_sentinel_stage", "")
            if stage:
                report["stage"] = stage
            raise
    cur, count, s0, sp0, p0 = pres0_res["meta"]
    s1, sp1, p1 = pres1_res["counts"]
    s2, sp2, p2 = pres2_res["counts"]
    sections, spoken, pictures = s0 + s1 + s2, sp0 + sp1 + sp2, p0 + p1 + p2
    report["stage"] = presentation.STAGES[1]
    require((sections, spoken, pictures) == (155, 306, 96), "incomplete presentation sweep")
    report["browser"] = core_res["browser"]
    report["curriculum"] = dict(topics=len(cur), sections=sum(len(l["kps"]) for l in cur.values()),
                                comparisons=count, presented=sections, utterances=spoken, pictures=pictures,
                                lantern_replay=True)
    report["live"].extend(core_res["head"] + routes_res["live"] + rec_res["live"] + pres0_res["live"] + core_res["tail"])


def verify_working_save(result, current, concept, question, seq, boxes):
    reason = "working boxes " + ("edit" if boxes else "clear")
    require(result.get("saved") is True and not result.get("stale"), reason + ": write refused")
    for from_where, packet in (("response", result), ("resume", current)):
        state = packet.get("state") or {}
        where = f"{reason} {from_where}"
        require(state.get("concept_id") == concept and state.get("client_seq") == seq
                and type(seq) is int and seq > 0, where + ": wrong lesson or revision")
        require((state.get("pending_question") or {}).get("question") == question, where + ": item changed")
        require(state.get("draft") == "12", where + ": partial answer missing")
        require((state.get("visual_draft") or {}).get("scratch_boxes", {}) == boxes, where + ": lost work")


def working_boxes(p, wire, tok, base, saved, done):
    from playwright.sync_api import expect
    concept = "arith.div.long"
    endpoint = "study/lesson-state"
    item = wire(f"lessons/{concept}/practice?count=6&kp_ordinal=1", tok)["questions"][0]
    seq = wire(endpoint, tok).get("client_seq", 0)
    wire(endpoint, tok, dict(client_seq=seq+1, concept_id=concept, pending_question=item))
    sent = []
    p.on("request", lambda r: sent.append(True) if r.url == base+"/api/study/answer" else None)
    p.goto(base + "/learn?concept=" + concept)
    hundreds = p.get_by_label("Hundreds quotient chunk", exact=True)
    tens = p.get_by_label("Tens quotient chunk", exact=True)
    draft = p.get_by_label("Your answer", exact=True)

    def save_and_check(edit, boxes):
        # A 200 alone can mean saved:false. Verify the real browser POST,
        # its acknowledgment and the active bookmark from a separate read.
        def matches(r):
            if r.url != base+"/api/"+endpoint or r.request.method != "POST":
                return False
            body = r.request.post_data_json
            return body.get("concept_id") == concept and body.get("draft") == "12"

        with p.expect_response(matches) as reply:
            edit()
        response = reply.value
        require(response.status == 200, f"working boxes: HTTP {response.status}")
        body = response.request.post_data_json
        require((body.get("visual_draft") or {}).get("scratch_boxes", {}) == boxes, "working boxes: POST differs")
        verify_working_save(response.json(), wire(endpoint, tok), concept, item["question"], body.get("client_seq"), boxes)

    hundreds.fill("100")
    tens.fill("20")
    save_and_check(lambda: draft.fill("12"), {"h": "100", "t": "20"})
    p.reload()
    expect(hundreds).to_have_value("100")
    expect(tens).to_have_value("20")
    expect(draft).to_have_value("12")
    save_and_check(p.get_by_role("button", name="Clear scratch", exact=True).click, {})
    p.reload()
    expect(hundreds).to_have_value("")
    expect(tens).to_have_value("")
    expect(draft).to_have_value("12")
    require(not sent and not saved(concept), "scratch boxes counted as an answer")
    done.append("ungraded working boxes")


def scratch_while_opening(p, base, done):
    # Hold the first actual read. A wait for an enabled textarea would hide
    # the interval between pressing Scratch work and receiving saved notes.
    path = base + "/api/study/scratch"
    blocked = []
    toggle = p.get_by_role("button", name="Scratch work", exact=True)
    notes = p.get_by_label("My working space", exact=True)
    line = "5100 + 5000 = 10100"

    def hold_read(route):
        if "text" not in route.request.post_data_json and not blocked:
            blocked.append(route)
        else:
            route.continue_()

    p.route(path, hold_read)
    try:
        toggle.click()
        p.keyboard.type(line)
        require(len(blocked) == 1 and notes.input_value() == line, "lost first scratch input")
    finally:
        if blocked:
            blocked[0].continue_()
        p.unroute(path, hold_read)
    p.get_by_text("Scratch work saved", exact=True).wait_for()
    require(notes.input_value() == line, "saved scratch displaced new work")
    toggle.click()
    done.append("scratch while opening")


def reload_before_notification(page, field, read_state):
    """Leave while the last MathLive notification is still pending."""
    from playwright.sync_api import expect

    def leave(expected, plain, previous):
        expect(field).to_have_js_property("value", expected)
        routes.require_held_input(field)
        page.reload()
        expect(field).to_have_js_property("value", expected)
        for _ in range(80):
            state = read_state()
            if state.get("client_seq", 0) > previous and (state.get("draft") or "") == plain:
                require(state["pending_question"]["question"] == question, "saved another strip")
                return state["client_seq"]
            page.wait_for_timeout(100)
        raise ValueError("visible fraction edit or intentional clear failed to reach the bookmark")

    initial = read_state()
    question = initial["pending_question"]["question"]
    routes.hold_editor_notification(page)
    field.click()
    page.keyboard.type("9/")
    edited = leave(r"\frac{9}{\placeholder{}}", "(9)/(())", initial["client_seq"])
    routes.hold_editor_notification(page)
    field.focus()
    page.keyboard.press("Control+a")
    page.keyboard.press("Backspace")
    leave("", "", edited)


def resume_strip(p, field):
    from playwright.sync_api import expect
    p.reload()
    expect(field).to_have_js_property("value", r"\frac{4}{\placeholder{}}")
    routes.hold_editor_notification(p)
    field.focus()
    p.keyboard.type("12")
    expect(field).to_have_js_property("value", r"\frac{4}{12}")
    routes.require_held_input(field)
    sliders = p.locator("input[type=range]")
    # Move straight into the strip while MathLive's host notification is
    # unavailable. The first adjustment must use the visible denominator.
    sliders.first.focus()
    p.keyboard.press("ArrowRight")
    expect(sliders.first).to_have_value("13")
    expect(field).to_have_js_property("value", "4/13")
    p.reload()  # remove the held-notification fixture
    expect(sliders.first).to_have_value("13")
    expect(sliders.nth(1)).to_have_value("4")
    # A second real tap at the original point must still hit + after 9
    # becomes 10. Re-finding a button by name here would mask a layout jump.
    for index, name in enumerate(("More equal parts", "More shaded parts")):
        slider = sliders.nth(index)
        slider.focus()
        p.keyboard.press("Home")
        for _ in range(8 + index):
            p.keyboard.press("ArrowRight")
        expect(slider).to_have_value("9")
        plus = p.get_by_role("button", name=name, exact=True)
        original = routes.target_center(plus)
        for value in ("10", "11"):
            routes.click_original_target(plus, original, name)
            expect(slider).to_have_value(value)
    expect(field).to_have_js_property("value", "11/11")
    # A child can finish splitting the whole before shading any pieces.
    # Preserve that decision without supplying a numerator or grading it.
    sliders.nth(1).focus()
    p.keyboard.press("Home")
    expect(field).to_have_js_property("value", "")
    p.reload()
    expect(sliders.first).to_have_value("11")
    expect(sliders.nth(1)).to_have_value("0")
    expect(field).to_have_js_property("value", "")
    expect(p.get_by_role("button", name="Check", exact=True)).to_be_disabled()


def restored_help(p, field, miss):
    from playwright.sync_api import expect
    guide = p.locator("summary").filter(has_text=re.compile(r"^Steps \(\d+\)$"))
    expect(guide).to_have_count(1)
    guide.click()
    steps = guide.locator("..").locator("ol")
    expect(steps).to_be_visible()
    before = steps.all_inner_texts()
    require(before and before[0].strip(), "empty steps")
    p.reload()
    expect(field).to_have_js_property("value", "2")
    expect(guide).to_have_count(1)
    expect(steps).to_be_visible()
    require(steps.all_inner_texts() == before, "guide changed on reload")
    expect(miss).to_contain_text("9/15")
    expect(miss.get_by_test_id("show-worked-answer")).to_have_attribute("aria-expanded", "false")
    expect(miss.get_by_text("Answer:", exact=True)).to_have_count(0)
    expect(miss).not_to_be_focused()
    expect(field).to_be_in_viewport(ratio=1)


def widget(p, wire, tok, uid, owner, base, saved, done):
    from playwright.sync_api import expect
    # Selection order is randomized even with a fixed batch seed. Find a real
    # strip whose requested denominator excludes our deliberate 9/15 miss.
    item = None
    for seed in range(101, 111):
        batch = wire(f"lessons/{CID}/practice?count=6&seed={seed}&kp_ordinal=1", tok)
        item = next((q for q in batch["questions"] if q["question"].startswith("A strip")
                     and "denominator 15." not in q["question"] and r"\frac{3}{5}" not in q["question"]), None)
        if item:
            break
    require(item, "no suitable live fraction strip")
    wire("study/lesson-state", tok, dict(client_seq=1, concept_id=CID, pending_question=item))
    p.goto(base+"/learn?concept="+CID)
    field = p.locator("math-field")
    check = p.get_by_role("button", name="Check", exact=True)
    sends = []
    p.on("request", lambda r: sends.append(r.post_data_json) if r.url == base+"/api/study/answer" else None)
    reload_before_notification(p, field, lambda: wire("study/lesson-state?concept="+CID, tok)["state"])
    require(not sends and not saved(), "early reload scored a pending edit")
    done.append("edit before reload")
    scratch_while_opening(p, base, done)
    require(not sends and not saved(), "scratch was scored")
    # A blank numerator and a missing denominator both receive neutral
    # guidance. Check the first digit independently, with no focus wait.
    field.click()
    p.keyboard.type("4/")
    entered = field.evaluate("el => el.getValue('plain-text')")
    require(re.sub(r"[\s()]", "", entered) == "4/" and not sends and not saved(),
            "first edit lost between scratch and fraction field")
    check.click()
    p.get_by_text(re.compile("Write the full fraction with denominator")).wait_for()
    require(not sends and not saved(), "incomplete answer was scored")
    resume_strip(p, field)
    require(not sends and not saved(), "reopened fraction or strip changes were scored")
    done.append("real placeholder")
    sliders = p.locator("input[type=range]")
    for i, n in enumerate([14, 9]):
        sliders.nth(i).focus()
        p.keyboard.press("Home")
        for _ in range(n):
            p.keyboard.press("ArrowRight")
    for reload in (False, True):
        if reload:
            p.reload()
        expect(sliders.nth(0)).to_have_value("15")
        expect(sliders.nth(1)).to_have_value("9")
        expect(field).to_have_js_property("value", "9/15")
        p.get_by_text("Your strip: 9/15", exact=True).wait_for()
        if not reload:
            for _ in range(30):
                bookmark = wire("study/lesson-state?concept="+CID, tok)["state"]
                if bookmark.get("draft") == "9/15":
                    break
                p.wait_for_timeout(100)
            require(bookmark.get("draft") == "9/15", "unsaved draft")
    home = wire("next", tok)["family"]
    require(home.get("resume") == "study" and home.get("href") == "/learn?concept="+CID,
            "Home failed to resume the saved strip")
    require(bookmark["pending_question"]["question"] == item["question"] and not sends and not saved(),
            "question changed or draft earned credit")
    done.append("rapid strip draft")
    displayed = field.evaluate("e=>e.value")
    with p.expect_response(base+"/api/study/answer") as reply:
        check.click()
    require(reply.value.status == 200 and reply.value.json()["correct"] is False, "wrong verdict")
    miss = p.locator('[data-feedback-card="miss"]')
    expect(miss).to_contain_text("9/15")
    expect(miss.locator("[data-diagnosis]")).to_be_visible()
    reveal = miss.get_by_test_id("show-worked-answer")
    expect(reveal).to_have_attribute("aria-expanded", "false")
    expect(miss.get_by_text("Answer:", exact=True)).to_have_count(0)
    expect(miss).to_be_in_viewport(ratio=0.5)
    require(p.evaluate("document.documentElement.scrollWidth <= innerWidth + 1"), "horizontal overflow")
    # Reading the correction comes first. Keyboard-only learners must be
    # able to reach the next real field and type on the very first key.
    expect(miss).to_be_focused()
    p.keyboard.press("Tab")
    jump = p.get_by_role("button", name="Go to the next answer", exact=True)
    expect(jump).to_be_focused()
    p.keyboard.press("Enter")
    p.keyboard.press("2")
    expect(field).to_be_focused()
    require(field.evaluate("e=>e.getValue('plain-text')") == "2", "lost first key after correction")
    # The learner reached a fresh retry without opening the solution.
    # Asking for it later must leave that edit and the one attempt intact.
    reveal.focus()
    p.keyboard.press("Enter")
    expect(reveal).to_have_attribute("aria-expanded", "true")
    expect(miss.get_by_text("Answer:", exact=True)).to_be_visible()
    expect(field).to_have_js_property("value", "2")
    done.append("mobile miss")
    restored_help(p, field, miss)
    done.append("restored section help")
    require(len(sends) == 1 and sends[0]["question"] == item["question"], "submission count or prompt changed")
    verify_answer(displayed, sends[0]["answer"], saved())
    done.append("saved answer")
    sky = next(s for s in wire("grade4/sky", tok)["stars"] if s["concept_id"] == CID)
    ready = wire("lessons/"+CID+"/readiness", tok)
    report = wire("admin/lantern/evidence", owner, dict(student_id=uid))
    topic = next(t for t in report["topics"] if t["concept_id"] == CID)
    require(sky["tier"] == "charted" and ready["independent_mastered"] is False
            and topic["practice"] == 1 and topic["practice_correct"] == 0 and topic["independent"] == 0,
            "Sky, readiness and parent practice disagree")


def plot_fraction(p, wire, tok, base, saved, done):
    from playwright.sync_api import expect
    # Unlike an equivalence exercise this prompt can take whole numbers too.
    # A unary minus in front of an empty numerator is a draft, not an attempt.
    concept = "stat.data.line_plot"
    batch = wire(f"lessons/{concept}/practice?count=6&seed=21&kp_ordinal=3", tok)
    item = next(q for q in batch["questions"] if q["question"].startswith("Line plot"))
    seq = wire("study/lesson-state", tok).get("client_seq", 0)
    wire("study/lesson-state", tok, dict(client_seq=seq+1, concept_id=concept, kp_index=2, pending_question=item))
    require(wire("study/lesson-state", tok)["state"]["pending_question"]["question"] == item["question"],
            "failed to stage the line plot")
    p.goto(base + "/learn?concept=" + concept)
    sends = []
    p.on("request", lambda r: sends.append(r.post_data_json) if r.url == base+"/api/study/answer" else None)
    field = p.locator("math-field")
    # MathLive can draw a caret one frame before keyboard events target it.
    def focus_editor():
        field.click()
        expect(field).to_be_focused()

    focus_editor()
    p.keyboard.type("-/")
    p.keyboard.press("ArrowDown")
    p.keyboard.type("8")
    draft = field.evaluate("e=>e.value")
    require("placeholder" in draft and "8" in draft and "-" in draft, "incomplete fraction not entered")
    check = p.get_by_role("button", name="Check", exact=True)
    check.click()
    expect(p.get_by_text("Finish the fraction.")).to_be_visible()
    require(not sends and not saved(concept), "unfinished plot fraction was scored")
    require(field.evaluate("e=>e.value") == draft, "unfinished plot fraction was lost")
    focus_editor()
    p.keyboard.press("Control+a")
    p.keyboard.type("999/8")
    require(field.evaluate("e=>e.getValue('plain-text')") in ("(999)/(8)", "999/8"),
            "editor did not receive the complete fraction")
    with p.expect_response(base+"/api/study/answer") as reply:
        check.click()
    require(reply.value.status == 200 and reply.value.json()["correct"] is False and len(sends)==1
            and sends[0]["question"] == item["question"] and saved(concept) == [("999/8", 0, "practice")],
            "complete plot miss did not grade once on the original item")
    done.append("unfinished plot fraction")
    spoken_example(p, done)


def capture_speech(p):
    # Inspect the production utterance, not the installed voice or Narrator.
    # Suppress audio, supply a local voice and explicitly opt in to Read aloud.
    p.evaluate("""() => {
        localStorage.setItem('mathua_nightfall_read_aloud', '1')
        window.dispatchEvent(new Event('nightfall-read-aloud'))
        window.qaSpeech = []
        window.SpeechSynthesisUtterance = class { constructor(text) { this.text = text } }
        Object.defineProperty(window, 'speechSynthesis', {configurable:true, value:{
            cancel() {}, getVoices: () => [{lang:'en-US', localService:true}],
            speak(u) { window.qaSpeech.push(u.text); u.onend?.() }
        }})
    }""")


def read_aloud_preference(browser, base, password, done):
    # Verify true default OFF (absent from display and tab order), parent opt-in
    # persistence across reload, immediate stop of active speech on Off and
    # independence from chime, Quiet mode and accessible labels.
    from playwright.sync_api import expect
    with browser.new_context(viewport={"width": 390, "height": 844}) as session:
        session.set_default_timeout(12000)
        learner = session.new_page()
        learner.goto(base + "/onboard")
        learner.get_by_role("button", name="Begin", exact=True).click()
        learner.get_by_role("button", name="Check answer", exact=True).wait_for()
        read_btns = learner.get_by_role("button", name=re.compile(r"^(Read aloud|Stop reading)$"))
        require(read_btns.count() == 0, "Read aloud appeared by default on Starting Check")
        tab_labels = learner.evaluate("""() => {
            const sel = 'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'
            return Array.from(document.querySelectorAll(sel))
                .filter(el => el.getClientRects().length > 0)
                .map(el => (el.textContent || el.getAttribute('aria-label') || '').trim())
        }""")
        require(not any(re.search(r"read aloud|stop reading", t, re.I) for t in tab_labels),
                "Read aloud remained in default tab order")
        require(learner.evaluate("localStorage.getItem('mathua_nightfall_read_aloud') === null"),
                "default profile pre-enabled Read aloud")
        quiet_btn = learner.get_by_role("button", name="Quiet mode", exact=True)
        expect(quiet_btn).to_have_attribute("aria-pressed", "false")

        parent = session.new_page()

        def open_parent():
            parent.goto(base + "/family")
            parent.locator("[name=username]").fill("localparent")
            parent.locator("[name=password]").fill(password)
            parent.get_by_role("button", name="Open parent access", exact=True).click()
            prefs = parent.get_by_role("region", name="Study preferences")
            prefs.wait_for()
            return prefs

        prefs = open_parent()
        group = prefs.get_by_role("group", name="Read aloud")
        off_btn = group.get_by_role("button", name="Off", exact=True)
        on_btn = group.get_by_role("button", name="On", exact=True)
        chime_btn = prefs.get_by_role("group", name="Correct-answer sound").get_by_role("button", name="Warm Lantern Chime", exact=True)
        expect(off_btn).to_have_attribute("aria-pressed", "true")
        expect(on_btn).to_have_attribute("aria-pressed", "false")
        expect(chime_btn).to_have_attribute("aria-pressed", "true")

        # Install non-auto-ending speech mock on learner before enabling so
        # active speech stays open until Off cancels it.
        learner.evaluate("""() => {
            window.qaSpeech = []
            window.qaSpeechCancelled = 0
            window.SpeechSynthesisUtterance = class { constructor(text) { this.text = text } }
            Object.defineProperty(window, 'speechSynthesis', {configurable:true, value:{
                cancel() { window.qaSpeechCancelled += 1 },
                getVoices: () => [{lang:'en-US', localService:true}],
                speak(u) { window.qaSpeech.push(u.text) }
            }})
        }""")

        on_btn.click()
        expect(on_btn).to_have_attribute("aria-pressed", "true")
        expect(chime_btn).to_have_attribute("aria-pressed", "true")
        require(parent.evaluate("localStorage.getItem('mathua_nightfall_read_aloud') === '1'"),
                "Read aloud opt-in did not persist")

        expect(learner.get_by_role("button", name="Read aloud", exact=True)).to_be_visible()
        learner.get_by_role("button", name="Read aloud", exact=True).click()
        expect(learner.get_by_role("button", name="Stop reading", exact=True)).to_be_visible()
        require(len(learner.evaluate("window.qaSpeech")) == 1, "opted-in Read aloud did not speak")
        cancelled_before = learner.evaluate("window.qaSpeechCancelled")

        # Reload parent view to verify persistence, then turn Read aloud back Off.
        prefs = open_parent()
        group = prefs.get_by_role("group", name="Read aloud")
        expect(group.get_by_role("button", name="On", exact=True)).to_have_attribute("aria-pressed", "true")
        group.get_by_role("button", name="Off", exact=True).click()
        expect(group.get_by_role("button", name="Off", exact=True)).to_have_attribute("aria-pressed", "true")
        expect(prefs.get_by_role("group", name="Correct-answer sound").get_by_role("button", name="Warm Lantern Chime", exact=True)).to_have_attribute("aria-pressed", "true")

        expect(read_btns).to_have_count(0)
        require(learner.evaluate("window.qaSpeechCancelled") > cancelled_before,
                "turning Read aloud off did not cancel active speech")
        expect(quiet_btn).to_have_attribute("aria-pressed", "false")
        require(learner.evaluate("localStorage.getItem('mathua_nightfall_read_aloud') === null"),
                "turning Read aloud off left preference enabled")
        learner.reload()
        learner.get_by_role("button", name="Check answer", exact=True).wait_for()
        require(read_btns.count() == 0, "Read aloud reappeared after reload when off")
        done.append("read aloud default and opt-in")


def spoken_example(p, done):
    capture_speech(p)
    p.get_by_role("button", name=re.compile("^Show why")).first.click()
    example = p.locator("details[open]").filter(has_text="total lengths").first
    example.get_by_role("button", name="Read aloud", exact=True).click()
    texts = p.evaluate("window.qaSpeech")
    require(len(texts) == 1 and "times times" not in texts[0] and
            not re.search(r"[\\{}$*]", texts[0]) and "3 and 1 half" in texts[0],
            "line plot speech leaked markup or lost the mixed-number total")
    done.append("spoken worked example")


def section_history(p, wire, tok, base, saved, done):
    # A wrong first fraction followed by two right answers moves to a new
    # section. A same-section reload cannot establish this handoff.
    from playwright.sync_api import expect
    concept = "frac.mixed.convert"
    sends = []
    p.on("request", lambda r: sends.append(r.post_data_json["question"])
         if r.url == base + "/api/study/answer" else None)
    p.goto(base + "/learn?concept=" + concept)
    p.get_by_role("button", name=re.compile("^Try it|^Next")).first.click()

    def pending(count):
        for _ in range(60):
            s = wire("study/lesson-state?concept=" + concept, tok).get("state") or {}
            if s.get("answered", 0) == count and s.get("pending_question"):
                return s
            p.wait_for_timeout(100)
        raise ValueError(f"no saved conversion after {count} attempts")

    field = p.locator("math-field:visible").last
    check = p.get_by_role("button", name="Check", exact=True)
    miss = p.locator('[data-feedback-card="miss"]')
    rows = []
    for i in range(3):
        state = pending(i)
        question = state["pending_question"]["question"]
        require(state.get("kp_index", 0) == 0 and "improper fraction" in question,
                "wrong conversion direction")
        w, n, d = map(int, re.findall(r"\d+", question))
        answer = f"{w + n if i == 0 else w * d + n}/{d}"
        field.click()
        p.keyboard.type(answer)
        with p.expect_response(base + "/api/study/answer") as graded:
            check.click()
        require(graded.value.status == 200 and graded.value.json()["correct"] is (i > 0)
                and sends[-1] == question, "conversion grade or question changed")
        rows.append((answer, int(i > 0), "practice"))
    before = pending(3)
    expect(miss).to_be_visible()
    correction = miss.inner_text()
    require(before.get("kp_index") == 1 and before.get("correct") == 2 and rows[0][0] in correction,
            "expected one correction before the second section")
    p.reload()
    expect(check).to_be_visible()
    expect(miss).to_have_count(1)
    expect(miss).to_be_visible()
    after = pending(3)
    require(miss.inner_text() == correction and before["pending_question"] == after["pending_question"]
            and after.get("kp_index") == 1 and after.get("correct") == 2 and len(sends) == 3
            and sorted(saved(concept)) == sorted(rows), "section restart lost feedback or changed evidence")
    done.append("section correction")


def mixed_picture(p, wire, tok, base, saved, done):
    # Check the first visible model, not the union of all numbers on a page.
    # A resumed first section and a fresh introduction use different shells.
    from playwright.sync_api import expect
    concept = "frac.mixed.sub"
    endpoint = "study/lesson-state"
    sent = []
    p.on("request", lambda r: sent.append(r.url) if r.url == base+"/api/study/answer" else None)
    p.goto(base + "/learn?concept=" + concept)
    prompt = p.get_by_test_id("think-before-reveal")
    expect(prompt).to_contain_text("4 5/6")
    expect(p.locator('[id^="think-reveal-"] [role=img]')).not_to_be_visible()
    prompt.get_by_role("button", name=re.compile("^Show why")).click()
    for fresh, index in [(True, 0), (False, 0), (False, 1)]:
        if not fresh:
            item = wire(f"lessons/{concept}/practice?count=3&kp_ordinal={index+1}", tok)["questions"][0]
            seq = wire(endpoint, tok).get("client_seq", 0)
            wire(endpoint, tok, dict(client_seq=seq+1, concept_id=concept, kp_index=index, pending_question=item))
            p.reload()
            expect(prompt).to_contain_text("5 2/8" if index else "4 5/6")
            show = prompt.get_by_role("button", name=re.compile("^Show why"))
            if show.is_visible():
                show.click()
        example = p.locator('[id^="think-reveal-"]' if fresh else 'details[open]').filter(has_text="sixths" if not index else "eighths").first
        label = "5 2/8 \u2212 1 5/8 = 3 5/8" if index else "4 5/6 \u2212 1 2/6 = 3 3/6"
        first = example.get_by_role("img").first
        expect(first).to_be_visible()
        require((first.get_attribute("aria-label") or "").startswith(label), "first diagram contradicts mixed subtraction")
        expect(first.locator("[data-part]")).to_have_count(16 if index else 6)
        expect(first.locator('[data-part="removed"]')).to_have_count(5 if index else 2)
        if not index:
            expect(example.get_by_role("img")).to_have_count(1)
        capture_speech(p)
        example.get_by_role("button", name="Read aloud", exact=True).click()
        speech = p.evaluate("window.qaSpeech")
        require(len(speech)==1 and ("5 and 2 eighths" if index else "4 and 5 sixths") in speech[0],
                "the spoken example did not address this prediction")
    require(not sent and not saved(concept), "opening a model created credit")
    done.append("prediction and picture")


def export_check(ctx, base, password, done, folder):
    from playwright.sync_api import expect
    p = ctx.new_page()
    p.goto(base+"/family")
    p.locator("[name=username]").fill("localparent")
    p.locator("[name=password]").fill(password)
    def button(name):
        return p.get_by_role("button", name=name, exact=True)
    button("Open parent access").click()
    button("Open learning report").click()
    button("Show supporting work").click()
    expected = "Equivalent fractions (0 of 1 right in practice)"
    expect(p.locator("body")).to_contain_text(expected)
    section = p.locator("[data-work] details[data-report-block]")
    lines = section.locator("p[data-report-text]")
    count = lines.count()
    topic_lines = lines.all_text_contents()
    require(count > 0 and not section.evaluate("el=>el.open"), "missing collapsed topic control")
    p.emulate_media(media="print")
    try:
        rendered = lines.evaluate_all("""els => els.filter(el => {
            const r = el.getBoundingClientRect()
            return r.height > 0 && r.width > 0 && el.checkVisibility({contentVisibilityAuto:true})
        }).length""")
        require(rendered == count, f"paper omitted unchecked topics ({rendered}/{count})")
    finally:
        p.emulate_media(media="screen")
    require(not section.evaluate("el=>el.open"), "printing changed the on-screen topic list")
    done.append("paper topic parity")
    with p.expect_download() as download:
        button("Download report").click()
    path = folder / "report.html"
    download.value.save_as(path)
    q = ctx.new_page()
    q.goto(path.as_uri())
    expect(q.locator("body")).to_contain_text(expected)
    html = q.locator("body").inner_text()
    require(all(line in html for line in topic_lines) and len(topic_lines) == count,
            "download omitted unchecked topics")
    done.append("parent and HTML")
    profile_handoff(ctx.browser, base, password, done)


def late_guest_handoff(browser, base, password, uid, db):
    # Let the real server create a guest. Hold only delivery of that successful
    # reply while the parent restores a saved learner from another tab.
    with closing(sqlite3.connect(db.as_uri()+"?mode=ro", uri=True)) as c:
        before = c.execute("SELECT count(*) FROM attempts").fetchone()
    with browser.new_context() as session:
        session.set_default_timeout(9000)
        starter, parent = session.new_page(), session.new_page()
        parent.goto(base + "/family")
        delayed = []
        startup = base + "/api/auth/guest"
        starter.route(startup, lambda route: delayed.append(route))
        with starter.expect_request(startup):
            starter.goto(base + "/learn", wait_until="domcontentloaded")
        # The request event precedes dispatch to the route handler.
        deadline = time.monotonic() + 3
        while not delayed and time.monotonic() < deadline:
            starter.wait_for_timeout(20)
        require(len(delayed) == 1, "missing or duplicate guest start")
        route = delayed[0]
        original = route.fetch()
        require(original.status == 200 and original.json()["student_id"] != uid, "startup needs a new learner")
        parent.bring_to_front()
        parent.reload()
        parent.locator("[name=username]").fill("localparent")
        parent.locator("[name=password]").fill(password)
        parent.get_by_role("button", name="Open parent access", exact=True).click()
        parent.get_by_role("button", name="Lock", exact=True).wait_for()
        picker = parent.get_by_test_id("family-learner-picker")
        if not picker.count():
            parent.get_by_role("button", name="Saved learner profiles", exact=True).click()
        code = hashlib.sha256(("nightfall-profile-tag:" + uid).encode()).hexdigest()[:4].upper()
        row = picker.locator("li").filter(has_text="Profile " + code)
        with parent.expect_response(base + "/api/admin/family/recover") as restored:
            row.get_by_role("button", name="Restore on this browser", exact=True).click()
        parent.get_by_text("Learner profile restored on this browser.", exact=False).first.wait_for()
        require(restored.value.status == 200 and restored.value.json()["student_id"] == uid,
                "parent did not recover selected profile")
        token = restored.value.json()["token"]

        def bound():
            return parent.evaluate("""([id,t])=>localStorage.mathua_guest_id===id &&
                                     localStorage.mathua_guest_token===t && !localStorage.mathua_token""",
                                   [uid, token])

        require(bound(), "missing recovered learner")
        with starter.expect_response(lambda r: r.url.split("?")[0] == base + "/api/next") as next_task:
            route.fulfill(response=original)
        res = next_task.value
        require(res.status == 200 and res.request.header_value("authorization") == "Bearer " + token
                and bound() and len(delayed) == 1, "late guest reply displaced selected learner")
        parent.get_by_role("button", name="Lock", exact=True).click()
        parent.get_by_role("button", name="Open parent access", exact=True).wait_for()
        parent.reload()
        parent.get_by_role("link", name="Back to learning", exact=True).wait_for()
        require(bound(), "reloading parent view lost the selected learner")
        with closing(sqlite3.connect(db.as_uri()+"?mode=ro", uri=True)) as c:
            require(c.execute("SELECT count(*) FROM attempts").fetchone() == before, "restore changed attempts")


def profile_handoff(browser, base, password, done):
    # Viewing a report, locking it or reloading it must not change learners.
    ctx = browser.new_context(viewport={"width": 375, "height": 812})
    try:
        p = ctx.new_page()
        p.set_default_timeout(10000)

        def unlinked(stage):
            exits = p.locator('a[href="/learn"], a[href="/sky"]').all_inner_texts()
            require(exits == ["Start a new learner profile"],
                    f"{stage}: an unlinked exit can silently create a new guest")
            require(not p.evaluate("localStorage.mathua_guest_id"), f"{stage}: linked a learner")

        def sign_in():
            p.locator("[name=username]").fill("localparent")
            p.locator("[name=password]").fill(password)
            p.get_by_role("button", name="Open parent access", exact=True).click()
            p.get_by_role("button", name="Restore this learner on this browser", exact=True).wait_for()

        p.goto(base + "/family")
        sign_in()
        unlinked("viewing a saved profile")
        p.get_by_role("button", name="Lock", exact=True).click()
        p.get_by_role("button", name="Open parent access", exact=True).wait_for()
        require(not p.get_by_test_id("family-selected-profile").count(), "profile still visible after lock")
        unlinked("locked")
        p.reload()
        p.get_by_role("link", name="Start a new learner profile", exact=True).wait_for()
        unlinked("reloaded")
        sign_in()
        p.get_by_role("button", name="Restore this learner on this browser", exact=True).click()
        p.get_by_role("link", name="Back to learning", exact=True).wait_for()
        linked = p.evaluate("localStorage.mathua_guest_id")
        require(linked and not p.evaluate("localStorage.mathua_token"), "learner restore failed")
        p.get_by_role("button", name="Lock", exact=True).click()
        p.get_by_role("button", name="Open parent access", exact=True).wait_for()
        p.get_by_role("link", name="Back to learning", exact=True).click()
        p.wait_for_url("**/learn*")
        require(p.evaluate("localStorage.mathua_guest_id") == linked, "locked exit changed a linked learner")
        done.append("parent profile handoff")
    finally:
        ctx.close()


def failure_details(err):
    """Identify the runner operation without recording page data or Playwright logs."""
    details = {"error": type(err).__name__}
    trace = err.__traceback__
    while trace:
        code = trace.tb_frame.f_code
        path = Path(code.co_filename)
        if path.parent == HERE:
            if code.co_name != "require" or "location" not in details:
                details["location"] = f"{path.name}:{code.co_name}:{trace.tb_lineno}"
            # Keep named control failures. Never echo exceptions raised by a dependency.
            if type(err) is ValueError and not trace.tb_next:
                details["error"] = str(err)
        trace = trace.tb_next
    if "content security policy" in str(err).lower():
        details["failure_kind"] = "browser policy"
    return details


def read_receipt(path, info, expected):
    """Accept only the complete journey for this exact clean checkout and runner."""
    try:
        r = json.loads(path.read_text(encoding="utf8"))
        require(r["status"] == "PASS" and r["stage"] == "complete", "journey incomplete")
        require(not {"error", "location", "failure_kind"}.intersection(r), "journey contains a failure")
        require(info["dirty"] is False and info["commit"] and info["tree"] and
                r["git"] == info and r["git"]["dirty"] is False, "candidate mismatch")
        require(r["runner_sha256"] == fingerprint(),
                "runner changed")
        require(r["groups"] == {p: ["TestGrade4"+n for n in names] for p, names in GROUPS.items()}
                and sorted(r["maintenance"]) == sorted(expected), "missing checks")
        channel, version = r["browser"]
        require(channel in ("msedge", "chrome", "chromium") and isinstance(version, str)
                and version and r["live"] == LIVE, "missing browser evidence")
        verify_curriculum(r["curriculum"])
        frontend.verify_counts(r["frontend"])
        require(type(r["forms"]) is int and r["forms"] == 2760, "missing answer form evidence")
        scan = r["lesson_scan"]
        require(all(type(scan[k]) is int and scan[k] > 0 for k in ("default_choices", "guided_choices")),
                "missing wrong-choice checks")
        require(all(type(scan[k]) is int and scan[k] > 0 for k in ("default_neighbors", "guided_neighbors")),
                "missing neighboring-answer checks")
        require(type(r["replay_seed"]) is int and 1 <= r["replay_seed"] <= 1_000_000_000
                and type(scan["replay_pairs"]) is int and scan["replay_pairs"] == r["forms"] and scan["replay_pairs"]*25 == scan["draws"]
                and re.fullmatch(r"[0-9a-f]{64}", scan["replay_digest"]), "bad replay record")
        require(all(type(scan[k]) is int for k in ("active", "visited", "draws"))
                and scan["visited"] == scan["active"] == 74 and scan["draws"] >= 69000
                and scan["outside_worked_guards"] == [], "invalid scan")
        return r
    except (OSError, ValueError, KeyError, TypeError) as err:
        return {"status": "HOLD", "reason": str(err) if type(err) is ValueError else "absent or invalid receipt"}


def run(root, channel, reports, env, git_info, catalog=None, validate=None):
    reports.mkdir(exist_ok=True, parents=True)
    dest = reports / "journey-latest.json"
    receipt = dict(status="HOLD", groups={}, live=[], stage="preflight",
                   scope="Synthetic Grade 4 software checks only", started=dt.datetime.now(dt.timezone.utc).isoformat())

    def save():
        with tempfile.NamedTemporaryFile(mode="w", dir=reports, delete=False, encoding="utf8") as f:
            json.dump(receipt, f, indent=2)
            f.write("\n")
        os.replace(f.name, dest)

    save()
    try:
        info = git_info(root)
        receipt["git"] = info
        require(info["tree"] and info["commit"] and not info["dirty"], "need a clean candidate")
        require(root.resolve() == ROOT, "runner and candidate must share a checkout")
        check_manifest(catalog, validate)
        receipt["runner_sha256"] = fingerprint()
        for key in ("DATABASE_URL", "JWT_SECRET", "JWT_SECRET_FILE", "MATHUA_DATA_DIR", "NEXT_PUBLIC_API_URL",
                    "VIRTUAL_CLASSROOM_OUT", "MATHUA_GRADE4_BROWSER", "MATHUA_LOADTEST", "NEXT_PUBLIC_API_BASE",
                    "NEXT_PUBLIC_API_BASE_URL", "NIGHTFALL_SENTINEL_FORMS", "SW_VERSION", "NODE_ENV",
                    "NEXT_PUBLIC_SITE_URL", "NEXT_PUBLIC_TURNSTILE_SITE_KEY", "NEXT_PUBLIC_CF_ANALYTICS_TOKEN"):
            env.pop(key, None)
        env.update(MATHUA_GRADE4="1", CGO_ENABLED="1", GOWORK="off", NEXT_PUBLIC_GRADE4="1", NEXT_PUBLIC_SAME_ORIGIN_API="1", NEXT_TELEMETRY_DISABLED="1")
        with tempfile.TemporaryDirectory(prefix="sentinel-journey-") as name:
            tmp = Path(name)
            env["NIGHTFALL_FLIGHT_RECORDER_DIR"] = str(tmp / "captures")
            receipt["stage"] = "HTTP and course rules"
            # Store the seed before running so a failed sample can be reconstructed.
            raw = env.get("NIGHTFALL_REPLAY_SEED")
            require(raw is None or re.fullmatch(r"[0-9]{1,10}", raw), "invalid NIGHTFALL_REPLAY_SEED")
            seed = int(raw) if raw is not None else secrets.randbelow(1_000_000_000) + 1
            require(1 <= seed <= 1_000_000_000, "NIGHTFALL_REPLAY_SEED outside 1..1000000000")
            receipt["replay_seed"] = seed
            save()
            sample = dict(env, NIGHTFALL_REPLAY_SEED=str(seed), NIGHTFALL_SENTINEL_FORMS=str(tmp/"forms.json"))
            # Overlap throughput-bound Go tests and production build, then give
            # Vitest dedicated CPU so jsdom tests are never starved.
            with ThreadPoolExecutor(max_workers=2) as pre_pool:
                f_go = pre_pool.submit(tests, root, sample, receipt)
                f_build = pre_pool.submit(build, root, tmp, env, info["commit"])
                f_go.result()
                require(all(test in receipt["groups"][pkg] and not sub for pkg, test, sub in MAINTENANCE.values()),
                        "missing maintenance coverage")
                receipt["maintenance"] = list(MAINTENANCE)
                receipt["stage"] = "production build"
                save()
                binary = f_build.result()
            receipt["stage"] = "frontend and answer forms"
            save()
            receipt["frontend"] = frontend.run(root, tmp, sample)
            receipt["stage"] = "production browser"
            save()
            live(binary, env, channel, receipt)
            require(receipt["live"] == LIVE, "browser stages missing, unexpected or out of order")
        require(git_info(root) == info and fingerprint() == receipt["runner_sha256"],
                "candidate changed during run")
        verify_curriculum(receipt["curriculum"])
        receipt.update(status="PASS", stage="complete")
    except Exception as err:
        # Never save Playwright traces, HTTP bodies, bearer tokens or credentials.
        if receipt["stage"] == "production browser" and len(receipt["live"]) < len(LIVE):
            receipt["stage"] = LIVE[len(receipt["live"])]
        receipt.update(failure_details(err))
        print(receipt["stage"], receipt["error"], receipt.get("location", ""),
              receipt.get("failure_kind", ""), flush=True)
    receipt["finished"] = dt.datetime.now(dt.timezone.utc).isoformat()
    save()
    if receipt["status"] == "PASS" and read_receipt(dest, info, MAINTENANCE)["status"] != "PASS":
        receipt.update(status="HOLD", stage="receipt reconciliation")
        save()
    print("Sentinel journey", receipt["status"], dest)
    return 0 if receipt["status"] == "PASS" else 1


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--reports", required=True, type=Path, help="receipt directory outside the checkout")
    parser.add_argument("--channel", choices=["msedge", "chrome", "chromium"], default="chromium")
    args = parser.parse_args()
    reports = args.reports.resolve()
    if reports.is_relative_to(ROOT):
        parser.error("use a scratch directory outside the repository")
    return run(ROOT, args.channel, reports, os.environ.copy(), identity)


if __name__ == "__main__":
    raise SystemExit(main())
