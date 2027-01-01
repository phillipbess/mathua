"""An empty assignment queue is not proof. A fresh retry must exercise the missed decision."""
from contextlib import closing
import datetime as dt
import json
import re
import sqlite3
import time
from urllib.parse import parse_qs, quote, urlsplit

from curriculum import inventory, require
from routes import click_original_target, target_center

STAGES = ["quiet queue and saved lessons", "ones-digit contrast", "factor direction contrast",
          "interrupted product recovery", "live Sky topic continuity", "finished round after restart",
          "rapid fraction at Enter", "completed prerequisite route", "inclusive multiple retry",
          "whole list retry", "square factor retry", "restored plot removal", "fresh prerequisite check",
          "readable navigation links", "warm-up answer targets", "unfinished remainder",
          "comparison symbol guard", "choice focus recovery", "Lantern follow-up handoff",
          "protractor decision recovery", "short round contrast and reload"]
STATE = "study/lesson-state"


def bookmark(wire, token, concept, section, item):
    seq = wire(STATE, token).get("client_seq", 0) + 1
    wire(STATE, token, dict(client_seq=seq, concept_id=concept, kp_index=section-1, pending_question=item))
    state = wire(STATE+"?concept="+concept, token)["state"]
    require(state["pending_question"]["question"] == item["question"], concept + ": wrong restored question")


def contrast_ratio(ink, fill):
    """Compare the measured sRGB colors of a solid, opaque control."""
    def luminance(css):
        match = re.fullmatch(r"rgb\((\d+), *(\d+), *(\d+)\)", css)
        require(match is not None, "expected an opaque sRGB action, got " + css)
        values = (int(c) / 255 for c in match.groups())
        linear = (c / 12.92 if c <= .04045 else ((c + .055) / 1.055) ** 2.4 for c in values)
        return sum(k * c for k, c in zip((.2126, .7152, .0722), linear))
    low, high = sorted((luminance(ink), luminance(fill)))
    return (high + .05) / (low + .05)


def readable_link(link, name):
    """A normal screenshot misses the shared base hover rule on filled links."""
    from playwright.sync_api import expect
    expect(link).to_be_visible()
    page = link.page
    link.scroll_into_view_if_needed()
    page.mouse.move(1, 1)
    for state in ("rest", "hover", "focus"):
        if state == "hover":
            link.hover()
        if state == "focus":
            page.mouse.move(1, 1)
            link.focus()
            expect(link).to_be_focused()
        ink, fill = link.evaluate("""async (a, state) => {
            await Promise.allSettled(a.getAnimations().filter(t => t instanceof CSSTransition)
              .map(t => t.finished))
            const css = getComputedStyle(a)
            if (css.opacity !== '1' || css.backgroundImage !== 'none') throw Error('Check actual action fill')
            if (a.matches(':hover') !== (state === 'hover')) throw Error('Action hover state mismatch')
            return [css.color, css.backgroundColor]
        }""", state)
        ratio = contrast_ratio(ink, fill)
        require(ratio >= 4.5, f"{name} {state}: {ink} on {fill} is {ratio:.2f}:1")
    link.blur()


def readable_navigation(browser, base, db, wire):
    """Test the resting, pointer and focus states of both Sky actions and their exit."""
    from playwright.sync_api import expect
    _, uid, state = learner(base, db, wire)
    target, product = "arith.mult.area_model", "arith.mult.double"
    with closing(sqlite3.connect(db)) as c, c:
        c.execute("delete from concept_progress where student_id=? and concept_id in (?,?)",
                  (uid, target, product))
    for width in (390, 1280):
        with browser.new_context(storage_state=state, viewport={"width": width, "height": 844}) as ctx:
            page = ctx.new_page()
            page.set_default_timeout(12000)
            page.goto(base + "/sky?concept=" + target)
            first = page.get_by_role("link", name="See what to practice first")
            readable_link(first, "Sky prerequisite")
            first.click()
            expect(page.get_by_role("note", name="Prerequisites")).to_be_visible()
            readable_link(page.get_by_role("link", name="Back to Learn", exact=True), "Back to Learn")
            page.goto(base + "/sky?concept=" + product)
            action = page.get_by_test_id("sky-open-" + product)
            expect(action).to_have_text(re.compile("^Open "))
            readable_link(action, "Sky open")
            readable_link(page.get_by_role("link", name="Visit this lesson"), "Sky detail")
    with closing(sqlite3.connect(db.as_uri()+"?mode=ro", uri=True)) as c:
        require(c.execute("select count(*) from attempts where student_id=?", (uid,)).fetchone() == (0,),
                "looking at prerequisites scored an answer")


def quiet_queue(page, base, wire, token):
    from playwright.sync_api import expect
    home = page.get_by_role("region", name="Next up")
    page.goto(base + "/learn")
    expect(home.get_by_role("heading")).to_have_text("Grade 4 practice is caught up")
    expect(home).to_contain_text("on your own")
    expect(home).not_to_contain_text(re.compile("mastered|course complete", re.I))
    plots, division = "stat.data.line_plot", "arith.div.long"
    for cid in (plots, division):
        item = wire(f"lessons/{cid}/practice?count=1&kp_ordinal=2", token)["questions"][0]
        bookmark(wire, token, cid, 2, item)
    sky = wire("grade4/sky", token)
    require(sky["lit_stars"] == 0, "mere access lit a star")
    saved = {x["concept_id"]: x["title"] for x in sky["stars"] if x.get("lesson_saved")}
    require(set(saved) == {plots, division}, "completed queue lost a saved activity")
    page.goto(base + "/sky")
    for cid, title in saved.items():
        page.get_by_role("button", name=title, exact=True).click()
        expect(page.get_by_test_id("sky-open-" + cid)).to_have_text(re.compile("^Resume "))
        readable_link(page.get_by_test_id("sky-open-" + cid), "Sky resume")
    # Simulate the normal end-of-lesson clear from the second tab, keeping
    # the first lesson. The child and parent must still be able to find it.
    for cid in (division, plots):
        page.goto(base + "/learn")
        expect(home.get_by_role("link", name="Resume")).to_have_attribute("href", "/learn?concept="+cid)
        if cid == division:
            seq = wire(STATE, token)["client_seq"] + 1
            r = page.request.delete(f"{base}/api/{STATE}?concept={cid}&client_seq={seq}",
                                    headers={"Authorization": "Bearer "+token}, max_redirects=0)
            require(r.status == 200, "failed to close just one lesson")
    page.reload()
    expect(home.get_by_role("link", name="Resume")).to_have_attribute("href", "/learn?concept="+plots)


def choices(question):
    return dict(re.findall(r"(?m)^([A-D])\)\s*([^\n]+)", question))


