"""The same edit, interruption and grading contract on every Grade 4 answer host."""
from contextlib import closing
import datetime as dt
import json
import re
import sqlite3
import time
from urllib.parse import urlsplit

# URL, start button, answer handler, persisted attempt type. Timed answers use
# quiz evidence. Verify the distinct timed run row as well.
ROUTES = {
    "Starting Check": ("/onboard?resume=1", "", "goal/diagnostic/answer", "diagnostic"),
    "Learn": ("/learn?concept=arith.add.single", "(?:Try it|Next)", "study/answer", "practice"),
    "Review": ("/review", "Start review", "reviews/answer", "review"),
    "Quiz": ("/goals?quiz=1", "Start quiz", "quiz/answer", "quiz"),
    "Timed Quiz": ("/timed-quiz", "Start timed quiz", "timed-quiz/answer", "quiz"),
}
WIDTHS = (390, 1280)
STAGES = [f"{route} at {width}" for width in WIDTHS for route in ROUTES]
SINGLE = "arith.add.single"
FORM = "Write your answer as one whole number, not a fraction."


def require(ok, message):
    if not ok:
        raise ValueError(message)


def watch_assets(ctx, base):
    """Keep first-party asset failures, never request URLs or profile data."""
    failures = set()

    def observed(response):
        if response.status < 400 or not response.url.startswith(base + "/"):
            return
        path = urlsplit(response.url).path
        if path.startswith(("/_next/static/", "/js/", "/diagrams/", "/fonts/", "/sounds/")):
            failures.add(response.status)

    ctx.on("response", observed)
    return failures


def has_assessment_draft(page):
    present = page.evaluate("() => Object.keys(sessionStorage).some(k => k.startsWith('mathua:check:'))")
    require(type(present) is bool, "could not read the assessment draft")
    return present


def wait_for_draft_clear(page, timeout=12):
    # Keep the deadline in the runner. Playwright's in-page polling can
    # re-evaluate source text after a frame, which production CSP rejects.
    deadline = time.monotonic() + timeout
    while has_assessment_draft(page):
        require(time.monotonic() < deadline, "assessment draft still present after grading")
        page.wait_for_timeout(40)


def target_center(check):
    """Capture the intended target before the first edit, even while disabled."""
    check.page.evaluate("document.fonts.ready")
    check.scroll_into_view_if_needed()
    return check.evaluate("""el => {
        const rect = el.getBoundingClientRect()
        return [rect.x + rect.width / 2, rect.y + rect.height / 2]
    }""")


def click_original_target(check, point, name):
    # Locator.click() silently recomputes the center and would hide a moving target.
    from playwright.sync_api import expect
    expect(check).to_be_enabled()
    hit = check.evaluate("""(el, [x, y]) => new Promise(resolve =>
        requestAnimationFrame(() => requestAnimationFrame(() =>
            resolve(el.contains(document.elementFromPoint(x, y))))))""", point)
    require(hit, f"{name}: editing moved or covered the original button target")
    check.page.mouse.click(*point)


def fixture(api, base, db, name):
    # Fresh learner per route and width. Prepare eligibility only. The app
    # generates, issues, grades and saves every question in the normal way.
    response = api.post(base + "/api/auth/guest", data={"name": "Guest"})
    require(response.ok, "cannot create test learner")
    user = response.json()
    uid, token = user["student_id"], user["token"]
    store = {"mathua_guest_id": uid, "mathua_guest_token": token}
    if name == "Starting Check":
        result = api.post(base + "/api/goal/diagnostic", data={"concept_ids": [SINGLE]},
                          headers={"Authorization": "Bearer " + token})
        require(result.ok and result.json()["concept_id"] == SINGLE, "missing placement question")
        store["mathua_family_placement:" + uid] = json.dumps(
            dict(sid=result.json()["session_id"], step="diagnostic", at=int(time.time() * 1000)))
        return uid, store
    if name == "Learn":
        return uid, store
    with closing(sqlite3.connect(db)) as c, c:
        c.execute("UPDATE students SET diagnostic_completed=1 WHERE id=?", (uid,))
        if name == "Review":
            then = dt.datetime.now(dt.timezone.utc) - dt.timedelta(days=8)
            stamp = then.strftime("%Y-%m-%dT%H:%M:%SZ")
            due = (then + dt.timedelta(days=7)).strftime("%Y-%m-%dT%H:%M:%SZ")
            c.execute("""INSERT INTO concept_progress(student_id,concept_id,status,attempts,streak,last_attempted,
                         mastered_at,last_reviewed,next_review_due,sm2_interval,sm2_repetitions)
                         VALUES(?,?,'MASTERED',8,8,?,?,?,?,7,1)""", (uid, SINGLE, stamp, stamp, stamp, due))
        else:
            t0 = time.time_ns()
            c.execute("UPDATE students SET xp_total=200 WHERE id=?", (uid,))
            if name == "Timed Quiz":
                c.execute("INSERT OR REPLACE INTO timed_quiz_baselines(student_id,baseline_at) VALUES(?,?)",
                          (uid, t0 - 10**9))
            c.execute("INSERT INTO xp_events(student_id,amount,event_key,created_at) VALUES(?,200,'lab',?)",
                      (uid, t0))
            # Timed Quiz needs two real tasks so returning after a scored
            # answer can distinguish original positions from pending indices.
            c.execute("""INSERT INTO concept_progress(student_id,concept_id,status,attempts,streak)
                         VALUES(?,?,'MASTERED',8,8)""", (uid, SINGLE))
            for cid in (("arith.add.double", "arith.sub.single") if name == "Quiz" else ("arith.sub.single",)):
                c.execute("""INSERT INTO concept_progress(student_id,concept_id,status,attempts,streak,
                             last_attempted,weakness_score) VALUES(?,?,'PRACTICING',3,2,
                             strftime('%Y-%m-%dT%H:%M:%SZ','now','-2 hours'),0.4)""", (uid, cid))
    return uid, store


def attempts(db, uid):
    with closing(sqlite3.connect(db.as_uri() + "?mode=ro", uri=True)) as c:
        return c.execute("""SELECT question,answer,correct,source FROM attempts
                            WHERE student_id=? ORDER BY id""", (uid,)).fetchall()


def expression(text):
    match = re.fullmatch(r"\s*\$?(\d+)\s*([+\u2212-])\s*(\d+)\s*=\s*\?\$?\s*", text)
    if not match:
        return None
    a, op, b = match.groups()
    return int(a), "+" if op == "+" else "-", int(b)


def current_problem(page):
    # Use what is actually visible in KaTeX. No grader key, helper or response
    # fixture supplies the expected answer.
    questions = [expression(s) for s in page.locator(".katex:visible .katex-html").all_text_contents()]
    questions = [q for q in questions if q is not None]
    require(len(questions) == 1, "expected one visible arithmetic prompt")
    return questions[0]


def first_edit_and_undo(page, field):
    from playwright.sync_api import expect
    page.get_by_role("button", name=re.compile("^Next")).click()
    expect(field).to_have_value("")
    field.click()
    page.keyboard.type("7")
    expect(field).to_have_value("7")
    page.get_by_role("button", name=re.compile("^Scratch work")).first.click()
    scratch = page.locator("#quiz-routine-scratch")
    undo = page.get_by_role("button", name="Undo", exact=True)
    expect(scratch).to_have_value("")
    expect(undo).to_be_disabled()
    scratch.click()
    page.keyboard.type("b")
    expect(scratch).to_have_value("b")
    undo.click()
    expect(scratch).to_have_value("")
    expect(undo).to_be_disabled()
    expect(field).to_have_value("7")
    page.reload()
    expect(field).to_have_value("7")
    page.get_by_role("button", name=re.compile("^Scratch work")).first.click()
    expect(scratch).to_have_value("")