def contrast(page, base, wire, token, concept, section, focus, db, uid):
    from playwright.sync_api import expect
    path = f"lessons/{concept}/practice"
    # Use a real served item to preserve its answer anchor and choice order.
    params = f"?kp_ordinal={section}&count=3"
    if section == 2:
        params += "&focus=factor_contrast"
    item = wire(path + params, token)["questions"][0]
    q = item["question"]
    n = int(re.search(r"\d+", q)[0])
    if section == 1:
        wrong = lambda text: text == ("Odd" if n % 2 == 0 else "Even")
    else:
        wrong = lambda text: n % int(text) != 0
    answer = next(k for k, text in choices(q).items() if wrong(text))
    bookmark(wire, token, concept, section, item)
    page.goto(base + "/learn?concept=" + concept)
    expect(page.get_by_text(q.splitlines()[0], exact=True).first).to_be_visible()
    page.get_by_role("textbox", name="Your answer", exact=True).fill(answer)
    with page.expect_response(lambda r: urlsplit(r.url).path == "/api/"+path and
                              parse_qs(urlsplit(r.url).query).get("focus") == [focus]) as got:
        page.get_by_role("button", name="Check", exact=True).click()
    require(got.value.status == 200, "contrast request refused")
    follow = got.value.json()["questions"][0]["question"]
    require(follow.splitlines()[0] != q.splitlines()[0], "repeated a corrected item")
    expect(page.get_by_text(follow.splitlines()[0], exact=True).first).to_be_visible()
    m = int(re.search(r"\d+", follow)[0])
    if section == 1:
        require(follow.startswith("Is ") and m // 10 % 2 != m % 2, "wrong digit can answer the retry")
    else:
        cue = page.locator('[data-feedback-card="miss"]').get_by_text(re.compile(r"A factor divides the number evenly.+positive multiples"))
        expect(cue).to_have_count(1)
        expect(cue).to_be_visible()
        hits = [int(x) for x in choices(follow).values() if m % int(x) == 0]
        require(follow.startswith("Which number is a factor of ") and len(hits) == 1 and 2 * hits[0] != m,
                "the retry let halving stand in for identifying a factor")
    with closing(sqlite3.connect(db.as_uri()+"?mode=ro", uri=True)) as c:
        rows = c.execute("""select question,correct,source from attempts where student_id=? and concept_id=?""",
                         (uid,concept)).fetchall()
        require(rows == [(q,0,"practice")], "retry changed attempt identity or awarded independent evidence")


def open_sky_topic(page, base, concept, title):
    """Follow the same href as opening the link in a new tab."""
    from playwright.sync_api import expect
    page.goto(base + "/sky")
    page.get_by_role("button", name=title, exact=True).click()
    link = page.get_by_role("link", name="See progress for " + title, exact=True)
    href = link.get_attribute("href")
    require(href == f"/sky?concept={concept}#sky-progress", "progress link loses the selected subject")
    link.click()
    expect(page.get_by_test_id("star-detail-card")).to_be_focused()
    fresh = page.context.new_page()
    fresh.goto(base + href)
    expect(fresh.get_by_test_id("star-detail-card")).to_contain_text(title)
    expect(fresh.get_by_test_id("sky-open-" + concept)).to_have_text(re.compile("^Resume "))
    fresh.close()


def product_answer(page, question, right):
    from playwright.sync_api import expect
    stem = question.splitlines()[0]
    expect(page.get_by_text(stem, exact=True).last).to_be_visible()
    a, b = map(int, re.search(r"(\d+) x (\d+)", stem).groups())
    expected = "Odd" if a*b % 2 else "Even"
    pick = next(k for k, label in choices(question).items() if (label == expected) == right)
    page.get_by_role("textbox", name="Your answer", exact=True).fill(pick)
    page.get_by_role("button", name="Check", exact=True).click()
    return expected


def product_recovery(browser, base, db, wire, report):
    from playwright.sync_api import expect
    token, uid, state = learner(base, db, wire)
    ctx = browser.new_context(viewport={"width":390, "height":844}, storage_state=state)
    ctx.set_default_timeout(10000)
    concept = "arith.factor.even_odd"
    path = f"lessons/{concept}/practice"
    lesson = base + "/learn?concept=" + concept
    try:
        report["stage"] = STAGES[3]
        item = wire(path + "?count=1&kp_ordinal=3", token)["questions"][0]
        bookmark(wire, token, concept, 3, item)
        sky = ctx.new_page()
        title = next(s["title"] for s in wire("grade4/sky", token)["stars"] if s["concept_id"] == concept)
        open_sky_topic(sky, base, concept, title)
        page = ctx.new_page()
        page.goto(lesson)
        first = item["question"]

        def next_saved(r):
            if not r.url.endswith("/api/" + STATE) or r.request.method != "POST":
                return False
            snapshot = r.request.post_data_json
            return snapshot.get("answered") == 1 and bool(snapshot.get("pending_question"))

        with page.expect_response(next_saved) as wrote:
            product_answer(page, first, False)
        require(wrote.value.json()["saved"], "retry bookmark rejected")
        follow = wrote.value.json()["state"]["pending_question"]["question"]
        require(first.splitlines()[0] != follow.splitlines()[0], "product retry reused the example")
        page.reload()

        def focused(url):
            return urlsplit(url).path == "/api/" + path and parse_qs(urlsplit(url).query).get("focus") == ["parity_contrast"]

        # Keep only the follow-up GET offline through automatic network retries.
        # The answer POST and the bookmark continue to reach the real service.
        failures = []

        def interrupt(route):
            failures.append(route.request.method)
            route.abort("failed")

        page.route(focused, interrupt)
        previous = product_answer(page, follow, True)
        retry = page.get_by_role("button", name="Load next question", exact=True)
        expect(retry).to_be_visible(timeout=12000)
        require(failures and set(failures) == {"GET"}, "follow-up transport was not interrupted")
        page.unroute(focused, interrupt)
        expect(page.get_by_role("region", name="Lesson complete")).to_have_count(0)
        saved = wire(STATE + "?concept=" + concept, token)["state"]
        require(saved.get("retry_focus") == "parity_contrast" and saved["consecutive"] == 1
                and saved["answered"] == 2 and not saved.get("pending_question"), "interrupted grade lost its position")
        with page.expect_response(lambda r: focused(r.url)) as got:
            retry.click()
        require(got.value.status == 200, "could not restore the targeted follow-up")
        last = got.value.json()["questions"][0]["question"]

        # Chromium can omit keepalive requests from routing and network
        # events. Gate the real close at dispatch, never its response.
        page.evaluate("""path => {
            const send = window.fetch.bind(window)
            const gate = window.closeProbe = {pending: []}
            const barrier = new Promise(resolve => {gate.release = resolve})
            window.fetch = async (input, init) => {
                const url = new URL(input.url || input, location.href)
                if (url.origin !== location.origin || url.pathname !== path ||
                        (init?.method || input.method) !== 'DELETE') return send(input, init)
                const pending = barrier.then(() => send(input, init))
                gate.pending.push(pending)
                return pending
            }
        }""", "/api/" + STATE)
        with sky.expect_response(lambda r: urlsplit(r.url).path == "/api/grade4/sky") as early:
            final = product_answer(page, last, True)
        require(previous != final, "constant-answer product recovery")
        expect(page.get_by_role("region", name="Lesson complete")).to_be_visible()
        require(page.evaluate("closeProbe.pending.length") > 0, "missing lesson close")
        star = next(s for s in early.value.json()["stars"] if s["concept_id"] == concept)
        require(star.get("lesson_saved"), "did not exercise an open bookmark before the close")
        expect(sky.get_by_test_id("sky-open-" + concept)).to_have_text(re.compile("^Resume "))
        statuses = page.evaluate("""async () => {
            closeProbe.release()
            return (await Promise.all(closeProbe.pending)).map(response => response.status)
        }""")
        require(statuses and all(code == 200 for code in statuses), "end of round refused")
        closed = wire(STATE + "?concept=" + concept, token)
        require(closed.get("active") is False and closed.get("round_finished_at") and not closed.get("state"),
                "ended round missing on server reread")
        expect(page.get_by_role("region", name="Lesson complete")).to_be_visible()
        report["live"].append(STAGES[3])

        report["stage"] = STAGES[4]
        # A focus event would hide a stale Resume link on a second screen.
        expect(sky.get_by_test_id("sky-open-" + concept)).to_have_text(re.compile("^Open "))
        sky.bring_to_front()
        expect(sky.get_by_test_id("star-detail-card")).to_contain_text(title)
        expect(sky.get_by_test_id("star-detail-card")).not_to_contain_text("Lesson started")
        report["live"].append(STAGES[4])
    finally:
        ctx.close()

    # The fresh context has only the same synthetic login, no progress keys.
    report["stage"] = STAGES[5]
    clean = browser.new_context(storage_state=state)
    try:
        page = clean.new_page()
        page.goto(lesson)
        expect(page.get_by_text(re.compile("You finished this round today"))).to_be_visible()
        expect(page.get_by_role("button", name=re.compile("Practice again"))).to_be_visible()
        require(wire("grade4/sky", token)["lit_stars"] == 0, "practice awarded independent credit")
        with closing(sqlite3.connect(db.as_uri()+"?mode=ro", uri=True)) as c:
            rows = c.execute("select question,correct,source from attempts where student_id=? order by id", (uid,)).fetchall()
        require(rows == [(first,0,"practice"), (follow,1,"practice"), (last,1,"practice")],
                "retry changed a committed answer or counted an extra attempt")
        report["live"].append(STAGES[5])
    finally:
        clean.close()


def learner(base, db, wire):
    guest = wire("auth/guest", body={"name": "Guest"})
    uid, token = guest["student_id"], guest["token"]
    with closing(sqlite3.connect(db)) as c, c:
        c.execute("update students set diagnostic_completed=1 where id=?", (uid,))
        c.executemany("""insert into concept_progress(student_id,concept_id,status,attempts)
                         values(?,?,'MASTERED',5)""", [(uid, topic) for topic in inventory()])
    state = {"cookies": [], "origins": [{"origin": base, "localStorage": [
        {"name": "mathua_guest_id", "value": uid}, {"name": "mathua_guest_token", "value": token}]}]}
    return token, uid, state


def rapid_fraction(browser, base, db, wire):
    """Enter may be delivered before the editor's last input notification."""
    from fractions import Fraction
    from playwright.sync_api import expect

    concept = "stat.data.line_plot"
    token, uid, state = learner(base, db, wire)
    item = wire(f"lessons/{concept}/practice?count=1&kp_ordinal=2", token)["questions"][0]
    question = item["question"]
    # Read the plotted marks independently of the application's answer key.
    marks = [sum(map(Fraction, x.split())) for x in
             re.findall(r"(\d+ \d+/\d+|\d+/\d+|\d+): X+", question)]
    require(len(marks) >= 2 and ("combined length" in question or "difference between" in question),
            "missing plotted lengths")
    expected = max(marks) + (min(marks) if "combined length" in question else -min(marks))
    correct = expected == Fraction(7, 2)
    bookmark(wire, token, concept, 2, item)
    ctx = browser.new_context(storage_state=state, viewport={"width": 390, "height": 844})
    try:
        page = ctx.new_page()
        endpoint = base + "/api/study/answer"
        sent = []
        page.on("request", lambda r: sent.append(r.post_data_json)
                if r.method == "POST" and r.url == endpoint else None)
        page.goto(base + "/learn?concept=" + concept)
        field = page.locator("math-field")
        field.click()
        expect(field).to_be_focused()
        page.keyboard.type("7/")
        page.keyboard.press("Enter")
        expect(page.get_by_text(re.compile(r"^Finish the fraction\."))).to_be_visible()
        require(not sent, "incomplete fraction reached the grader at Enter")
        field.click()
        expect(field).to_be_focused()
        page.keyboard.press("Control+a")
        # Observe the actual editor at the key event, with no settle or value
        # wait between typing the denominator and pressing Enter.
        field.evaluate("""el => {
          window.entered = []
          el.addEventListener('keydown', e => {
            if (e.key === 'Enter') window.entered.push(el.getValue('plain-text'))
          }, true)
        }""")
        with page.expect_response(endpoint, timeout=10000) as reply:
            page.keyboard.type("7/2")
            page.keyboard.press("Enter")
        require(page.evaluate("window.entered") in (["(7)/(2)"], ["7/2"]), "visible fraction changed")
        require(reply.value.status == 200 and reply.value.json()["correct"] is correct
                and [(v["question"], v["answer"]) for v in sent] == [(question, "7/2")],
                "rapid fraction disagrees with graded request")
        with closing(sqlite3.connect(db.as_uri()+"?mode=ro", uri=True)) as c:
            saved = c.execute("select concept_id, question, answer, correct, source from attempts where student_id=?",
                              (uid,)).fetchall()
        require(saved == [(concept, question, "7/2", int(correct), "practice")],
                "rapid fraction disagrees with the saved response")
    finally:
        ctx.close()


def completed_prerequisite(browser, base, db, wire):
    """Use the three real quiz forms as a starting fixture, never as a measured result."""
    from playwright.sync_api import expect
    token, uid, state = learner(base, db, wire)
    product = "arith.mult.double"
    checks = [
        ("4 × 23 = ?", "92"),
        ("There are 5 rows of 26 lights. Which expression counts all the lights by splitting each row into tens and ones?",
         "split,5 × 20: 100,5 × 6: 30"),
        ("Each of 7 trays holds 22 muffins. How many muffins are there altogether?", "154"),
    ]
    with closing(sqlite3.connect(db)) as c, c:
        c.execute("""update concept_progress set status='PRACTICING',attempts=3,streak=2,best_streak=2
                     where student_id=? and concept_id=?""", (uid, product))
        c.execute("insert into sessions(id,student_id) values(?,?)", ("wall-"+uid, uid))
        c.executemany("""insert into attempts(session_id,student_id,concept_id,question,answer,expected,
                         correct,source,timestamp)
                         values(?,?,?,?,?,?,1,'quiz',strftime('%Y-%m-%dT%H:%M:%SZ','now',?))""",
                      [("wall-"+uid,uid,product,q,a,a,f"-{3-i} minutes") for i,(q,a) in enumerate(checks)])
        c.execute("insert into server_sessions(kind,key,value) values('study_lantern',?,?)", (uid,'{"step":"done"}'))
    require(wire("grade4/sky",token)["lit_stars"] == 1, "prerequisite fixture needs a demonstrated star")
    with browser.new_context(storage_state=state, viewport={"width":390,"height":844}) as ctx:
        page = ctx.new_page()
        for topic in ("arith.mult.two_by_two","arith.mult.area_model"):
            page.goto(base + "/learn?concept=" + topic)
            panel = page.get_by_role("note", name="Prerequisites")
            expect(panel).to_contain_text("You finished this round")
            expect(panel).to_contain_text("After you answer a practice question, come back here")
            expect(panel).to_contain_text("Look for")
            expect(panel).not_to_contain_text(re.compile("practice needed|practice the lesson|another round|try at least",re.I))
            link = panel.get_by_role("link",name=re.compile("^Look back at Two-digit multiplication"))
            expect(link).to_be_visible()
        link.click()
        expect(page.get_by_text("You finished this practice wall",exact=False)).to_be_visible()
        page.get_by_text("Continue learning",exact=False).last.click()
        page.wait_for_url(re.compile(r"/learn/?(?:\?.*)?$"))
    with closing(sqlite3.connect(db.as_uri()+"?mode=ro",uri=True)) as c:
        require(c.execute("select count(*) from attempts where student_id=?", (uid,)).fetchone() == (3,),
                "looking back recorded another attempt")


def focused_retry(browser, base, db, wire, topic, section, focus):
    """Check a missed feature at the next opportunity, using the normal study submit."""
    from playwright.sync_api import expect
    from math import isqrt
    token, uid, state = learner(base,db,wire)
    path = f"lessons/{topic}/practice"
    item = wire(f"{path}?kp_ordinal={section}&count=1&focus={focus}", token)["questions"][0]
    original = item["question"]
    stem = original.splitlines()[0]
    if focus == "inclusive_multiple":
        unit, start = map(int, re.findall(r"\d+", stem))
        require(start % unit == 0, "need exact boundary")
        submitted = str(start+unit)
    elif focus == "square_factors":
        n = int(re.search(r"\d+",stem)[0])
        require(isqrt(n)**2 == n, "need square")
        factors = [i for i in range(1, n+1) if n%i == 0]
        submitted = ",".join(map(str,sorted(factors+[isqrt(n)])))
    else:
        unit = int(re.search(r"\d+",stem)[0])
        submitted = next(k for k,v in choices(original).items()
                         if any(int(x)%unit for x in re.findall(r"\d+",v)))
    bookmark(wire,token,topic,section,item)
    with browser.new_context(storage_state=state, viewport={"width":1280,"height":860}) as ctx:
        page = ctx.new_page()
        page.set_default_timeout(10000)
        page.goto(base+"/learn?concept="+topic)
        expect(page.get_by_text(stem,exact=True).first).to_be_visible()
        field = page.locator('input[aria-label="Your answer"]:visible,math-field:visible').last
        field.wait_for()
        if focus == "square_factors":
            # Focus via the editor's public method so MathLive announces the
            # partial line. Reusing that snapshot after typing is misleading.
            field = page.locator("math-field:visible").last
            field.click()
            require(submitted.startswith("1,"), "expected a factor list")
            page.keyboard.type("1,")
            page.keyboard.press("Tab")
            field.evaluate("el => el.focus()")
            sink = field.locator('[part~="keyboard-sink"]')
            expect(sink).to_be_focused()
            name = field.get_attribute("aria-label")
            expect(sink).to_have_accessible_name(name + ": 1 comma")
            page.keyboard.press("End")
            page.keyboard.type(submitted[2:])
            value, words = field.evaluate("el => [el.getValue('plain-text'), el.getValue('spoken-text').trim()]")
            require(value == submitted and words != "1 comma", "partial or changed factor list")
            expect(sink).to_have_accessible_name(name + ": " + words)
        elif field.evaluate("el=>el.tagName") == "MATH-FIELD":
            field.click()
            page.keyboard.type(submitted)
        else:
            field.fill(submitted)
        with page.expect_response(lambda r: urlsplit(r.url).path == "/api/"+path and
                                  parse_qs(urlsplit(r.url).query).get("focus") == [focus]) as got:
            page.get_by_role("button",name="Check",exact=True).click()
        require(got.value.status==200, "retry was not served: "+focus)
        q = got.value.json()["questions"][0]["question"].splitlines()[0]
        require(q!=stem, "same prompt on retry: "+focus)
        expect(page.get_by_text(q,exact=True).first).to_be_visible()
        if focus == "inclusive_multiple":
            unit, start = map(int,re.findall(r"\d+",q))
            require(start%unit==0, "missed equality was not revisited")
        elif focus == "square_factors":
            n = int(re.search(r"\d+",q)[0])
            require(isqrt(n)**2==n,"missing second square")
        else:
            require(q.startswith("Which list contains ONLY multiples"), "missing list after correction")
    with closing(sqlite3.connect(db.as_uri()+"?mode=ro",uri=True)) as c:
        attempts = c.execute("select question,correct,source from attempts where student_id=?",(uid,)).fetchall()
        require(attempts == [(original,0,"practice")], "wrong attempt on recovery: "+focus)



def lantern_round(page, calc, ones, rows):
    """Solve the three visible questions without using a server answer key."""
    from playwright.sync_api import expect
    check = page.get_by_role("region", name="Lantern check")
    check.get_by_role("button", name="Start check").click()
    a,b = calc
    expect(check.get_by_text(f"{a} × {b} = ?", exact=True)).to_be_visible()
    submit = check.get_by_role("button", name="Check answer")
    field = check.get_by_role("textbox")
    field.fill(str(a*b))
    submit.click()
    expect(check.get_by_text(re.compile(f"5 rows of {20+ones} lights"))).to_be_visible()
    expect(check.get_by_role("radio")).to_have_count(4)
    split = re.compile(fr"(?=.*(?:5 × 20|20 × 5))(?=.*(?:5 × {ones}|{ones} × 5))")
    check.get_by_role("radio", name=split).check()
    for number in (20, ones):
        check.get_by_role("textbox", name=re.compile(f"5 × {number}|{number} × 5")).fill(str(5*number))
    submit.click()
    expect(check.get_by_text(re.compile(f"{rows} (?:trays|shelves) holds 22"))).to_be_visible()
    field.fill(str(rows*22))
    submit.click()
    expect(check.get_by_role("heading",name="Check complete")).to_be_visible()


def later_prerequisite(browser, base, db, wire):
    """A real first star, one other skill and a fresh check must open the requested lesson."""
    from playwright.sync_api import expect
    token,uid,state = learner(base,db,wire)
    product, target, other = "arith.mult.double", "arith.mult.area_model", "arith.factor.find"
    with closing(sqlite3.connect(db)) as c, c:
        c.execute("delete from concept_progress where student_id=? and concept_id in (?,?,?)",
                  (uid, product, target, other))
        c.execute("insert into server_sessions(kind,key,value) values('study_lantern',?,?)", (uid,'{"step":"done"}'))
    def proofs():
        with closing(sqlite3.connect(db.as_uri()+"?mode=ro",uri=True)) as c:
            return c.execute("select question,correct,source from attempts where student_id=? and concept_id=?",
                             (uid,product)).fetchall()
    with browser.new_context(storage_state=state, viewport={"width":390,"height":844}) as ctx:
        page=ctx.new_page()
        page.set_default_timeout(12000)
        page.goto(base+"/learn?concept="+product)
        page.get_by_role("link", name="Take lesson check").click()
        lantern_round(page, (4,23), 6, 7)
        require(wire("grade4/sky",token)["lit_stars"] == 1, "three dimensions should light one star")
        page.goto(base+"/learn?concept="+target)
        panel=page.get_by_role("note",name="Prerequisites")
        expect(panel).to_contain_text("show this skill again")
        page.reload()
        expect(panel).to_contain_text("try another skill", ignore_case=True)
        fresh = panel.get_by_role("link",name=re.compile("Try a fresh check"))
        expect(fresh).to_have_count(0)
        require(len(proofs())==3, "return added evidence")
        item=wire(f"lessons/{other}/practice?kp_ordinal=1&count=1",token)["questions"][0]
        n=int(re.match(r"List all factors of (\d+)",item["question"])[1])
        bookmark(wire,token,other,1,item)
        page.goto(base+"/learn?concept="+other)
        field=page.locator('input[aria-label="Your answer"]:visible,math-field:visible').last
        field.click()
        page.keyboard.type(",".join(str(i) for i in range(1,n+1) if n%i==0))
        with page.expect_response(lambda r: urlsplit(r.url).path=="/api/study/answer") as response:
            page.get_by_role("button",name="Check",exact=True).click()
        require(response.value.json().get("correct") is True, "intervening factor practice failed")
        page.goto(base+"/learn?concept="+target)
        expect(fresh).to_be_visible()
        expect(panel).not_to_contain_text("Check Learn later")
        require(page.evaluate("document.documentElement.scrollWidth <= window.innerWidth"), "fresh action overflow")
        readable_link(fresh, "Fresh check")
        readable_link(page.get_by_role("link", name="Back to Learn", exact=True), "Back to Learn")
        fresh.click()
        lantern_round(page,(3,24),4,8)
        proof=proofs()
        require(len(proof)==6 and len(set(proof))==6 and all(ok and src=="quiz" for _,ok,src in proof),
                "fresh check needs six distinct successes")
        require(wire(f"lessons/{target}/readiness",token)["eligible"] is True, "dependent never unlocked")
        page.goto(base+"/learn?concept="+target)
        page.get_by_role("button", name=re.compile("^Try it|^Next")).first.click()
        expect(page.get_by_role("button",name="Check",exact=True).last).to_be_visible(timeout=10000)
        expect(panel).to_have_count(0)


def plot_correction(browser, base, db, wire):
    """After reloading a plot, erase one mark without adding an X or clearing the rest."""
    from playwright.sync_api import expect
    token,uid,state=learner(base,db,wire)
    cid="stat.data.line_plot"
    items=wire(f"lessons/{cid}/practice?count=12&kp_ordinal=1&seed=17423",token)["questions"]
    item=next((q for q in items if q["question"].startswith("Make a line plot")),None)
    require(item is not None, "missing construction in seeded plot batch")
    bookmark(wire,token,cid,1,item)
    with browser.new_context(storage_state=state,viewport={"width":390,"height":844}) as ctx:
        page=ctx.new_page()
        page.set_default_timeout(10000)
        page.goto(base+"/learn?concept="+cid)
        plot=page.get_by_test_id("slice2-lineplot-builder")
        cols=plot.locator('[data-testid^="lineplot-build-col-"]')
        remove=plot.get_by_role("button",name="Remove 1 X")
        for i in [1,2,1]:
            cols.nth(i).click()
        expect(cols.nth(1).get_by_text("X",exact=True)).to_have_count(2)
        page.reload()
        expect(remove).to_be_enabled()
        remove.click()
        expect(plot).to_contain_text("Choose a column to remove one X")
        cols.nth(1).press("Enter")
        expect(cols.nth(1).get_by_text("X",exact=True)).to_have_count(1)
        page.reload()
        expect(cols.nth(1).get_by_text("X",exact=True)).to_have_count(1)
        expect(cols.nth(2).get_by_text("X",exact=True)).to_have_count(1)
        expect(plot.get_by_text("X",exact=True)).to_have_count(2)
    with closing(sqlite3.connect(db.as_uri()+"?mode=ro",uri=True)) as c:
        require(c.execute("select count(*) from attempts where student_id=?", (uid,)).fetchone()==(0,),
                "editing marks must never score an attempt")


def warmup_target(browser, base, db, wire):
    """Dismissing the previous confirmation must leave Check under the pointer."""
    from playwright.sync_api import expect
    for width, height in ((390, 844), (1280, 860)):
        _, uid, state = learner(base, db, wire)
        with closing(sqlite3.connect(db)) as c, c:
            c.execute("delete from concept_progress where student_id=? and concept_id='arith.mult.double'", (uid,))
        with browser.new_context(viewport={"width":width,"height":height}, storage_state=state) as ctx:
            page = ctx.new_page()
            page.goto(base + "/learn?concept=arith.mult.double")
            field = page.get_by_role("textbox", name="Lights", exact=True)
            check = page.get_by_role("button", name="Check answer", exact=True)
            note = page.get_by_test_id("lantern-warmup-confirmed")
            for idx, (rows, size) in enumerate(((3, 4), (6, 2), (6, 3), (6, 4))):
                expect(page.get_by_text(f"{rows} rows each have {size} lights.", exact=False)).to_be_visible()
                expect(field).to_have_value("")
                if idx:
                    expect(note).to_be_visible()
                field.focus()
                point = target_center(check)
                page.keyboard.type(str(rows * size))
                expect(note).not_to_be_visible()
                click_original_target(check, point, f"Lantern warm-up at {width}")
            expect(page.get_by_text("6 rows each have 6 lights.", exact=False)).to_be_visible()
        with closing(sqlite3.connect(db.as_uri()+"?mode=ro", uri=True)) as c:
            require(not c.execute("select 1 from attempts where student_id=?", (uid,)).fetchone(),
                    "guided warm-up scored an attempt")


def unfinished_remainder(browser, base, db, wire):
    """Missing quotient or remainder stays editable. Completed wrong work still counts."""
    from playwright.sync_api import expect
    topic = "arith.div.long"
    for width, correct in ((390, True), (1280, False)):
        token, uid, state = learner(base, db, wire)
        item = wire(f"lessons/{topic}/practice?count=1&kp_ordinal=4", token)["questions"][0]
        question = item["question"]
        pair = re.match(r"^Divide ([\d,]+) by (\d+)\. Write the quotient and remainder", question)
        require(pair is not None, "missing two-part long division question")
        q, r = divmod(int(pair[1].replace(",", "")), int(pair[2]))
        bookmark(wire, token, topic, 4, item)
        with browser.new_context(storage_state=state, viewport={"width":width, "height":844}) as ctx:
            page = ctx.new_page()
            endpoint = base + "/api/study/answer"
            posts = []
            page.on("request", lambda req: posts.append(req.post_data_json["answer"])
                    if req.method == "POST" and req.url == endpoint else None)
            page.goto(base + "/learn?concept=" + topic)
            field = page.locator('input[aria-label="Your answer"]:visible').last
            expect(field).to_have_attribute("inputmode", "text")
            check = page.get_by_role("button", name="Check", exact=True)
            cue = page.get_by_text("Finish both parts. Write the quotient, the letter R and the remainder.", exact=True)
            for draft in (f"{q} R", f"{q+1} R", f"R {r}", f"{q}", f"{q} R"):
                field.fill(draft)
                expect(cue).not_to_be_visible()
                check.click()
                expect(cue).to_be_visible()
                expect(field).to_have_value(draft)
                require(not posts, "a partial remainder was submitted")
            page.reload()
            expect(field).to_have_value(f"{q} R")
            answer = f"{q if correct else q+1} R {r}"
            field.fill(answer)
            with page.expect_response(endpoint) as reply:
                if correct:
                    field.press("Enter")
                else:
                    check.click()
            require(posts == [answer] and reply.value.status == 200 and reply.value.json()["correct"] is correct,
                    "a completed remainder was lost, duplicated or graded incorrectly")
            with closing(sqlite3.connect(db.as_uri()+"?mode=ro", uri=True)) as c:
                saved = c.execute("select question,answer,correct,source from attempts where student_id=?", (uid,)).fetchall()
            require(saved == [(question, answer, int(correct), "practice")], "remainder record mismatch")


def run(browser, base, db, wire, report):
    report["stage"] = STAGES[0]
    token, uid, state = learner(base, db, wire)
    ctx = browser.new_context(viewport={"width":390, "height":844}, storage_state=state)
    ctx.set_default_timeout(10000)
    try:
        page = ctx.new_page()
        quiet_queue(page, base, wire, token)
        report["live"].append(STAGES[0])
        for i, (topic,focus) in enumerate([("arith.factor.even_odd","ones_contrast"),
                                           ("arith.factor.multiple","factor_contrast")], 1):
            report["stage"] = STAGES[i]
            contrast(page, base, wire, token, topic, i, focus, db, uid)
            report["live"].append(STAGES[i])
        with closing(sqlite3.connect(db.as_uri()+"?mode=ro", uri=True)) as c:
            require(c.execute("select count(*) from attempts where student_id=?", (uid,)).fetchone() == (2,),
                    "passive navigation recorded extra answers")
    finally:
        ctx.close()
    product_recovery(browser, base, db, wire, report)
    report["stage"] = STAGES[6]
    rapid_fraction(browser, base, db, wire)
    report["live"].append(STAGES[6])
    report["stage"] = STAGES[7]
    completed_prerequisite(browser, base, db, wire)
    report["live"].append(STAGES[7])
    for i,(topic,kp,focus) in enumerate([("arith.factor.multiple",1,"inclusive_multiple"),
                                        ("arith.factor.multiple",2,"multiple_list"),
                                        ("arith.factor.find",1,"square_factors")],8):
        report["stage"] = STAGES[i]
        focused_retry(browser, base, db, wire, topic, kp, focus)
        report["live"].append(STAGES[i])


def comparison_symbol_guard(browser, base, db, wire):
    """Real MathLive >< and >7 stay ungraded on screen and fail closed on direct API submit."""
    from playwright.sync_api import expect
    topic = "frac.ops.compare"
    token, uid, state = learner(base, db, wire)
    item = wire(f"lessons/{topic}/practice?count=1&kp_ordinal=1", token)["questions"][0]
    question = item["question"]
    fracs = re.findall(r"\\frac\{(\d+)\}\{(\d+)\}", question)
    require(len(fracs) == 2, "missing two fractions in compare prompt: " + question)
    (a_num, a_den), (b_num, b_den) = ((int(n), int(d)) for n, d in fracs)
    left, right = a_num * b_den, b_num * a_den
    expected = "<" if left < right else ">" if left > right else "="
    bookmark(wire, token, topic, 1, item)

    with browser.new_context(storage_state=state, viewport={"width": 1280, "height": 844}) as ctx:
        ctx.set_default_timeout(10000)
        page = ctx.new_page()
        endpoint = base + "/api/study/answer"
        posts = []
        page.on("request", lambda req: posts.append(req.post_data_json["answer"])
                if req.method == "POST" and req.url == endpoint else None)
        page.goto(base + "/learn?concept=" + topic)
        field = page.locator("math-field:visible").last
        expect(field).to_be_visible()
        check = page.get_by_role("button", name="Check", exact=True)
        cue = page.get_by_text("Enter one comparison symbol only: <, = or >.", exact=True)
        blank = page.get_by_role("img", name="blank", exact=True).last
        expect(blank).to_be_visible()
        equation = blank.locator("xpath=..")
        require(equation.locator("math mfrac mn").all_text_contents() == [n for pair in fracs for n in pair]
                and not equation.locator("math mphantom, math mo").count(),
                "unanswered comparison must have two intact fractions and no hidden relation")
        for bad in ("><", ">7"):
            field.click()
            expect(field).to_be_focused()
            page.keyboard.press("Control+a")
            page.keyboard.press("Backspace")
            page.keyboard.type(bad)
            expect(cue).not_to_be_visible()
            require(field.evaluate("e => e.getValue('plain-text').replace(/\\s+/g, '')") == bad,
                    f"editor did not hold {bad!r}")
            check.click()
            expect(cue).to_be_visible()
            require(not posts, f"mixed/suffixed comparison {bad!r} was submitted")
        with closing(sqlite3.connect(db.as_uri()+"?mode=ro", uri=True)) as c:
            require(c.execute("select count(*) from attempts where student_id=?", (uid,)).fetchone() == (0,),
                    "blocked comparison input recorded an attempt")
        field.click()
        expect(field).to_be_focused()
        page.keyboard.press("Control+a")
        page.keyboard.press("Backspace")
        page.keyboard.type(expected)
        expect(cue).not_to_be_visible()
        require(field.evaluate("e => e.getValue('plain-text').replace(/\\s+/g, '')") == expected,
                f"editor did not hold {expected!r}")
        with page.expect_response(endpoint) as reply:
            check.click()
        require(posts == [expected] and reply.value.status == 200 and reply.value.json()["correct"] is True,
                "valid single comparison symbol failed")
        with closing(sqlite3.connect(db.as_uri()+"?mode=ro", uri=True)) as c:
            saved = c.execute("select question,answer,correct,source from attempts where student_id=?", (uid,)).fetchall()
        require(saved == [(question, expected, 1, "practice")], "comparison record mismatch")

    # Authoritative server check bypassing the UI: mixed symbol and suffix must never earn credit.
    for idx, suffix in enumerate(("<", "7"), 1):
        fresh = wire(f"lessons/{topic}/practice?count=1&kp_ordinal=1", token)["questions"][0]
        q_fresh = fresh["question"]
        f2 = re.findall(r"\\frac\{(\d+)\}\{(\d+)\}", q_fresh)
        require(len(f2) == 2, "missing two fractions in server compare control")
        (n1, d1), (n2, d2) = ((int(n), int(d)) for n, d in f2)
        exp_fresh = "<" if n1 * d2 < n2 * d1 else ">" if n1 * d2 > n2 * d1 else "="
        bad_payload = exp_fresh + (">" if suffix == "<" and exp_fresh == "<" else suffix)
        res = wire("study/answer", token, {
            "concept_id": topic, "question": q_fresh, "answer": bad_payload,
            "elapsed": 3, "submission_id": f"cmp-guard-{idx}",
        })
        require(res.get("correct") is False, f"authoritative grader awarded false credit for {bad_payload!r}")
    with closing(sqlite3.connect(db.as_uri()+"?mode=ro", uri=True)) as c:
        rows = c.execute("select correct from attempts where student_id=? order by id asc", (uid,)).fetchall()
    require(rows == [(1,), (0,), (0,)], "server false-credit control SQLite mismatch")


def choice_focus_recovery(browser, base, db, wire):
    """Choice prompts hold logical focus on entry, Pause/Resume, reload and Next without stealing edits."""
    from playwright.sync_api import expect

    def snapshot(card):
        return card.evaluate("""card => {
            const a = document.activeElement
            const btns = Array.from(card.querySelectorAll('button[aria-pressed]'))
                .filter(b => !/read aloud|stop reading/i.test(b.innerText))
            const selected = btns.filter(b => b.getAttribute('aria-pressed') === 'true')
                .map(b => b.innerText.trim())
            const readBtns = Array.from(card.querySelectorAll('button'))
                .filter(b => /read aloud|stop reading/i.test(b.innerText))
            return {
                inCard: a === card || card.contains(a),
                tag: a ? a.tagName : 'NONE',
                activeText: a ? (a.innerText || '').trim() : '',
                choiceCount: btns.length,
                selected,
                readCount: readBtns.length,
            }
        }""")

    def wait_card_focus(card, label):
        deadline = time.monotonic() + 5
        snap = snapshot(card)
        while not snap["inCard"] and time.monotonic() < deadline:
            card.page.wait_for_timeout(40)
            snap = snapshot(card)
        require(snap["inCard"], f"{label}: focus stranded outside Starting check card ({snap['tag']})")
        return snap

    def count_rows(uid):
        with closing(sqlite3.connect(db.as_uri()+"?mode=ro", uri=True)) as c:
            return c.execute("select count(*) from attempts where student_id=?", (uid,)).fetchone()[0]

    for width in (390, 1280):
        guest = wire("auth/guest", body={"name": "Guest"})
        uid, tok = guest["student_id"], guest["token"]
        diag = wire("goal/diagnostic", tok, {"concept_ids": ["arith.dec.compare"]})
        sid = diag["session_id"]
        saved_place = json.dumps({"sid": sid, "step": "diagnostic", "at": int(time.time() * 1000)})
        state = {"cookies": [], "origins": [{"origin": base, "localStorage": [
            {"name": "mathua_guest_id", "value": uid},
            {"name": "mathua_guest_token", "value": tok},
            {"name": "mathua_family_placement:" + uid, "value": saved_place},
        ]}]}
        with browser.new_context(storage_state=state, viewport={"width": width, "height": 844}) as ctx:
            ctx.set_default_timeout(10000)
            page = ctx.new_page()
            card = page.get_by_role("region", name="Starting check", exact=True)
            check = card.get_by_role("button", name="Check answer", exact=True)
            choice_btns = card.locator("button[aria-pressed]").filter(has_not_text=re.compile(r"read aloud|stop reading", re.I))

            # Entry: logical focus inside card, zero pre-selected choices, Read aloud off, 0 attempts.
            page.goto(base + "/onboard?resume=1")
            check.wait_for()
            entry = wait_card_focus(card, f"entry at {width}")
            require(entry["choiceCount"] >= 3 and entry["selected"] == [] and entry["readCount"] == 0,
                    f"unexpected entry choice state at {width}: {entry}")
            require(count_rows(uid) == 0, "entry recorded an attempt")

            # Deliberate edit: clicking choice A keeps focus on choice A (not stolen) with 0 attempts.
            choice_btns.nth(0).click()
            expect(choice_btns.nth(0)).to_have_attribute("aria-pressed", "true")
            page.wait_for_timeout(250)
            edited = snapshot(card)
            first_choice = edited["selected"][0] if edited["selected"] else ""
            require(edited["inCard"] and edited["tag"] == "BUTTON" and first_choice
                    and edited["activeText"] == first_choice,
                    f"deliberate choice focus stolen at {width}: {edited}")
            require(count_rows(uid) == 0, "choice tap scored an attempt")

            # Pause -> Resume: saved choice survives and focus returns inside card with 0 attempts.
            page.get_by_role("button", name="Pause check", exact=True).click()
            resume = page.get_by_role("button", name="Resume", exact=True)
            resume.wait_for()
            resume.click()
            check.wait_for()
            resumed = wait_card_focus(card, f"pause-resume at {width}")
            require(resumed["selected"] == [first_choice] and resumed["readCount"] == 0,
                    f"pause-resume lost saved choice at {width}: {resumed}")
            require(count_rows(uid) == 0, "pause-resume scored an attempt")

            # Reload: saved choice survives and focus returns inside card with 0 attempts.
            page.reload()
            deadline = time.monotonic() + 8
            while not check.is_visible() and not resume.is_visible():
                require(time.monotonic() < deadline, f"reload did not reach check or resume at {width}")
                page.wait_for_timeout(40)
            if resume.is_visible():
                resume.click()
            check.wait_for()
            reloaded = wait_card_focus(card, f"reload at {width}")
            require(reloaded["selected"] == [first_choice] and reloaded["readCount"] == 0,
                    f"reload lost saved choice at {width}: {reloaded}")
            require(count_rows(uid) == 0, "reload scored an attempt")

            # Deliberate second edit after reload: switch to choice B and confirm focus stays there.
            choice_btns.nth(1).click()
            expect(choice_btns.nth(1)).to_have_attribute("aria-pressed", "true")
            expect(choice_btns.nth(0)).to_have_attribute("aria-pressed", "false")
            page.wait_for_timeout(250)
            edited2 = snapshot(card)
            second_choice = edited2["selected"][0] if edited2["selected"] else ""
            require(edited2["inCard"] and edited2["tag"] == "BUTTON" and second_choice
                    and second_choice != first_choice and edited2["activeText"] == second_choice,
                    f"second deliberate choice focus stolen at {width}: {edited2}")
            require(count_rows(uid) == 0, "second choice tap scored an attempt")

            # Submit once, then keyboard Next (Enter) returns logical focus inside card on next item.
            with page.expect_response(lambda r: urlsplit(r.url).path == "/api/goal/diagnostic/answer") as post:
                check.click()
            require(post.value.status == 200 and count_rows(uid) == 1, "expected one saved diagnostic answer")
            nxt = page.get_by_role("button", name=re.compile(r"^Next"))
            nxt.wait_for()
            nxt.focus()
            expect(nxt).to_be_focused()
            page.keyboard.press("Enter")
            check.wait_for()
            after_next = wait_card_focus(card, f"next at {width}")
            require(after_next["choiceCount"] >= 3 and after_next["selected"] == [] and after_next["readCount"] == 0,
                    f"next prompt carried selection, lost choices or showed Read aloud at {width}: {after_next}")
            require(count_rows(uid) == 1, "Next added an extra attempt")


def lantern_followup_handoff(browser, base, db, wire, password, folder):
    """One clue and one correction yield distinct split-rows then story follow-ups with parent/export/Sky parity."""
    from playwright.sync_api import expect
    tok, uid, state = learner(base, db, wire)
    with closing(sqlite3.connect(db)) as c, c:
        c.execute("delete from concept_progress where student_id=? and concept_id in ('arith.mult.double','arith.mult.area_model')", (uid,))
        c.execute("insert into server_sessions(kind,key,value) values('study_lantern',?,?)", (uid, '{"step":"done"}'))

    def records():
        with closing(sqlite3.connect(db.as_uri()+"?mode=ro", uri=True)) as c:
            return c.execute("select answer,correct,source from attempts where student_id=? and concept_id='arith.mult.double' order by rowid", (uid,)).fetchall()

    def verify_parent_and_export(ctx, idx, want_lines):
        before = records()
        p = ctx.new_page()
        p.goto(base + "/family")
        p.locator("[name=username]").fill("localparent")
        p.locator("[name=password]").fill(password)
        for label in ("Open parent access", "Open learning report", "Show supporting work"):
            p.get_by_role("button", name=label, exact=True).click()
        dl_btn = p.get_by_role("button", name="Download report", exact=True)
        dl_btn.wait_for()
        screen = p.locator("body").inner_text()
        for line in want_lines:
            require(line in screen, f"Lantern parent screen stage {idx} missing {line!r}")
        with p.expect_download() as dl:
            dl_btn.click()
        out = folder / f"lantern-handoff-{idx}.html"
        dl.value.save_as(out)
        q = ctx.new_page()
        q.goto(out.as_uri())
        paper = q.locator("body").inner_text()
        for line in want_lines:
            require(line in paper, f"Lantern exported HTML stage {idx} missing {line!r}")
        p.close()
        q.close()
        require(records() == before, f"visiting parent report stage {idx} mutated attempts")

    with browser.new_context(storage_state=state, viewport={"width": 390, "height": 844}) as ctx:
        ctx.set_default_timeout(10000)

        def submit_check(page, check):
            with page.expect_response(lambda r: urlsplit(r.url).path == "/api/quiz/answer") as post:
                check.get_by_role("button", name="Check answer", exact=True).click()
            require(post.value.status == 200, "Lantern check submission failed")

        def solve_split(page, check, ones, take_clue):
            expect(check.get_by_text(re.compile(f"5 rows of {20+ones} lights"))).to_be_visible()
            pattern = re.compile(fr"(?=.*(?:5 × 20|20 × 5))(?=.*(?:5 × {ones}|{ones} × 5))")
            if take_clue:
                check.get_by_role("radio", name=pattern).check()
                check.get_by_role("textbox", name=re.compile(r"5 × 20|20 × 5")).fill("100")
                check.get_by_role("button", name=re.compile(r"Need a clue")).click()
                expect(check).to_contain_text(re.compile(r"unscored practice", re.I))
            check.get_by_role("radio", name=pattern).check()
            for x in (20, ones):
                check.get_by_role("textbox", name=re.compile(fr"5 × {x}|{x} × 5")).fill(str(x * 5))
            submit_check(page, check)

        # Initial 3-part check: calc 92 right, reasoning clue, application miss 142 -> story cue -> 154 correction.
        page = ctx.new_page()
        check = page.get_by_role("region", name="Lantern check")
        page.goto(base + "/learn?concept=arith.mult.double")
        take_check = page.get_by_role("link", name="Take lesson check")
        take_check.wait_for()
        require(page.get_by_role("button", name=re.compile(r"^(Read aloud|Stop reading)$")).count() == 0,
                "Read aloud appeared by default on Lantern")
        take_check.click()
        check.get_by_role("button", name="Start check", exact=True).click()
        check.get_by_role("button", name="Check answer", exact=True).wait_for()
        expect(check.get_by_text("4 × 23 = ?", exact=True)).to_be_visible()
        check.get_by_role("textbox").fill("92")
        submit_check(page, check)
        solve_split(page, check, 6, take_clue=True)
        expect(check).to_contain_text("7 trays")
        require("extra 2" not in check.inner_text(), "story coaching leaked before miss verdict")
        check.get_by_role("textbox").fill("142")
        submit_check(page, check)
        expect(check).to_contain_text(re.compile(r"unscored practice", re.I))
        expect(check).to_contain_text("Each tray has 20 and 2 more. How many trays have those extra 2?")
        require("154" not in check.inner_text(), "story coaching leaked answer 154")
        check.get_by_role("textbox").fill("154")
        submit_check(page, check)
        expect(check.get_by_role("heading", name="Check complete")).to_be_visible()

        # Stage 0: Home names split-rows follow-up; SQLite has 2 independent rows (1/2); Sky 0 stars; parent/HTML match.
        require(records() == [("92", 1, "quiz"), ("142", 0, "quiz")], f"clue/correction altered independent rows: {records()}")
        require(wire("grade4/sky", tok)["lit_stars"] == 0, "incomplete Lantern lit a star")
        page.goto(base + "/learn")
        home = page.get_by_role("region", name="Next up")
        expect(home.get_by_role("heading")).to_have_text("Try a fresh split-rows check")
        expect(home).to_contain_text("You solved a calculation on your own.")
        verify_parent_and_export(ctx, 0, ("1 of 2 correct independently", "1 with a clue · 1 corrected",
                                          "matching each part of a split to its count"))
        home.get_by_role("link", name="Start fresh check", exact=True).click()
        check.get_by_role("button", name="Start check", exact=True).click()
        check.get_by_role("button", name="Check answer", exact=True).wait_for()
        solve_split(page, check, 4, take_clue=False)
        expect(check.get_by_role("heading", name="Check complete")).to_be_visible()

        # Stage 1: Home transitions to story-problem follow-up; SQLite 3 rows (2/3); Sky 0 stars; parent/HTML match.
        rows1 = records()
        require(len(rows1) == 3 and rows1[:2] == [("92", 1, "quiz"), ("142", 0, "quiz")] and rows1[2][1:] == (1, "quiz"),
                f"unexpected stage 1 Lantern rows: {rows1}")
        require(wire("grade4/sky", tok)["lit_stars"] == 0, "partial follow-up lit a star prematurely")
        page.goto(base + "/learn")
        expect(home.get_by_role("heading")).to_have_text("Try a fresh story-problem check")
        expect(home).to_contain_text("You showed how to split the rows.")
        verify_parent_and_export(ctx, 1, ("2 of 3 correct independently", "1 with a clue · 1 corrected",
                                          "solving a story problem"))
        home.get_by_role("link", name="Start fresh check", exact=True).click()
        check.get_by_role("button", name="Start check", exact=True).click()
        check.get_by_role("button", name="Check answer", exact=True).wait_for()
        expect(check).to_contain_text("8 trays")
        check.get_by_role("textbox").fill("176")
        submit_check(page, check)
        expect(check.get_by_role("heading", name="Check complete")).to_be_visible()

        # Stage 2: Home clears follow-up; SQLite 4 rows (3/4); Sky lights 1 star; parent/HTML match.
        rows2 = records()
        require(len(rows2) == 4 and rows2[3] == ("176", 1, "quiz") and sum(r[1] for r in rows2) == 3,
                f"unexpected final Lantern rows: {rows2}")
        require(wire("grade4/sky", tok)["lit_stars"] == 1, "verified 3-skill Lantern did not light 1 star")
        page.goto(base + "/learn")
        expect(home.get_by_role("link", name="Start fresh check", exact=True)).to_have_count(0)
        verify_parent_and_export(ctx, 2, ("3 of 4 correct independently", "1 with a clue · 1 corrected"))
        page.close()


def run_interactions(browser, base, db, wire, report):
    # Eight isolated learners (8 authLimiter hits <= burst 10).
    cases = (plot_correction, later_prerequisite, readable_navigation, warmup_target,
             unfinished_remainder, comparison_symbol_guard)
    for i, run_case in enumerate(cases, 11):
        report["stage"] = STAGES[i]
        run_case(browser,base,db,wire)
        report["live"].append(STAGES[i])


def protractor_recovery(browser, base, db, wire):
    """The same tool must be usable on an ordinary retry, including after reload."""
    from playwright.sync_api import expect

    concept = "geo.basic.angle_measure"

    def turn(control, value):
        start = int(control.input_value())
        key = "ArrowRight" if start < value else "ArrowLeft"
        for _ in range(abs(start-value)//5):
            control.press(key)
        expect(control).to_have_value(str(value))

    def answer(page, question, sketch, correct):
        if sketch:
            target = int(re.search(r"sketch an angle of (\d+)", question).group(1))
            value = target if correct else target+5 if target < 175 else target-5
            ray = page.locator("#protractor-sketch-slider:enabled").last
            # Make a definite edit even when the requested ray is at its initial angle.
            if int(ray.input_value()) == value:
                ray.press("ArrowLeft" if value > 5 else "ArrowRight")
            turn(ray, value)
            expect(ray).to_have_attribute("aria-valuetext", f"{value} degrees")
        else:
            a, b = map(int, re.search(r"\[protractor:(\d+),(\d+)\]", question).groups())
            value = b-a if correct else b
            scale = page.locator("#protractor-slider:enabled").last
            # Before aligning, expose the two marks, not their difference.
            expect(scale).to_have_attribute("aria-valuetext", f"Protractor at 0°, first ray at {a}° mark, second ray at {b}° mark")
            turn(scale, a)
            expect(scale).to_have_attribute("aria-valuetext", f"Protractor at {a}°, first ray at 0° mark (aligned), second ray at {b-a}° mark")
            box = page.locator('input[aria-label="Your answer"]:visible,math-field:visible').last
            box.click()
            page.keyboard.type(str(value), delay=40)
        with page.expect_response(lambda r: urlsplit(r.url).path == "/api/study/answer") as sent:
            page.get_by_role("button", name="Check", exact=True).last.click()
        request = sent.value.request.post_data_json
        require(sent.value.status == 200 and request["question"] == question
                and request["answer"] == str(value) and sent.value.json()["correct"] is correct,
                "protractor disagrees with the submitted answer or verdict")
        return str(value)

    for sketch, width in [(True, 390), (False, 1280)]:
        token, uid, state = learner(base, db, wire)
        prefix = "Use the protractor to " + ("sketch" if sketch else "measure")
        role = "sketch_protractor" if sketch else "measure_protractor"
        for _ in range(4):
            batch = wire(f"lessons/{concept}/practice?kp_ordinal=1&count=10", token)["questions"]
            first = next((q for q in batch if q["question"].startswith(prefix)), None)
            if first:
                break
        require(first, "protractor control not reached")
        bookmark(wire, token, concept, 1, first)
        with browser.new_context(storage_state=state, viewport={"width":width, "height":844}) as ctx:
            page = ctx.new_page()
            page.set_default_timeout(10000)
            page.goto(base+"/learn?concept="+concept)
            question = first["question"]
            rows = []
            for correct in (False, True):
                if correct:
                    page.reload()
                    if not sketch:
                        # Both measures have the same printed stem. Reopen
                        # the submitted rays separately from the new scale.
                        original = re.search(r"\[protractor:(\d+),", first["question"]).group(1)
                        prior = page.get_by_role("slider", name="Rotate protractor for the checked angle")
                        expect(prior).to_have_value(original)
                        expect(page.locator("#protractor-slider")).to_have_count(1)
                value = answer(page, question, sketch, correct)
                rows.append((question, value, int(correct), "practice"))
                deadline = time.monotonic() + 5
                while True:
                    saved = wire(STATE+"?concept="+concept, token).get("state") or {}
                    following = (saved.get("pending_question") or {}).get("question")
                    if following and following != question:
                        break
                    require(time.monotonic() < deadline, "protractor retry did not reach durable storage")
                    page.wait_for_timeout(100)
                if correct:
                    require(not saved.get("retry_focus") and saved["consecutive"] == 1,
                            "recovered protractor did not return to ordinary practice")
                else:
                    require(saved.get("retry_focus") == role and following.startswith(prefix),
                            "protractor miss did not get a fresh question on the same tool")
                question = following
            with closing(sqlite3.connect(db.as_uri()+"?mode=ro", uri=True)) as c:
                actual = c.execute("select question,answer,correct,source from attempts where student_id=? order by id",
                                   (uid,)).fetchall()
            require(actual == rows, "protractor evidence changed across reload")


def short_round_contrast_and_reload(browser, base, db, wire):
    """Short rounds must exercise both place/division facets through Check and reload."""
    from playwright.sync_api import expect

    token, uid, state = learner(base, db, wire)
    with browser.new_context(storage_state=state, viewport={"width": 390, "height": 844}) as ctx:
        page = ctx.new_page()
        page.set_default_timeout(12000)

        # 1. Place value to hundreds KP 1 (G22a): miss tens digit -> exact place_hundreds_tens retry survives reload -> answer tens right -> place_contrast serves hundreds digit -> finishes in 3 attempts (0, 1, 1).
        place_cid = "arith.place.hundreds"
        tens_item = None
        for _ in range(6):
            batch = wire(f"lessons/{place_cid}/practice?kp_ordinal=1&count=12", token)["questions"]
            for q in batch:
                m = re.search(r"In the number (\d+), what is the value of the digit (\d+)\?", q["question"])
                if m and (int(m.group(1)) // 10) % 10 == int(m.group(2)) and int(m.group(2)) > 0:
                    tens_item = (q, m.group(2))
                    break
            if tens_item:
                break
        require(tens_item is not None, "place hundreds tens-digit control not reached")
        bookmark(wire, token, place_cid, 1, tens_item[0])
        page.goto(base + "/learn?concept=" + place_cid)
        expect(page.get_by_text(tens_item[0]["question"], exact=True).first).to_be_visible()
        # Enter the bare digit (e.g. 3 instead of 30) to trigger exact tens-place retry.
        page.get_by_role("textbox", name="Your answer", exact=True).fill(tens_item[1])
        with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{place_cid}/practice" and
                                  parse_qs(urlsplit(r.url).query).get("focus") == ["place_hundreds_tens"]) as got_tens_retry:
            page.get_by_role("button", name="Check", exact=True).click()
        require(got_tens_retry.value.status == 200, "place_hundreds_tens retry refused")
        tens_retry = got_tens_retry.value.json()["questions"][0]["question"]
        mt = re.search(r"In the number (\d+), what is the value of the digit (\d+)\?", tens_retry)
        require(mt is not None and tens_retry != tens_item[0]["question"] and (int(mt.group(1)) // 10) % 10 == int(mt.group(2)),
                f"place_hundreds_tens did not serve a fresh tens digit: {tens_retry}")
        deadline = time.monotonic() + 5
        while True:
            st = wire(STATE + "?concept=" + place_cid, token).get("state") or {}
            if st.get("retry_focus") == "place_hundreds_tens" and (st.get("pending_question") or {}).get("question") == tens_retry:
                break
            require(time.monotonic() < deadline, "place_hundreds_tens retry did not reach durable storage")
            page.wait_for_timeout(100)
        page.reload()
        expect(page.get_by_text(tens_retry, exact=True).first).to_be_visible()
        page.get_by_role("textbox", name="Your answer", exact=True).fill(str(int(mt.group(2)) * 10))
        with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{place_cid}/practice" and
                                  parse_qs(urlsplit(r.url).query).get("focus") == ["place_contrast"]) as got_place:
            page.get_by_role("button", name="Check", exact=True).click()
        require(got_place.value.status == 200, "place_contrast request refused")
        next_place = got_place.value.json()["questions"][0]["question"]
        m2 = re.search(r"In the number (\d+), what is the value of the digit (\d+)\?", next_place)
        require(m2 is not None and int(m2.group(1)) // 100 == int(m2.group(2)),
                f"place_contrast did not serve hundreds digit: {next_place}")
        expect(page.get_by_text(next_place, exact=True).first).to_be_visible()
        page.get_by_role("textbox", name="Your answer", exact=True).fill(str(int(m2.group(2)) * 100))
        page.get_by_role("button", name="Check", exact=True).click()
        expect(page.get_by_role("region", name="Lesson complete")).to_be_visible()

        # 2. Division concept KP 1 -> KP 2 (G23a): sharing unit miss -> fresh sharing unit retry ->
        # shift first miss back 24 hours (prior-day) and reload -> restored correction stays in
        # exclude on div_contrast -> complete Section 1 and follow through Section 2 grouping
        # numeric calculation, verifying Section 1 facts never return as numeric tasks across meanings.
        div_cid = "arith.div.concept"
        unit_item = None
        for _ in range(4):
            batch = wire(f"lessons/{div_cid}/practice?kp_ordinal=1&count=12", token)["questions"]
            for q in batch:
                m = re.search(r"We have (\d+) lights shared equally among (\d+) rows\. What does \d+ ÷ \d+ = (\d+) count\?", q["question"])
                if m:
                    unit_item = (q, (int(m.group(1)), int(m.group(2))), int(m.group(3)))
                    break
            if unit_item:
                break
        require(unit_item is not None, "division sharing unit control not reached")
        q1_text, q1_pair, q1_quot = unit_item[0]["question"], unit_item[1], unit_item[2]
        wrong_letter = next(k for k, label in choices(q1_text).items() if "rows of lights" in label)
        bookmark(wire, token, div_cid, 1, unit_item[0])
        page.goto(base + "/learn?concept=" + div_cid)
        expect(page.get_by_text(q1_text.splitlines()[0], exact=True).first).to_be_visible()
        page.get_by_role("textbox", name="Your answer", exact=True).fill(wrong_letter)
        with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{div_cid}/practice" and
                                  parse_qs(urlsplit(r.url).query).get("focus") == ["div_sharing_unit"]) as got_retry:
            page.get_by_role("button", name="Check", exact=True).click()
        require(got_retry.value.status == 200, "div_sharing_unit retry refused")
        retry_q = got_retry.value.json()["questions"][0]["question"]
        rm = re.search(r"We have (\d+) lights shared equally among (\d+) rows\. What does \d+ ÷ \d+ = (\d+) count\?", retry_q)
        require(rm is not None and int(rm.group(3)) != q1_quot and (int(rm.group(1)), int(rm.group(2))) != q1_pair,
                f"division sharing unit retry lost unit form or repeated quotient {q1_quot}: {retry_q}")
        q2_pair, q2_quot = (int(rm.group(1)), int(rm.group(2))), int(rm.group(3))
        deadline = time.monotonic() + 5
        while True:
            st = wire(STATE + "?concept=" + div_cid, token).get("state") or {}
            if st.get("retry_focus") == "div_sharing_unit" and (st.get("pending_question") or {}).get("question") == retry_q:
                break
            require(time.monotonic() < deadline, "division unit retry did not reach durable storage")
            page.wait_for_timeout(100)
        # Shift only the first synthetic miss back 24 hours (prior local day) before reload.
        yesterday = (dt.datetime.now(dt.timezone.utc) - dt.timedelta(days=1)).strftime("%Y-%m-%dT%H:%M:%SZ")
        with closing(sqlite3.connect(db)) as c, c:
            cur = c.execute("UPDATE attempts SET timestamp=? WHERE student_id=? AND concept_id=? AND correct=0",
                            (yesterday, uid, div_cid))
            require(cur.rowcount == 1, f"expected 1 shifted prior-day division miss, updated {cur.rowcount}")
        page.reload()
        expect(page.get_by_text(retry_q.splitlines()[0], exact=True).first).to_be_visible()
        expect(page.get_by_text(q1_text.splitlines()[0], exact=True).first).to_be_visible()
        right_letter = next(k for k, label in choices(retry_q).items() if "lights per row" in label)
        page.get_by_role("textbox", name="Your answer", exact=True).fill(right_letter)
        with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{div_cid}/practice" and
                                  parse_qs(urlsplit(r.url).query).get("focus") == ["div_contrast"]) as got_calc:
            page.get_by_role("button", name="Check", exact=True).click()
        require(got_calc.value.status == 200, "div_contrast request refused")
        contrast_excludes = parse_qs(urlsplit(got_calc.value.url).query).get("exclude", [])
        require(q1_text in contrast_excludes, "prior-day restored division correction dropped from div_contrast exclusions")
        calc_q = got_calc.value.json()["questions"][0]["question"]
        cm = re.search(r"We have (\d+) lights shared equally among (\d+) rows\. How many lights are in each row\?", calc_q)
        require(cm is not None and int(cm.group(1)) // int(cm.group(2)) != q2_quot
                and (int(cm.group(1)), int(cm.group(2))) not in (q1_pair, q2_pair),
                f"div_contrast repeated an earlier printed fact or quotient: {calc_q}")
        q3_pair = (int(cm.group(1)), int(cm.group(2)))
        q3_ans = f"{q3_pair[0] // q3_pair[1]} lights in each row"
        expect(page.get_by_text(calc_q, exact=True).first).to_be_visible()
        page.get_by_role("textbox", name="Your answer", exact=True).fill(q3_ans)
        with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{div_cid}/practice" and
                                  parse_qs(urlsplit(r.url).query).get("kp_ordinal") == ["2"]) as got_s2:
            page.get_by_role("button", name="Check", exact=True).click()
        require(got_s2.value.status == 200, "division section 2 request refused")
        s2_excludes = parse_qs(urlsplit(got_s2.value.url).query).get("exclude", [])
        require(q1_text in s2_excludes and calc_q in s2_excludes,
                "section 2 grouping fetch lost Section 1 exclusions")
        s2_first_q = got_s2.value.json()["questions"][0]["question"]

        def answer_grouping_prompt(prompt_text, forbidden_pairs):
            if "What does " in prompt_text:
                expect(page.get_by_text(prompt_text.splitlines()[0], exact=True).first).to_be_visible()
                ans_val = next(k for k, label in choices(prompt_text).items() if "rows of lights" in label)
                return ans_val, False
            gm = re.search(r"We have (\d+) lights\. We put (\d+) lights in each row\. How many rows do we need\?", prompt_text)
            require(gm is not None, f"unexpected section 2 grouping prompt: {prompt_text}")
            pair = (int(gm.group(1)), int(gm.group(2)))
            require(pair not in forbidden_pairs, f"section 2 grouping numeric repeated Section 1 fact {pair}: {prompt_text}")
            expect(page.get_by_text(prompt_text, exact=True).first).to_be_visible()
            return f"{pair[0] // pair[1]} rows of lights", True

        forbidden_s1 = {q1_pair, q2_pair, q3_pair}
        s2_ans1, s2_saw_numeric = answer_grouping_prompt(s2_first_q, forbidden_s1)
        page.get_by_role("textbox", name="Your answer", exact=True).fill(s2_ans1)
        with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{div_cid}/practice" and
                                  parse_qs(urlsplit(r.url).query).get("kp_ordinal") == ["2"] and
                                  parse_qs(urlsplit(r.url).query).get("focus") == ["div_contrast"]) as got_s2_next:
            page.get_by_role("button", name="Check", exact=True).click()
        require(got_s2_next.value.status == 200, "section 2 div_contrast refused")
        s2_second_q = got_s2_next.value.json()["questions"][0]["question"]
        s2_ans2, s2_saw_numeric_2 = answer_grouping_prompt(s2_second_q, forbidden_s1)
        require(s2_saw_numeric or s2_saw_numeric_2, "section 2 never served a grouping numeric calculation")
        page.get_by_role("textbox", name="Your answer", exact=True).fill(s2_ans2)
        page.get_by_role("button", name="Check", exact=True).click()
        expect(page.get_by_role("region", name="Lesson complete")).to_be_visible()

        # Verify across 40 live Section 2 draws that excluding q1_text blocks q1_pair on grouping numeric prompts.
        q1_enc = quote(q1_text, safe="")
        for seed in range(1400, 1440):
            qs = wire(f"lessons/{div_cid}/practice?kp_ordinal=2&count=3&seed={seed}&exclude={q1_enc}", token)["questions"]
            for q in qs:
                if "What does " in q["question"]:
                    continue
                gm = re.search(r"We have (\d+) lights\. We put (\d+) lights in each row\.", q["question"])
                require(gm is not None and (int(gm.group(1)), int(gm.group(2))) != q1_pair,
                        f"live grouping numeric repeated excluded Section 1 fact {q1_pair}: {q['question']}")

        # 3. Place value to thousands assessment-to-practice handoff (PV-01 & PV-03):
        # a missed tens-digit quiz item (KP 1) and missed 2-place ratio review item
        # (KP 2, 6,268) each open their own section (with no injected focus) on a
        # fresh matching task, survive reload, exercise an in-lesson KP 2 miss ->
        # exact ratio-100 retry across reload -> non-100 contrast -> Lesson complete.
        def ratio_from_question(q_text):
            m_same = re.search(r"Compare the two (\d)s in ([\d,]+)\. How many times", q_text)
            if m_same:
                d, digits = m_same.group(1), m_same.group(2).replace(",", "")
                pos = [i for i, ch in enumerate(digits) if ch == d]
                require(len(pos) == 2, f"unexpected repeated digit prompt: {q_text}")
                return 10 ** (pos[1] - pos[0])
            m_pair = re.search(r"Compare the digit (\d) in ([\d,]+) and in ([\d,]+)\. How many times", q_text)
            if m_pair:
                d = m_pair.group(1)
                a_digs, b_digs = m_pair.group(2).replace(",", ""), m_pair.group(3).replace(",", "")
                p1 = len(a_digs) - 1 - a_digs.index(d)
                p2 = len(b_digs) - 1 - b_digs.index(d)
                require(p1 > p2, f"unexpected pair prompt: {q_text}")
                return 10 ** (p1 - p2)
            return None

        pv_cid = "arith.place.thousands"
        pv_missed_q = "In the number 1,297, what is the value of the digit 9?"
        pv_missed_ratio = "Compare the two 6s in 6,268. How many times as great is the value of the 6 on the left as the value of the 6 on the right? (enter a number)"
        pv_ts_rev = (dt.datetime.now().astimezone() - dt.timedelta(minutes=3)).isoformat(timespec="seconds")
        pv_ts = (dt.datetime.now().astimezone() - dt.timedelta(minutes=2)).isoformat(timespec="seconds")
        with closing(sqlite3.connect(db)) as c, c:
            row = c.execute("select session_id from attempts where student_id=? limit 1", (uid,)).fetchone()
            require(row is not None, "missing prior session for PV-01/PV-03 attempts")
            c.execute("""INSERT INTO attempts
                (session_id, student_id, concept_id, answer, expected,
                 correct, elapsed_seconds, timestamp, question, source, explanation, difficulty)
                VALUES (?, ?, ?, '10', '100', 0, 5, ?, ?, 'review',
                 'In 6,268, 6,000 / 60 = 100 times as great.', 0.4)""",
                (row[0], uid, pv_cid, pv_ts_rev, pv_missed_ratio))
            c.execute("""INSERT INTO attempts
                (session_id, student_id, concept_id, answer, expected,
                 correct, elapsed_seconds, timestamp, question, source, explanation, difficulty)
                VALUES (?, ?, ?, '9', '90', 0, 5, ?, ?, 'quiz',
                 'In 1,297, the digit 9 sits in the tens place, so its value is 9 x 10 = 90.', 0.4)""",
                (row[0], uid, pv_cid, pv_ts, pv_missed_q))
        with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{pv_cid}/practice" and
                                  parse_qs(urlsplit(r.url).query).get("kp_ordinal") == ["1"]) as got_pv_open:
            page.goto(base + "/learn?concept=" + pv_cid)
        require(got_pv_open.value.status == 200, "PV-01 initial practice request refused")
        require("focus" not in parse_qs(urlsplit(got_pv_open.value.url).query),
                f"PV-01 opener unexpectedly injected focus: {got_pv_open.value.url}")
        pv_first = got_pv_open.value.json()["questions"][0]["question"]
        mp1 = re.search(r"In the number ([\d,]+), what is the value of the digit (\d+)\?", pv_first)
        require(mp1 is not None and pv_first != pv_missed_q and (int(mp1.group(1).replace(",", "")) // 10) % 10 == int(mp1.group(2)),
                f"PV-01 opener did not serve a fresh tens digit: {pv_first}")
        page.get_by_role("button", name=re.compile(r"^(Practice again|Try it|Next) →$")).click()
        expect(page.get_by_text(pv_first, exact=True).first).to_be_visible()
        deadline = time.monotonic() + 5
        while True:
            st = wire(STATE + "?concept=" + pv_cid, token).get("state") or {}
            if (st.get("pending_question") or {}).get("question") == pv_first:
                break
            require(time.monotonic() < deadline, "PV-01 tens opener did not reach durable storage")
            page.wait_for_timeout(100)
        page.reload()
        expect(page.get_by_text(pv_first, exact=True).first).to_be_visible()
        page.get_by_role("textbox", name="Your answer", exact=True).fill(str(int(mp1.group(2)) * 10))
        with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{pv_cid}/practice" and
                                  parse_qs(urlsplit(r.url).query).get("focus") == ["place_contrast"]) as got_pv_contrast:
            page.get_by_role("button", name="Check", exact=True).click()
        require(got_pv_contrast.value.status == 200, "PV-01 place_contrast request refused")
        pv_second = got_pv_contrast.value.json()["questions"][0]["question"]
        mp2 = re.search(r"In the number ([\d,]+), what is the value of the digit (\d+)\?", pv_second)
        require(mp2 is not None and int(mp2.group(1).replace(",", "")) // 1000 == int(mp2.group(2)),
                f"PV-01 place_contrast did not serve thousands digit: {pv_second}")
        expect(page.get_by_text(pv_second, exact=True).first).to_be_visible()
        page.get_by_role("textbox", name="Your answer", exact=True).fill(str(int(mp2.group(2)) * 1000))
        with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{pv_cid}/practice" and
                                  parse_qs(urlsplit(r.url).query).get("kp_ordinal") == ["2"]) as got_pv_s2:
            page.get_by_role("button", name="Check", exact=True).click()
        require(got_pv_s2.value.status == 200, "PV-03 section 2 request refused")
        require("focus" not in parse_qs(urlsplit(got_pv_s2.value.url).query),
                f"PV-03 section 2 opener unexpectedly injected focus: {got_pv_s2.value.url}")
        pv2_first = got_pv_s2.value.json()["questions"][0]["question"]
        require(pv2_first != pv_missed_ratio and ratio_from_question(pv2_first) == 100,
                f"PV-03 section 2 opener did not serve fresh 2-place comparison: {pv2_first}")
        expect(page.get_by_text(pv2_first, exact=True).first).to_be_visible()
        # Miss the ratio-100 opener with 10 -> exact place_thousands_ratio_100 retry survives reload.
        page.get_by_role("textbox", name="Your answer", exact=True).fill("10")
        with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{pv_cid}/practice" and
                                  parse_qs(urlsplit(r.url).query).get("kp_ordinal") == ["2"] and
                                  parse_qs(urlsplit(r.url).query).get("focus") == ["place_thousands_ratio_100"]) as got_pv2_retry:
            page.get_by_role("button", name="Check", exact=True).click()
        require(got_pv2_retry.value.status == 200, "PV-03 ratio-100 retry refused")
        pv2_retry = got_pv2_retry.value.json()["questions"][0]["question"]
        require(pv2_retry not in (pv_missed_ratio, pv2_first) and ratio_from_question(pv2_retry) == 100,
                f"PV-03 ratio-100 retry did not serve a fresh 2-place comparison: {pv2_retry}")
        deadline = time.monotonic() + 5
        while True:
            st = wire(STATE + "?concept=" + pv_cid, token).get("state") or {}
            if st.get("retry_focus") == "place_thousands_ratio_100" and (st.get("pending_question") or {}).get("question") == pv2_retry:
                break
            require(time.monotonic() < deadline, "PV-03 ratio-100 retry did not reach durable storage")
            page.wait_for_timeout(100)
        page.reload()
        expect(page.get_by_text(pv2_retry, exact=True).first).to_be_visible()
        page.get_by_role("textbox", name="Your answer", exact=True).fill("100")
        with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{pv_cid}/practice" and
                                  parse_qs(urlsplit(r.url).query).get("kp_ordinal") == ["2"] and
                                  parse_qs(urlsplit(r.url).query).get("focus") == ["place_contrast"]) as got_pv2_contrast:
            page.get_by_role("button", name="Check", exact=True).click()
        require(got_pv2_contrast.value.status == 200, "PV-03 place_contrast request refused")
        pv2_contrast = got_pv2_contrast.value.json()["questions"][0]["question"]
        pv2_contrast_ans = ratio_from_question(pv2_contrast)
        require(pv2_contrast_ans in (10, 1000),
                f"PV-03 place_contrast did not serve a non-100 ratio comparison: {pv2_contrast}")
        expect(page.get_by_text(pv2_contrast, exact=True).first).to_be_visible()
        # Cross-tab / streak-1 boundary: while pv2_contrast is pending at streak 1,
        # record an intervening Review miss on the OTHER ratio distance; answering
        # pv2_contrast right must hold completion and serve that missed distance first.
        if pv2_contrast_ans == 10:
            s1_role, s1_want, s1_missed_q, s1_wrong, s1_exp = (
                "place_thousands_ratio_1000", 1000,
                "Compare the two 8s in 8,328. How many times as great is the value of the 8 on the left as the value of the 8 on the right? (enter a number)",
                "10", "1000",
            )
        else:
            s1_role, s1_want, s1_missed_q, s1_wrong, s1_exp = (
                "place_thousands_ratio_10", 10,
                "Compare the two 8s in 4,881. How many times as great is the value of the 8 on the left as the value of the 8 on the right? (enter a number)",
                "100", "10",
            )
        s1_ts = (dt.datetime.now().astimezone() - dt.timedelta(seconds=1)).isoformat(timespec="seconds")
        with closing(sqlite3.connect(db)) as c, c:
            row = c.execute("select session_id from attempts where student_id=? limit 1", (uid,)).fetchone()
            c.execute("""INSERT INTO attempts
                (session_id, student_id, concept_id, answer, expected,
                 correct, elapsed_seconds, timestamp, question, source, explanation, difficulty)
                VALUES (?, ?, ?, ?, ?, 0, 5, ?, ?, 'review', 'Compare the places.', 0.4)""",
                (row[0], uid, pv_cid, s1_wrong, s1_exp, s1_ts, s1_missed_q))
        page.get_by_role("textbox", name="Your answer", exact=True).fill(str(pv2_contrast_ans))
        with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{pv_cid}/practice" and
                                  parse_qs(urlsplit(r.url).query).get("kp_ordinal") == ["2"] and
                                  parse_qs(urlsplit(r.url).query).get("focus") == [s1_role]) as got_pv2_hold:
            page.get_by_role("button", name="Check", exact=True).click()
        require(got_pv2_hold.value.status == 200, "PV-03 streak-1 recovery request refused")
        pv2_hold_q = got_pv2_hold.value.json()["questions"][0]["question"]
        require(pv2_hold_q != s1_missed_q and ratio_from_question(pv2_hold_q) == s1_want,
                f"PV-03 streak-1 hold did not serve fresh {s1_role}: {pv2_hold_q}")
        expect(page.get_by_text(pv2_hold_q, exact=True).first).to_be_visible()
        page.get_by_role("textbox", name="Your answer", exact=True).fill(str(s1_want))
        page.get_by_role("button", name="Check", exact=True).click()
        expect(page.get_by_role("region", name="Lesson complete")).to_be_visible()

        # 4. Tens and ones exact-overlap boundary (PV-04): a saved pending ones
        # item with a typed draft whose identical stem was just missed in Review
        # keeps the draft and scores once, then holds for one fresh ones prompt
        # before opening Section 2.
        tens_cid = "arith.place.tens"
        ones_item = None
        for _ in range(4):
            batch = wire(f"lessons/{tens_cid}/practice?kp_ordinal=1&count=12", token)["questions"]
            for q in batch:
                mo = re.search(r"In the number (\d+), what is the value of the digit (\d+)\?", q["question"])
                if mo and int(mo.group(1)) % 10 == int(mo.group(2)):
                    ones_item = (q, int(mo.group(2)))
                    break
            if ones_item:
                break
        require(ones_item is not None, "PV-04 tens ones-place item not reached")
        ov_q, ov_digit = ones_item[0]["question"], ones_item[1]
        ov_draft = str(ov_digit * 10)
        seq = wire(STATE, token).get("client_seq", 0) + 1
        wire(STATE, token, dict(client_seq=seq, concept_id=tens_cid, kp_index=0, consecutive=1,
                                answered=1, correct=1, draft=ov_draft, pending_question=ones_item[0]))
        ov_ts = (dt.datetime.now().astimezone() - dt.timedelta(seconds=2)).isoformat(timespec="seconds")
        with closing(sqlite3.connect(db)) as c, c:
            row = c.execute("select session_id from attempts where student_id=? limit 1", (uid,)).fetchone()
            c.execute("""INSERT INTO attempts
                (session_id, student_id, concept_id, answer, expected,
                 correct, elapsed_seconds, timestamp, question, source, explanation, difficulty)
                VALUES (?, ?, ?, ?, ?, 0, 5, ?, ?, 'review', 'Ones place.', 0.4)""",
                (row[0], uid, tens_cid, ov_draft, str(ov_digit), ov_ts, ov_q))
        page.goto(base + "/learn?concept=" + tens_cid)
        expect(page.get_by_text(ov_q, exact=True).first).to_be_visible()
        inp = page.get_by_role("textbox", name="Your answer", exact=True)
        expect(inp).to_have_value(ov_draft)
        inp.fill(str(ov_digit))
        with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{tens_cid}/practice" and
                                  parse_qs(urlsplit(r.url).query).get("kp_ordinal") == ["1"] and
                                  parse_qs(urlsplit(r.url).query).get("focus") == ["place_tens_other"]) as got_ov_fresh:
            page.get_by_role("button", name="Check", exact=True).click()
        require(got_ov_fresh.value.status == 200, "PV-04 fresh ones recovery request refused")
        ov_fresh_q = got_ov_fresh.value.json()["questions"][0]["question"]
        mof = re.search(r"In the number (\d+), what is the value of the digit (\d+)\?", ov_fresh_q)
        require(mof is not None and ov_fresh_q != ov_q and int(mof.group(1)) % 10 == int(mof.group(2)),
                f"PV-04 did not serve a fresh ones prompt: {ov_fresh_q}")
        expect(page.get_by_text(ov_fresh_q, exact=True).first).to_be_visible()
        page.get_by_role("textbox", name="Your answer", exact=True).fill(mof.group(2))
        with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{tens_cid}/practice" and
                                  parse_qs(urlsplit(r.url).query).get("kp_ordinal") == ["2"]) as got_ov_s2:
            page.get_by_role("button", name="Check", exact=True).click()
        require(got_ov_s2.value.status == 200, "PV-04 section 2 advance refused")

        # 5. Two-miss upper-table recovery (R1): two disclosed assessment misses
        # must not clear each other; saved pending prompt + draft survive reload,
        # both disclosed answers score once while holding recovery and a fresh
        # upper-table product completes the round cleanly.
        _verify_two_miss_tables_recovery(page, base, db, wire, token, uid)

    with closing(sqlite3.connect(db.as_uri() + "?mode=ro", uri=True)) as c:
        place_rows = c.execute("select correct,source from attempts where student_id=? and concept_id=? order by id",
                               (uid, place_cid)).fetchall()
        div_rows = c.execute("select answer,correct,source from attempts where student_id=? and concept_id=? order by id",
                             (uid, div_cid)).fetchall()
        pv_rows = c.execute("select correct,source from attempts where student_id=? and concept_id=? order by id",
                            (uid, pv_cid)).fetchall()
        tens_rows = c.execute("select correct,source from attempts where student_id=? and concept_id=? order by id",
                              (uid, tens_cid)).fetchall()
        tables_rows = c.execute("select correct,source from attempts where student_id=? and concept_id=? order by id",
                                (uid, "arith.mult.tables")).fetchall()
        require(place_rows == [(0, "practice"), (1, "practice"), (1, "practice")],
                f"unexpected place hundreds rows: {place_rows}")
        require([(r[1], r[2]) for r in div_rows] == [(0, "practice"), (1, "practice"), (1, "practice"), (1, "practice"), (1, "practice")],
                f"unexpected division rows: {div_rows}")
        require(div_rows[2][0] == q3_ans and any(r[0].endswith(" rows of lights") and r[1] == 1 for r in div_rows[3:]),
                f"full-phrase division answers were not saved as correct practice rows: {div_rows}")
        require(pv_rows == [(0, "review"), (0, "quiz"), (1, "practice"), (1, "practice"), (0, "practice"), (1, "practice"), (0, "review"), (1, "practice"), (1, "practice")],
                f"unexpected PV-01/PV-03 thousands rows: {pv_rows}")
        require(tens_rows == [(0, "review"), (1, "practice"), (1, "practice")],
                f"unexpected PV-04 tens rows: {tens_rows}")
        require(tables_rows == [(0, "quiz"), (0, "review"), (1, "practice"), (1, "practice"), (1, "practice")],
                f"unexpected R1 two-miss tables rows: {tables_rows}")