def handoff(page, export):
    # Hold only MathLive's local script. Use the deployed asset, including its
    # hashed URL. The form must remain editable until the real widget takes over.
    chunks = export / "_next/static/chunks"
    urls = [f.name for f in chunks.rglob("*.js") if f.stat().st_size > 100000
            and b"keyboard-sink" in (body := f.read_bytes()) and b"MathfieldElement" in body]
    require(len(urls) == 1, "cannot identify MathLive in the production bundles")
    held = []
    page.route(re.compile("/" + re.escape(urls[0]) + r"(?:\?.*)?$"), lambda route: held.append(route), times=1)
    return held


def hold_editor_notification(page):
    # Let MathLive's own keyboard sink handle real keys. Hold the host's
    # deferred notification only, simulating a reload before it can run.
    page.evaluate("""() => {
        document.addEventListener('input', e => {
            const el = e.composedPath()[0];
            if (el.tagName === "MATH-FIELD") {
                el.heldInputs = (el.heldInputs || 0) + 1;
                e.stopImmediatePropagation();
            }
        }, true);
    }""")


def require_held_input(field):
    # A held event cannot enter the form, even if the browser takes a
    # while to run the timer. Check the exact field before navigating.
    deadline = time.monotonic() + 5
    while not field.evaluate("el => el.heldInputs > 0"):
        require(time.monotonic() < deadline, "no delayed editor notification")
        time.sleep(0.025)


def check_handoff(page, held):
    from playwright.sync_api import expect
    loading = page.locator("form input[aria-busy=true]")
    expect(loading).to_be_visible()
    loading.click()
    page.keyboard.type("3")
    expect(loading).to_have_value("3")
    require(len(held) == 1, "no editor request was held")
    # Observe the first commit directly. A delayed focus can pass a polling
    # assertion even after the next character was sent to the document body.
    page.evaluate("""() => {
      const observer = new MutationObserver(() => {
        const field = document.querySelector('form math-field');
        if (!field || document.querySelector('form input[aria-busy=true]')) return;
        observer.disconnect();
        window.qaFirstFocus = document.activeElement === field;
      });
      observer.observe(document.body, {childList:true,subtree:true});
    }""")
    held[0].continue_()
    page.locator("form math-field").wait_for(state="attached")
    page.keyboard.type("/")
    require(page.evaluate("window.qaFirstFocus"), "editor lost focus during the first edit")


def timed_resume(page, endpoint, db, uid, rows, requests):
    """Compare original ordinals, visible feedback and saved grades on both sides of a restart."""
    from playwright.sync_api import expect
    expect(page.get_by_role("button", name="Next question", exact=True)).to_be_visible()
    expect(page.get_by_text("Timed question 1 of 2", exact=True)).to_be_visible()
    first_right = bool(rows[0][2])
    verdict = "Correct" if first_right else "Incorrect"
    expect(page.get_by_text(re.compile(r"^\s*(?:In)?correct[.!]?(?:\s*·.*)?\s*$", re.I))).to_have_count(1)
    expect(page.get_by_text(re.compile("^" + verdict + r"\b", re.I))).to_be_visible()
    page.reload()
    page.get_by_role("button", name="Resume timed quiz").click()
    expect(page.get_by_text("Timed question 2 of 2", exact=True)).to_be_visible()
    field = page.locator("form input:visible").last
    expect(field).to_have_value("")
    require(len(requests) == 1 and attempts(db, uid) == rows, "resuming a timed quiz changed evidence")
    problem = current_problem(page)
    a, op, b = problem
    answer = str((a+b if op == "+" else a-b) + int(first_right))
    field.fill(answer)
    with page.expect_response(endpoint) as graded:
        page.get_by_role("button", name="Check answer", exact=True).click()
    require(graded.value.status == 200, "timed answer refused after resume")
    expect(page.get_by_text("50% correct", exact=True)).to_be_visible()
    expect(page.get_by_text(re.compile(r"^incorrect[.!]?$", re.I))).to_have_count(1)
    final = attempts(db, uid)
    require(len(final) == 2 and requests == [rows[0][1], answer] and final[0] == rows[0]
            and expression(final[1][0]) == problem and final[1][1:] == (answer, int(not first_right), "quiz"),
            "resumed timed quiz and durable grades disagree")
    with closing(sqlite3.connect(db.as_uri() + "?mode=ro", uri=True)) as c:
        timed = c.execute("""SELECT i.question,i.answer,i.correct FROM timed_quiz_items i
                             JOIN timed_quiz_runs r ON r.id=i.run_id
                             WHERE r.student_id=? AND i.answered_at>0 ORDER BY i.position""", (uid,)).fetchall()
    require(timed == [row[:3] for row in final], "timed items differ from saved attempts")


def lower_check(button):
    # Simulate a learner with Check close to the viewport edge. Allow for
    # short pages where the browser cannot scroll the whole distance.
    button.evaluate("el => window.scrollBy(0, el.getBoundingClientRect().bottom - (innerHeight - 15))")


def exercise(page, name, width, base, db, uid, export):
    from playwright.sync_api import expect
    path, button, handler, source = ROUTES[name]
    endpoint = base + "/api/" + handler
    requests = []
    page.on("request", lambda r: requests.append(r.post_data_json.get("answer"))
            if r.method == "POST" and r.url == endpoint else None)
    held = handoff(page, export) if name == "Timed Quiz" else None
    page.goto(base + path, wait_until="domcontentloaded")
    if button:
        page.get_by_role("button", name=re.compile("^" + button, re.I)).first.click()
    field = page.locator("form input:visible,form math-field:visible").last
    if held is not None:
        hold_editor_notification(page)
        check_handoff(page, held)
        # Deliberately exercise the real math widget, not the lazy-loading text box.
        expect(page.locator("form math-field")).to_be_visible()
    expect(field).to_be_visible()
    require(page.get_by_role("button", name=re.compile(r"^(Read aloud|Stop reading)$")).count() == 0,
            f"{name} at {width}: Read aloud must stay off by default")
    problem = current_problem(page)
    a, op, b = problem
    expected = a+b if op == "+" else a-b
    check = page.get_by_role("button", name=re.compile("^Check( Answer)?$", re.I)).last
    guidance = page.get_by_text(FORM, exact=True)
    if name == "Quiz":
        expect(page.get_by_text("No answers scored yet", exact=True)).to_be_visible()
        expect(page.get_by_text("0/0 correct", exact=True)).to_have_count(0)
        page.get_by_role("button", name=re.compile("^Scratch work")).first.click()
        page.locator("#quiz-routine-scratch").fill("a")
    require(not attempts(db, uid), "fixture credited an attempt")
    if held is None:
        field.click()
        page.keyboard.type("3/")
    # Reload before Check can let the editor deliver a queued notification.
    if held is not None:
        expect(field).to_have_js_property("value", r"\frac{3}{\placeholder{}}")
        require_held_input(field)
    else:
        expect(field).to_have_value("3/")
    page.reload()
    if name == "Timed Quiz":
        page.get_by_role("button", name="Resume timed quiz").click()
        expect(field).to_have_js_property("value", r"\frac{3}{\placeholder{}}")
    else:
        if name == "Review":
            page.get_by_role("button", name=re.compile("^Start review", re.I)).first.click()
        expect(field).to_have_value("3/")
    require(current_problem(page) == problem and not requests and not attempts(db, uid),
            "leaving before Check changed the saved problem or recorded an answer")
    lower_check(check)
    check.click()
    expect(guidance).to_be_in_viewport(ratio=1)
    if name in ("Quiz", "Starting Check", "Learn"):
        page.reload()
        expect(field).to_have_value("3/")
    elif name == "Review":
        page.goto(base + "/review?resume=1")
        expect(field).to_be_visible()
    else:
        page.get_by_role("button", name="Use phone keypad").click()
        expect(field).to_have_value("3/")
        check.click()
        expect(guidance).to_be_visible()
        page.reload()
        page.get_by_role("button", name="Resume timed quiz").click()
        expect(field).to_be_visible()
    if name in ("Review", "Timed Quiz"):
        expect(field).to_have_value("3/")
    require(current_problem(page) == problem, "question changed on return")
    # An intentional clear must beat an older saved copy. Exercise literal
    # refresh as well as the resume link a learner can follow from Home.
    if name == "Review":
        page.goto(base + "/review")
        page.get_by_role("button", name=re.compile("^Start review", re.I)).first.click()
        expect(field).to_have_value("3/")
        require(current_problem(page) == problem, "review restart replaced active item")
    field.fill("")
    page.reload()
    if name == "Timed Quiz":
        page.get_by_role("button", name="Resume timed quiz").click()
    elif name == "Review":
        page.get_by_role("button", name=re.compile("^Start review", re.I)).first.click()
    expect(field).to_be_visible()
    expect(field).to_have_value("")
    require(current_problem(page) == problem, "clear changed the saved question")
    # A completed but incompatible form gets identical neutral guidance.
    field.fill(f"{2*expected}/2")
    check.click()
    expect(guidance).to_be_in_viewport(ratio=1)
    field.fill("86,15")
    check.click()
    expect(page.get_by_text(re.compile("^Check your comma placement"))).to_be_in_viewport(ratio=1)
    require(not requests and not attempts(db, uid), "unfinished work was submitted")
    # The same guard must allow a complete right answer and a genuine miss.
    answer = str(expected if width == 1280 else expected+1)
    point = target_center(check)
    field.fill(answer)
    expect(guidance).not_to_be_visible()
    if name in ("Review", "Timed Quiz"):
        require(has_assessment_draft(page), "no saved draft before grading")
    with page.expect_response(endpoint) as graded:
        click_original_target(check, point, name)
    require(graded.value.status == 200, "completed answer refused")
    if name == "Quiz":
        score = "1/1 correct" if width == 1280 else "0/1 correct"
        expect(page.get_by_text(score, exact=True)).to_be_visible()
        expect(page.get_by_text("No answers scored yet", exact=True)).to_have_count(0)
        expect(page.get_by_text(re.compile(r"^(?:✓\s*)?Correct[.!]?$", re.I))).to_have_count(int(width == 1280))
        if width == 1280:
            expect(page.get_by_test_id("quiz-encouragement")).to_be_visible()
        else:
            expect(page.get_by_text("Incorrect", exact=True)).to_be_visible()
        first_edit_and_undo(page, field)
        expect(page.get_by_text(score, exact=True)).to_be_visible()
    if name in ("Review", "Timed Quiz"):
        wait_for_draft_clear(page)
    rows = attempts(db, uid)
    require(requests == [answer] and len(rows) == 1, "answer must be sent and recorded exactly once")
    require(expression(rows[0][0]) == problem and rows[0][1:] == (answer, int(width == 1280), source),
            "visible task and durable attempt disagree")
    if name == "Timed Quiz":
        with closing(sqlite3.connect(db.as_uri() + "?mode=ro", uri=True)) as c:
            timed = c.execute("""SELECT i.question,i.answer,i.correct FROM timed_quiz_items i
                                 JOIN timed_quiz_runs r ON r.id=i.run_id
                                 WHERE r.student_id=? AND i.answered_at>0""", (uid,)).fetchall()
        require(timed == [rows[0][:3]], "timed item differs from saved attempt")
        timed_resume(page, endpoint, db, uid, rows, requests)


def run(browser, base, db, report):
    api = browser.new_context()
    try:
        for width in WIDTHS:
            for name in ROUTES:
                stage = f"{name} at {width}"
                report["stage"] = stage
                uid, items = fixture(api.request, base, db, name)
                state = {"cookies": [], "origins": [{"origin": base, "localStorage": [
                    {"name": k, "value": v} for k, v in items.items()]}]}
                # Only the controlled loader test intercepts a script. A service
                # worker would satisfy the request without hitting the delay.
                ctx = browser.new_context(viewport={"width": width, "height": 844}, storage_state=state,
                                          service_workers="block" if name == "Timed Quiz" else "allow")
                try:
                    ctx.set_default_timeout(12000)
                    missing = watch_assets(ctx, base)
                    exercise(ctx.new_page(), name, width, base, db, uid, db.parent.parent / "web/next-app/out")
                    require(not missing, stage + ": failed app asset")
                    report["live"].append(stage)
                    print(stage, "passed", flush=True)
                finally:
                    ctx.close()
    finally:
        api.close()