def _verify_two_miss_tables_recovery(page, base, db, wire, token, uid):
    """Verify two disclosed upper-table misses cannot clear each other in live Edge."""
    from playwright.sync_api import expect

    cid = "arith.mult.tables"
    mul_re = re.compile(r"(\d+)\s*(?:\\times|×|x)\s*(\d+)")

    def parse_pair(q_text):
        m = mul_re.search(q_text)
        require(m is not None, f"R1 tables prompt missing factors: {q_text}")
        a, b = int(m.group(1)), int(m.group(2))
        return (min(a, b), max(a, b)), a * b

    picked = {}
    for _ in range(6):
        batch = wire(f"lessons/{cid}/practice?kp_ordinal=1&count=12&focus=mult_tables_upper", token)["questions"]
        for item in batch:
            pair, prod = parse_pair(item["question"])
            if pair[0] >= 6 and pair[1] >= 7 and pair not in picked:
                picked[pair] = (item, prod)
            if len(picked) >= 2:
                break
        if len(picked) >= 2:
            break
    require(len(picked) >= 2, "R1 upper-tables pair setup did not reach two distinct facts")
    (pair_a, (item_a, prod_a)), (pair_b, (item_b, prod_b)) = list(picked.items())[:2]
    exposed_pairs = {pair_a, pair_b}

    ts1 = (dt.datetime.now().astimezone() - dt.timedelta(minutes=3)).isoformat(timespec="seconds")
    ts2 = (dt.datetime.now().astimezone() - dt.timedelta(minutes=2)).isoformat(timespec="seconds")
    with closing(sqlite3.connect(db)) as c, c:
        row = c.execute("select session_id from attempts where student_id=? limit 1", (uid,)).fetchone()
        require(row is not None, "missing prior session for R1 tables attempts")
        for ts, src, q_text, exp in ((ts1, "quiz", item_a["question"], str(prod_a)),
                                     (ts2, "review", item_b["question"], str(prod_b))):
            c.execute("""INSERT INTO attempts
                (session_id, student_id, concept_id, answer, expected,
                 correct, elapsed_seconds, timestamp, question, source, explanation, difficulty)
                VALUES (?, ?, ?, '50', ?, 0, 5, ?, ?, ?, 'Check the product.', 0.5)""",
                (row[0], uid, cid, exp, ts, q_text, src))

    seq = wire(STATE, token).get("client_seq", 0) + 1
    wire(STATE, token, dict(client_seq=seq, concept_id=cid, kp_index=0, consecutive=0,
                            answered=0, correct=0, draft="5", pending_question=item_a))
    page.goto(base + "/learn?concept=" + cid)
    inp = page.get_by_role("textbox", name="Your answer", exact=True)
    expect(inp).to_have_value("5")
    page.reload()
    expect(inp).to_have_value("5")

    inp.fill(str(prod_a))
    with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{cid}/practice" and
                              parse_qs(urlsplit(r.url).query).get("focus") == ["mult_tables_upper"]) as got_after_a:
        page.get_by_role("button", name="Check", exact=True).click()
    require(got_after_a.value.status == 200, "R1 first correction recovery fetch refused")
    next_a_q = got_after_a.value.json()["questions"][0]["question"]
    next_a_pair, _ = parse_pair(next_a_q)
    require(next_a_pair[0] >= 6 and next_a_pair[1] >= 7 and next_a_pair not in exposed_pairs,
            f"R1 first recovery draw repeated exposed pair {next_a_pair}")
    deadline = time.monotonic() + 5
    while True:
        st = wire(STATE + "?concept=" + cid, token).get("state") or {}
        if (st.get("pending_question") or {}).get("question") == next_a_q:
            break
        require(time.monotonic() < deadline, "R1 first recovery draw did not settle in durable storage")
        page.wait_for_timeout(100)

    # Load the second disclosed fact at streak 1 and answer it right: must STILL
    # hold recovery and draw a fresh upper-table fact instead of completing 2/2.
    seq = wire(STATE, token).get("client_seq", 0) + 1
    wire(STATE, token, dict(client_seq=seq, concept_id=cid, kp_index=0, consecutive=1,
                            answered=1, correct=1, draft="", pending_question=item_b))
    page.reload()
    inp = page.get_by_role("textbox", name="Your answer", exact=True)
    inp.fill(str(prod_b))
    with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{cid}/practice" and
                              parse_qs(urlsplit(r.url).query).get("focus") == ["mult_tables_upper"]) as got_after_b:
        page.get_by_role("button", name="Check", exact=True).click()
    require(got_after_b.value.status == 200, "R1 second correction recovery fetch refused")
    fresh_q = got_after_b.value.json()["questions"][0]["question"]
    fresh_pair, fresh_prod = parse_pair(fresh_q)
    require(fresh_pair[0] >= 6 and fresh_pair[1] >= 7 and fresh_pair not in exposed_pairs,
            f"R1 second recovery draw repeated exposed pair {fresh_pair}: {fresh_q}")
    expect(page.get_by_role("textbox", name="Your answer", exact=True)).to_have_value("")
    expect(page.get_by_role("region", name="Lesson complete")).not_to_be_visible()

    page.get_by_role("textbox", name="Your answer", exact=True).fill(str(fresh_prod))
    page.get_by_role("button", name="Check", exact=True).click()
    expect(page.get_by_role("region", name="Lesson complete")).to_be_visible()

    _n5_fraction_repeated_miss_contrast(page, base, db, wire, token, uid)
    _n5_decimal_reverse_contrast(page, base, db, wire, token, uid)
    _p1_ordinary_divisibility_no_forced_alternation(page, base, db, wire, token, uid)


def _n5_fraction_repeated_miss_contrast(page, base, db, wire, token, uid):
    """R1: repeated same_numerator misses + reload must yield to an owed direct contradiction."""
    fcid = "frac.ops.compare"
    frac_re = re.compile(r"\\frac\{(\d+)\}\{(\d+)\}")

    def parse_fracs(q_text):
        m = frac_re.findall(q_text)
        require(len(m) >= 2, f"unparsed fraction compare prompt: {q_text}")
        return int(m[0][0]), int(m[0][1]), int(m[1][0]), int(m[1][1])

    def btn_for_frac(n1, d1, n2, d2, sym):
        if sym == "=":
            return f"{n1}/{d1} equals {n2}/{d2}"
        return f"{n1}/{d1} is {'greater' if sym == '>' else 'less'} than {n2}/{d2}"

    eq_item = wire(f"lessons/{fcid}/practice?kp_ordinal=1&count=1&focus=same_numerator&seed=91101", token)["questions"][0]
    n1, d1, n2, d2 = parse_fracs(eq_item["question"])
    require(n1 == n2 and d1 != d2, f"same_numerator draw was not equal-numerator: {eq_item['question']}")
    bookmark(wire, token, fcid, 1, eq_item)
    page.goto(base + "/learn?concept=" + fcid)
    page.get_by_role("button", name=btn_for_frac(n1, d1, n2, d2, "="), exact=True).click()
    with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{fcid}/practice" and
                              parse_qs(urlsplit(r.url).query).get("focus") == ["same_numerator"]) as r_miss1:
        page.get_by_role("button", name="Check", exact=True).click()
    require(r_miss1.value.status == 200, "R1 first same_numerator retry refused")
    q2 = r_miss1.value.json()["questions"][0]["question"]
    a1, b1, a2, b2 = parse_fracs(q2)
    page.get_by_role("button", name=btn_for_frac(a1, b1, a2, b2, "="), exact=True).click()
    with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{fcid}/practice" and
                              parse_qs(urlsplit(r.url).query).get("focus") == ["same_numerator"]) as r_miss2:
        page.get_by_role("button", name="Check", exact=True).click()
    require(r_miss2.value.status == 200, "R1 second same_numerator retry refused")
    q3 = r_miss2.value.json()["questions"][0]["question"]
    deadline = time.monotonic() + 5
    while True:
        st = wire(STATE + "?concept=" + fcid, token).get("state") or {}
        if st.get("retry_focus") == "same_numerator" and (st.get("pending_question") or {}).get("question") == q3:
            break
        require(time.monotonic() < deadline, "R1 same_numerator bookmark did not persist")
        page.wait_for_timeout(100)
    page.reload()
    c1, e1, c2, e2 = parse_fracs(q3)
    require(c1 == c2 and e1 != e2, f"R1 reloaded retry was not distinct equal-numerator: {q3}")
    sym3 = ">" if c1 * e2 > c2 * e1 else "<"
    page.get_by_role("button", name=btn_for_frac(c1, e1, c2, e2, sym3), exact=True).click()
    with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{fcid}/practice" and
                              parse_qs(urlsplit(r.url).query).get("focus") == ["shortcut_contrast"]) as r_contra:
        page.get_by_role("button", name="Check", exact=True).click()
    require(r_contra.value.status == 200, "R1 owed shortcut_contrast fetch refused")
    q4 = r_contra.value.json()["questions"][0]["question"]
    p1, qd1, p2, qd2 = parse_fracs(q4)
    lhs, rhs = p1 * qd2, p2 * qd1
    is_direct_contra = p1 != p2 and (lhs == rhs or (p1 > p2 and lhs < rhs) or (p1 < p2 and lhs > rhs))
    require(is_direct_contra, f"R1 post-recovery item did not directly contradict bigger-numerator rule: {q4}")
    sym4 = "=" if lhs == rhs else (">" if lhs > rhs else "<")
    page.get_by_role("button", name=btn_for_frac(p1, qd1, p2, qd2, sym4), exact=True).click()
    with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{fcid}/practice" and
                              parse_qs(urlsplit(r.url).query).get("kp_ordinal") == ["2"]) as r_s2:
        page.get_by_role("button", name="Check", exact=True).click()
    require(r_s2.value.status == 200, "R1 section 2 advance failed")
    with closing(sqlite3.connect(db.as_uri() + "?mode=ro", uri=True)) as c:
        f_rows = c.execute("select source, correct from attempts where student_id=? and concept_id=? order by id",
                           (uid, fcid)).fetchall()
        require(f_rows == [("practice", 0), ("practice", 0), ("practice", 1), ("practice", 1)],
                f"R1 SQLite rows mismatch: {f_rows}")


def _n5_decimal_reverse_contrast(page, base, db, wire, token, uid):
    """R2: decimal KP 1 opening on shorter_larger must defeat shorter-is-larger on item 2."""
    from playwright.sync_api import expect

    dcid = "arith.dec.compare"
    dec_re = re.compile(r"\b(\d+)\.(\d+)\b")

    def dec_class_and_sym(q_text):
        line = q_text.splitlines()[0]
        m = dec_re.findall(line)
        require(len(m) >= 2, f"unparsed decimal compare prompt: {q_text}")
        al, bl = len(m[0][1]), len(m[1][1])
        ah = int(m[0][0]) * 100 + int(m[0][1]) * (10 if al == 1 else 1)
        bh = int(m[1][0]) * 100 + int(m[1][1]) * (10 if bl == 1 else 1)
        sym = "=" if ah == bh else (">" if ah > bh else "<")
        if al == bl:
            cls = "same_len"
        elif ah == bh:
            cls = "trailing_eq"
        elif (al < bl and ah > bh) or (al > bl and ah < bh):
            cls = "shorter_larger"
        else:
            cls = "longer_larger"
        return cls, sym

    short_item = None
    for seed in range(92100, 92130):
        for q in wire(f"lessons/{dcid}/practice?kp_ordinal=1&count=3&seed={seed}", token)["questions"]:
            if dec_class_and_sym(q["question"])[0] == "shorter_larger":
                short_item = q
                break
        if short_item:
            break
    require(short_item is not None, "R2 shorter_larger decimal seed not found")
    _, dsym1 = dec_class_and_sym(short_item["question"])
    dlet1 = next(k for k, lbl in choices(short_item["question"]).items() if f"({dsym1})" in lbl)
    bookmark(wire, token, dcid, 1, short_item)
    page.goto(base + "/learn?concept=" + dcid)
    expect(page.get_by_text(short_item["question"].splitlines()[0], exact=True).first).to_be_visible()
    page.get_by_role("textbox", name="Your answer", exact=True).fill(dlet1)
    with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{dcid}/practice" and
                              parse_qs(urlsplit(r.url).query).get("focus") == ["shortcut_contrast"]) as r_dec:
        page.get_by_role("button", name="Check", exact=True).click()
    require(r_dec.value.status == 200, "R2 decimal shortcut_contrast fetch refused")
    dq2 = r_dec.value.json()["questions"][0]["question"]
    dcls2, dsym2 = dec_class_and_sym(dq2)
    require(dcls2 in ("longer_larger", "trailing_eq"),
            f"R2 decimal follow-up allowed shorter-is-larger shortcut ({dcls2}): {dq2}")
    expect(page.get_by_text(dq2.splitlines()[0], exact=True).first).to_be_visible()
    dlet2 = next(k for k, lbl in choices(dq2).items() if f"({dsym2})" in lbl)
    page.get_by_role("textbox", name="Your answer", exact=True).fill(dlet2)
    with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{dcid}/practice" and
                              parse_qs(urlsplit(r.url).query).get("kp_ordinal") == ["2"]) as r_dec2:
        page.get_by_role("button", name="Check", exact=True).click()
    require(r_dec2.value.status == 200, "R2 decimal section 2 advance failed")
    with closing(sqlite3.connect(db.as_uri() + "?mode=ro", uri=True)) as c:
        d_rows = c.execute("select source, correct from attempts where student_id=? and concept_id=? order by id",
                           (uid, dcid)).fetchall()
        require(d_rows == [("practice", 1), ("practice", 1)], f"R2 SQLite rows mismatch: {d_rows}")


def _p1_ordinary_divisibility_no_forced_alternation(page, base, db, wire, token, uid):
    """P1: ordinary binary divisibility permits same-answer neighbors and survives 390px flows."""
    from playwright.sync_api import expect

    cid = "arith.factor.divisibility"
    div_re = re.compile(r"Is (\d+) divisible by (\d+)\?")

    def sem_answer(q_text):
        m = div_re.search(q_text)
        require(m is not None, f"unparsed divisibility prompt: {q_text}")
        return "Yes" if int(m.group(1)) % int(m.group(2)) == 0 else "No"

    def pick_letter(q_text, want_right):
        want = sem_answer(q_text)
        return next(k for k, lbl in choices(q_text).items() if (lbl.strip() == want) == want_right)

    def wait_pending(want_answered, prev_q):
        deadline = time.monotonic() + 5
        while True:
            st = wire(STATE + "?concept=" + cid, token).get("state") or {}
            nxt = (st.get("pending_question") or {}).get("question")
            if st.get("answered") == want_answered and nxt and nxt != prev_q:
                return nxt
            require(time.monotonic() < deadline, f"P1 divisibility pending step {want_answered} did not persist")
            page.wait_for_timeout(100)

    # 1. Confirm live ordinary KP 3 batches naturally contain both same-answer and opposite-answer pairs.
    same_pairs, diff_pairs = 0, 0
    for seed in range(93100, 93124):
        qs = wire(f"lessons/{cid}/practice?kp_ordinal=3&count=3&difficulty=0.4&seed={seed}", token)["questions"]
        require(len(qs) == 3, f"divisibility KP 3 seed {seed} returned {len(qs)} items")
        if sem_answer(qs[0]["question"]) == sem_answer(qs[1]["question"]):
            same_pairs += 1
        else:
            diff_pairs += 1
    require(same_pairs > 0 and diff_pairs > 0,
            f"P1 divisibility KP 3 still forced binary alternation: same={same_pairs} diff={diff_pairs}")

    # 2. Fresh 390px Learn entry on KP 1 -> miss Q1 -> fresh retry + buffer refresh -> 2 right -> KP 2 advance.
    with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{cid}/practice" and
                              parse_qs(urlsplit(r.url).query).get("kp_ordinal") == ["1"]) as r_fresh:
        page.goto(base + "/learn?concept=" + cid)
    require(r_fresh.value.status == 200, "P1 divisibility fresh KP 1 open refused")
    kp1_qs = r_fresh.value.json()["questions"]
    require(len(kp1_qs) >= 2, "P1 divisibility fresh KP 1 returned fewer than 2 items")
    page.get_by_role("button", name=re.compile(r"^(Try it|Next)")).first.click()
    qf1 = kp1_qs[0]["question"]
    expect(page.get_by_text(qf1.splitlines()[0], exact=True).first).to_be_visible()
    page.get_by_role("textbox", name="Your answer", exact=True).fill(pick_letter(qf1, False))
    page.get_by_role("button", name="Check", exact=True).click()
    qf2 = wait_pending(1, qf1)
    expect(page.get_by_text(qf2.splitlines()[0], exact=True).first).to_be_visible()
    page.get_by_role("textbox", name="Your answer", exact=True).fill(pick_letter(qf2, True))
    page.get_by_role("button", name="Check", exact=True).click()
    qf3 = wait_pending(2, qf2)
    require(qf3.splitlines()[0] != qf1.splitlines()[0], f"P1 divisibility KP 1 repeated missed stem: {qf3}")
    expect(page.get_by_text(qf3.splitlines()[0], exact=True).first).to_be_visible()
    page.get_by_role("textbox", name="Your answer", exact=True).fill(pick_letter(qf3, True))
    with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{cid}/practice" and
                              parse_qs(urlsplit(r.url).query).get("kp_ordinal") == ["2"]) as r_kp2:
        page.get_by_role("button", name="Check", exact=True).click()
    require(r_kp2.value.status == 200, "P1 divisibility KP 2 advance refused")

    # 3. Live 390px resume on KP 3 without a prefilled pending prompt -> Q1 -> reload saved Q2 -> complete.
    seq = wire(STATE, token).get("client_seq", 0) + 1
    saved_kp3 = wire(STATE, token, dict(client_seq=seq, concept_id=cid, kp_index=2, consecutive=0, answered=0, correct=0))
    require(saved_kp3.get("saved") is True, f"P1 divisibility KP 3 bookmark save failed: {saved_kp3}")
    with page.expect_response(lambda r: urlsplit(r.url).path == f"/api/lessons/{cid}/practice" and
                              parse_qs(urlsplit(r.url).query).get("kp_ordinal") == ["3"]) as r_open:
        page.goto(base + "/learn?concept=" + cid)
    require(r_open.value.status == 200, "P1 divisibility KP 3 open refused")
    open_qs = r_open.value.json()["questions"]
    require(len(open_qs) >= 2, "P1 divisibility KP 3 open returned fewer than 2 items")
    q1 = open_qs[0]["question"]
    expect(page.get_by_text(q1.splitlines()[0], exact=True).first).to_be_visible()
    page.get_by_role("textbox", name="Your answer", exact=True).fill(pick_letter(q1, True))
    page.get_by_role("button", name="Check", exact=True).click()
    q2 = open_qs[1]["question"]
    expect(page.get_by_text(q2.splitlines()[0], exact=True).first).to_be_visible()
    deadline = time.monotonic() + 5
    while True:
        st = wire(STATE + "?concept=" + cid, token).get("state") or {}
        if st.get("consecutive") == 1 and (st.get("pending_question") or {}).get("question") == q2:
            break
        require(time.monotonic() < deadline, "P1 divisibility KP 3 pending item 2 did not persist")
        page.wait_for_timeout(100)
    page.reload()
    expect(page.get_by_text(q2.splitlines()[0], exact=True).first).to_be_visible()
    page.get_by_role("textbox", name="Your answer", exact=True).fill(pick_letter(q2, True))
    page.get_by_role("button", name="Check", exact=True).click()
    expect(page.get_by_role("region", name="Lesson complete")).to_be_visible()
    with closing(sqlite3.connect(db.as_uri() + "?mode=ro", uri=True)) as c:
        rows = c.execute("select source, correct, question from attempts where student_id=? and concept_id=? order by id",
                         (uid, cid)).fetchall()
        stems = {r[2].splitlines()[0] for r in rows}
        require([(r[0], r[1]) for r in rows] == [("practice", 0), ("practice", 1), ("practice", 1), ("practice", 1), ("practice", 1)]
                and len(stems) == 5,
                f"P1 divisibility SQLite rows mismatch: {rows}")


def run_handoffs(browser, base, db, wire, report, password, folder):
    # Separate server lifetime keeps authLimiter hits (6 guests + 3 logins = 9) within burst 10.
    report["stage"] = STAGES[17]
    choice_focus_recovery(browser, base, db, wire)
    report["live"].append(STAGES[17])
    report["stage"] = STAGES[18]
    lantern_followup_handoff(browser, base, db, wire, password, folder)
    report["live"].append(STAGES[18])
    report["stage"] = STAGES[19]
    protractor_recovery(browser, base, db, wire)
    report["live"].append(STAGES[19])
    report["stage"] = STAGES[20]
    short_round_contrast_and_reload(browser, base, db, wire)
    report["live"].append(STAGES[20])
