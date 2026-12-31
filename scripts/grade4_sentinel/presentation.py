"""Check each deployed Grade 4 example in its actual lesson and inspect the utterances."""
from contextlib import closing
from html.parser import HTMLParser
import json
import math
import re
import sqlite3
import time

from recovery import bookmark, learner
from routes import attempts, lower_check, watch_assets

from curriculum import verify_art, FIRST, LANTERN, evidence, inspect_lesson, inventory, normalize, require, verify_place_shift_direction, verify_speech

STAGES = ["deployed lesson contracts", "restored examples and speech", "Lantern studio replay",
          "interrupted startup", "phone question, guidance and Sky return", "equivalent fractions and diagram scale"]
MIXED = {
    ("frac.mixed.add", 1): "1 2/8 + 2 3/8 = 3 5/8",
    ("frac.mixed.add", 2): "1 5/6 + 2 4/6 = 4 3/6",
    ("frac.mixed.sub", 1): "4 5/6 - 1 2/6 = 3 3/6",
    ("frac.mixed.sub", 2): "5 2/8 - 1 5/8 = 3 5/8",
}


def displayed(locator):
    # Read rendered MathML, not raw TeX. HTML text alone doubles equations
    # and loses the distinction between 2/3 and 23.
    return locator.evaluate(r"""container => {
        if (!container.getClientRects().length || container.querySelector('.katex-error')) return '';
        const copy = container.cloneNode(true);
        function math(el) {
          if (!el) return '[missing math]';
          if (el.localName === 'annotation') return '';
          if (el.localName === 'msup' && el.children[1]?.textContent === '∘') return math(el.children[0]) + '°';
          if (el.localName === 'mfrac') {
            const parts = [...el.children].map(math).map(v => /^\d+$/.test(v) ? v : '('+v+')');
            return ' ' + parts.join('/');
          }
          if (el.localName === 'mo' && ![',', '(', ')', '°', '.'].includes(el.textContent))
            return ' ' + el.textContent + ' ';
          if (!el.children.length) return el.textContent;
          return [...el.children].map(math).join('');
        }
        copy.querySelectorAll('.katex').forEach(el => {
          el.replaceWith(math(el.querySelector('math')));
        });
        copy.querySelectorAll('style,script').forEach(el => el.remove());
        copy.querySelectorAll('p,li,br,div').forEach(el => el.append(' '));
        return copy.textContent.replaceAll('$', '\\$');
    }""")


def inspect_label_size(section, svg, label):
    # Read the actual transformed glyph height after viewBox scaling.
    def size():
        return svg.evaluate("""el => Math.min(999, ...[...el.querySelectorAll('text, tspan')]
            .filter(t => t.textContent.trim() && t.getClientRects().length)
            .map(t => {
                const m = t.getScreenCTM();
                return parseFloat(getComputedStyle(t).fontSize) * Math.hypot(m.c, m.d);
            }))""")

    fitted = size()
    if fitted >= 13.5:
        return
    control = section.get_by_role("button", name="Enlarge diagram", exact=True)
    control.wait_for(state="visible", timeout=3000)
    control.click()
    region = section.get_by_role("region", name="Enlarged diagram, scroll sideways")
    region.wait_for(state="visible")
    require(size() >= 15.9, label + ": enlarged diagram still too small")
    require(region.evaluate("""el => {
        el.scrollLeft = el.scrollWidth;
        const reach = el.querySelector('svg').getBoundingClientRect().right;
        return el.tabIndex === 0 && reach <= el.getBoundingClientRect().right + 1 &&
            document.documentElement.scrollWidth <= innerWidth;
    }"""), label + ": diagram cannot be reached within the page")
    section.get_by_role("button", name="Fit diagram", exact=True).click()
    control.wait_for(state="visible")
    require(abs(size() - fitted) < 0.1, label + ": cannot return to fitted size")


def verify_picture(section, topic, index, lesson, label, art):
    key = (topic, index)
    kp = lesson["kps"][index-1]
    shared = index == 1 and key not in MIXED or index > 1 and re.search(r"\bthe diagram\b", kp["worked_example"], re.I)
    if shared:
        svg = section.locator(".lesson-diagram svg").first
        svg.wait_for(state="visible")
        # Verify the visible, sanitized asset. An unchanged alt label can mask
        # a diagram from a previous topic or a drawing stripped of its marks.
        verify_art(svg.evaluate("s => new XMLSerializer().serializeToString(s)"), art, label)
        inspect_label_size(section, svg, label)
    figures = section.locator('[role=img]:not(svg),svg[role=img]:not(.lesson-diagram svg)')
    labels = figures.evaluate_all('els => els.filter(e => e.getClientRects().length).map(e => e.getAttribute("aria-label"))')
    wanted = [lesson["diagram_alt"]] if shared else []
    if key in MIXED:
        require(labels and normalize(labels[0]).startswith(normalize(MIXED[key])), label + ": wrong fraction picture")
        labels.pop(0)
    require(labels == wanted, label + ": diagram does not match the lesson")
    if shared:
        first = section.evaluate("""e => e.querySelector('.lesson-diagram').compareDocumentPosition(
            e.querySelector('.katex-content')) & Node.DOCUMENT_POSITION_FOLLOWING""")
        require(bool(first) == (key == FIRST or not kp.get("think_prompt")), label + ": supporting picture order")
    return len(wanted) + int(key in MIXED)


def check_section(page, topic, index, rows, lesson, capture_speech):
    from playwright.sync_api import expect
    label = f"{topic} section {index}"
    kp = lesson["kps"][index-1]
    capture_speech(page)
    button = re.compile("^Show why")
    has_prediction = bool(kp.get("think_prompt"))
    if has_prediction:
        prompt = page.get_by_test_id("think-before-reveal").last
        prompt.locator(".katex-content").wait_for()
        evidence(displayed(prompt.locator(".katex-content")), rows[index][0], label + " visible prompt")
        expect(page.locator("details[open]").filter(has_text=kp["label"])).to_have_count(0)
        prompt.get_by_role("button", name="Read aloud", exact=True).click()
        prompt.get_by_role("button", name=button).click()
    section = page.locator("details[open]").filter(has_text=kp["label"]).last
    section.get_by_role("button", name="Read aloud", exact=True).click()
    example = section.locator(".katex-content").last
    rendered_example = displayed(example)
    evidence(rendered_example, rows[index][1], label + " visible example")
    require_shift = (topic == "arith.place.thousands" and index == 2)
    verify_place_shift_direction(rendered_example, label + " visible place shift", require_shift=require_shift)
    utterances = page.evaluate("window.qaSpeech")
    require(len(utterances) == 1 + int(has_prediction), label + ": missing or duplicate read aloud")
    if has_prediction:
        verify_speech(kp["think_prompt"], utterances[0], label + " prediction")
    verify_speech(kp["worked_example"], utterances[-1], label + " solution")
    verify_place_shift_direction(utterances[-1], label + " spoken place shift", require_shift=require_shift)
    pictures = verify_picture(section, topic, index, lesson, label, rows[0])
    require(page.evaluate("document.documentElement.scrollWidth <= innerWidth"), label + ": page overflows")
    return len(utterances), pictures


def lantern_replay(page, base, capture_speech):
    # This route uses an interactive wall in place of LearnStepper's SVG.
    # Compare the actual marks, visible steps and spoken partial products.
    page.goto(base + "/learn?concept=" + LANTERN + "&wall=1")
    studio = page.get_by_role("region", name="Lantern Observatory")
    studio.get_by_text("Look back at the split wall", exact=True).click()
    array = studio.locator("svg[role=img]")
    array.wait_for(state="visible")
    require(array.locator("circle").count() == 120 and array.locator("path").count() == 18,
            "Lantern: wrong number of lights")
    require(array.get_attribute("aria-label") ==
            "6 rows of 23 lights. Each row has 20 blue circles and 3 amber diamonds.",
            "Lantern: inaccessible split")
    for text in ("6 × 20 = 120", "6 × 3 = 18", "3 × 6 = 18", "(6 × 20) + (6 × 3)", "6 × 23 = 120 + 18 = 138"):
        studio.get_by_text(text, exact=True).first.wait_for(state="visible")
    capture_speech(page)
    studio.get_by_role("button", name="Read aloud", exact=True).click()
    spoken = page.evaluate("window.qaSpeech")
    require(len(spoken) == 1 and re.search(
        r"6 times 20 equals 120.*6 times 3 equals 18.*3 times 6 equals 18.*120 plus 18 equals 138",
        spoken[0], re.S) and spoken[0].count("138") == 1, "Lantern: missing or repeated spoken step")
    require(page.evaluate("document.documentElement.scrollWidth <= innerWidth"), "Lantern: page overflows")


def verify_preloads(ctx, base):
    # Hydration may remove the server's preload tags. Check the served HTML.
    # Next may emit the same preload in both framework and authored head markup.
    links = set()

    class Preloads(HTMLParser):
        def handle_starttag(self, tag, attrs):
            values = dict(attrs)
            href = values.get("href") or ""
            if (tag == "link" and values.get("rel") == "preload" and
                    values.get("as") == "font" and "KaTeX_Main-" in href):
                links.add(href)

    html = ctx.request.get(base + "/learn", max_redirects=0)
    require(html.status == 200, "missing production lesson HTML")
    Preloads().feed(html.text())
    expected = {"Regular", "Bold", "Italic", "BoldItalic"}
    require(len(links) == len(expected), "incomplete or conflicting math font preloads")
    for path in sorted(links):
        match = re.fullmatch(r"/_next/static/media/KaTeX_Main-([A-Za-z]+)\.[\w-]+\.woff2", path)
        require(match and match[1] in expected, "missing or invalid math font preload")
        expected.remove(match[1])
        asset = ctx.request.get(base + path, max_redirects=0)
        require(asset.status == 200 and asset.body().startswith(b"wOF2"), f"missing {match[1]} math font")


def interrupted_startup(browser, base, uid, state):
    """Interrupt the initial script before any React retry controls can exist."""
    for path, width, failures in (("/learn?concept=frac.mixed.sub", 390, 1),
                                  ("/learn?concept=frac.mixed.sub", 1280, 2),
                                  ("/family", 390, 2)):
        ctx = browser.new_context(viewport={"width": width, "height": 844}, storage_state=state)
        try:
            page = ctx.new_page()
            page.set_default_timeout(10000)
            missing = watch_assets(ctx, base)
            label = f"{path} at {width}"
            chunks, documents, requests = [], [], []

            def observe(request):
                if request.resource_type == "document":
                    documents.append(request.url)
                if request.url.startswith(base + "/api/"):
                    requests.append(request.url.split("?", 1)[0])

            def interrupt(route):
                chunks.append(route.request.url)
                if len(chunks) <= failures:
                    route.abort("aborted")
                else:
                    route.continue_()

            page.on("request", observe)
            page.route("**/_next/static/chunks/turbopack-*.js", interrupt)
            page.goto(base + path, wait_until="load")
            retry = page.locator(".nightfall-reopen").get_by_role("link", name="Try again", exact=True)
            if failures == 2:
                retry.wait_for()
                require(len(chunks) == 2 and len(documents) == 1 and not requests,
                        label + ": repeated navigation, script loop or early API call")
                box = retry.bounding_box()
                require(box and 0 <= box["x"] <= width - box["width"] and 0 <= box["y"] <= 844 - box["height"],
                        label + ": retry outside viewport")
                retry.focus()
                with page.expect_event("load"):
                    page.keyboard.press("Enter")
            if path == "/family":
                page.get_by_role("button", name="Open parent access", exact=True).wait_for()
            else:
                page.get_by_test_id("think-before-reveal").first.wait_for()
                require(any(r.endswith("/lessons/frac.mixed.sub/readiness") for r in requests),
                        label + ": lesson did not start")
            if failures == 1:
                # Let the delayed recovery message's six-second window expire.
                page.wait_for_timeout(6500)
            require(documents == [base + path] * failures and page.url == base + path
                    and len(chunks) == failures + 1 and len(set(chunks)) == 1,
                    label + ": expected one script retry and only user-requested navigation")
            require(not missing and not retry.is_visible() and page.evaluate("() => !!window.next")
                    and page.evaluate("id => localStorage.mathua_guest_id === id", uid),
                    label + ": failed assets, lingering fallback or changed learner")
            require(not any(r.endswith(("/auth/guest", "/answer")) for r in requests),
                    label + ": unexpected learner or answer request")
        finally:
            ctx.close()


def phone_question_flow(browser, base, db, wire):
    """Observe the landing position before a click can scroll the target into view."""
    from playwright.sync_api import expect
    tok, uid, state = learner(base, db, wire)
    with browser.new_context(viewport={"width": 390, "height": 844}, storage_state=state) as ctx:
        missing = watch_assets(ctx, base)
        ctx.set_default_timeout(10000)
        page = ctx.new_page()
        posts = []
        endpoint = base + "/api/study/answer"
        page.on("request", lambda r: posts.append(r.url) if r.method == "POST" and r.url == endpoint else None)
        page.goto(base + "/learn?concept=frac.mixed.sub")
        page.get_by_role("button", name=re.compile("^Show why")).first.click()
        page.get_by_role("button", name=re.compile("^Next")).first.click()
        editor = page.locator("math-field:visible").last
        button = page.get_by_role("button", name="Check", exact=True).last
        card = page.locator("div.clear-of-tabs:visible").filter(has=page.locator("form")).last
        prompt = card.locator(":scope > :first-child")

        def type_answer(value):
            editor.click()
            editor.press("Control+a")
            page.keyboard.type(value, delay=25)

        def at_rest(target):
            expect(editor).to_be_visible()
            # Wait for any queued editor focus and smooth scroll before measuring.
            page.wait_for_timeout(650)
            expect(target).to_be_in_viewport(ratio=1)

        at_rest(prompt)
        type_answer("2 0/")
        lower_check(button)
        button.click()
        at_rest(page.get_by_text("Finish the fraction.", exact=False).first)
        require(not posts and not attempts(db, uid), "unfinished mixed number graded")
        for _ in range(2):
            question = displayed(card)
            values = re.search(r"Subtract the mixed numbers (\d+) (\d+)/(\d+) [−-] (\d+) (\d+)/(\d+)", question)
            require(values, "cannot read the mixed subtraction question")
            a, b, c, d, e, f = map(int, values.groups())
            require(c == f and a > d and b >= e, "unexpected first-section problem")
            type_answer(str(a-d) + (f" {b-e}/{c}" if b > e else ""))
            with page.expect_response(endpoint) as result:
                button.click()
            require(result.value.status == 200 and result.value.json()["correct"], "fresh correct answer rejected")
            expect(card).not_to_have_text("", timeout=8000)
            at_rest(prompt)
        at_rest(page.get_by_test_id("think-before-reveal").nth(1))
        bench = card.get_by_test_id("mixed-sub-workbench")
        bench.get_by_role("button", name=re.compile("^Cut 1 whole")).click()
        bench.get_by_label("Scratch wholes after trade").fill("3")
        bench.get_by_label("Scratch fraction numerator after trade").fill("7")
        type_answer("2 4/")
        # Compare with the actual question, never with the contents of the scratch boxes.
        question = normalize(displayed(prompt))
        task = re.search(r"(\d+ \d+/\d+ - \d+ \d+/\d+)", question)
        reminder = bench.get_by_test_id("working-expression")
        at_rest(reminder)
        expect(editor).to_be_in_viewport(ratio=1)
        require(task and normalize(reminder.inner_text()) == task[1] + " = ?", "wrong subtraction beside answer")
        require(bench.locator("p, button, input, span").evaluate_all(
            "els => els.length > 6 && els.every(el => parseFloat(getComputedStyle(el).fontSize) >= 13.5)"
        ), "small trading labels")
        require(page.evaluate("document.documentElement.scrollWidth <= innerWidth"), "trading bench overflow")
        # No auto-scroll by the test after Resume. A late page reset can
        # lose the question while leaving the right card focused offscreen.
        page.locator('a[href="/sky"]:visible').first.click()
        page.get_by_role("button", name="Subtracting mixed numbers with like denominators", exact=True).click()
        resume = page.get_by_test_id("sky-open-frac.mixed.sub")
        expect(resume).to_have_text(re.compile("^Resume "))
        resume.click()
        for route in ("Sky", "reload"):
            if route == "reload":
                page.reload()
            at_rest(prompt)
            require(normalize(displayed(prompt)) == question, route + ": changed the active question")
            require(re.fullmatch(r"2\s*\(4\)/\(\(\)\)", editor.evaluate("el => el.getValue('plain-text')")),
                    route + ": missing fraction draft")
            expect(bench.get_by_label("Scratch wholes after trade")).to_have_value("3")
            expect(bench.get_by_label("Scratch fraction numerator after trade")).to_have_value("7")
            expect(bench.get_by_test_id("mixed-sub-cut-bar")).to_be_visible()
        rows = attempts(db, uid)
        require(len(posts) == len(rows) == 2 and all(r[2] for r in rows), "unexpected lesson evidence")
        require(not missing, "mixed subtraction: failed app asset")

    for section, hint in [(1, "Write an improper fraction."), (2, "Write a mixed number.")]:
        topic = "frac.mixed.convert"
        item = wire(f"lessons/{topic}/practice?count=2&kp_ordinal={section}", tok)["questions"][0]
        require(item["answer_hint"] == hint, "conversion HTTP hint disagrees with section")
        bookmark(wire, tok, topic, section, item)
        with browser.new_context(viewport={"width": 390, "height": 844}, storage_state=state) as ctx:
            missing = watch_assets(ctx, base)
            page = ctx.new_page()
            page.goto(base + "/learn?concept=" + topic)
            card = page.locator("div.clear-of-tabs:visible").filter(has=page.locator("form")).last
            expect(card.get_by_text(hint, exact=True)).to_be_visible()
            expect(card).not_to_contain_text("number, fraction or mixed number")
            require(not missing, "mixed conversion: failed app asset")
    require(attempts(db, uid) == rows, "looking at conversions affected progress")


def equivalent_feedback(browser, base, db, wire, capture_speech):
    from playwright.sync_api import expect

    tok, uid, state = learner(base, db, wire)
    topic = "frac.mixed.convert"
    # Select a served, reducible example and solve from its two operands only.
    # An exhausted pool is missing coverage, never a successful skip.
    for _ in range(6):
        items = wire(f"lessons/{topic}/practice?count=10&kp_ordinal=2", tok)["questions"]
        for item in items:
            a, b = map(int, re.findall(r"\d+", item["question"]))
            divisor = math.gcd(a, b)
            if divisor > 1 and a % b:
                break
        else:
            continue
        break
    else:
        raise ValueError("no reducible conversion for alternate-answer check")

    answer = f"{a//b} {(a%b)//divisor}/{b//divisor}"
    working = f"{a//b} {a%b}/{b}"
    link = f"{answer} = {working}."
    bookmark(wire, tok, topic, 2, item)
    with browser.new_context(viewport={"width": 390, "height": 844}, storage_state=state) as ctx:
        missing = watch_assets(ctx, base)
        page = ctx.new_page()
        page.set_default_timeout(12000)
        page.goto(base + "/learn?concept=" + topic)
        editor = page.locator("math-field:visible").last
        editor.click()
        page.keyboard.type(answer, delay=30)
        with page.expect_response(base + "/api/study/answer") as result:
            page.get_by_role("button", name="Check", exact=True).last.click()
        data = result.value.json()
        require(result.value.ok and data["correct"] and data["expected_answer"] == working,
                "simpler mixed number rejected or wrong key")
        feedback = page.locator("[data-feedback-card]").first
        expect(feedback).to_be_visible()
        explanation = data["explanation"]
        require(explanation.startswith(link) and explanation.count(working) > 1 and
                feedback.inner_text().count(link) == 1, "accepted fraction not linked to the worked solution")
        capture_speech(page)
        feedback.get_by_role("button", name="Read aloud", exact=True).click()
        utterances = page.evaluate("window.qaSpeech")
        require(len(utterances) == 1, "missing or repeated fraction explanation")
        verify_speech(explanation, utterances[0], "accepted equivalent mixed number")
        rows = attempts(db, uid)
        require(len(rows) == 1 and rows[0][0] == item["question"] and rows[0][2],
                "alternate answer not credited exactly once on the original question")
        require(not missing, "fraction feedback: failed app asset")


def split_topics(rules, shards=3):
    """Partition non-Lantern topics across presentation shards by section count."""
    require(shards >= 1, "invalid presentation shard count")
    buckets = [[] for _ in range(shards)]
    # Primary shard also checks lesson contracts, Lantern replay, interrupted
    # startup, phone flow and equivalent fractions, so weight it accordingly.
    loads = [45 if shards > 1 else 0] + [0] * (shards - 1)
    for topic, rows in rules.items():
        if topic == LANTERN:
            continue
        idx = min(range(shards), key=lambda i: (loads[i], i))
        buckets[idx].append(topic)
        loads[idx] += len(rows) - 1
    return buckets


def _sweep_topics(page, wire, session, topic_names, curriculum, rules, report):
    ctx = session["ctx"]
    base = session["base"]
    uid = session["uid"]
    tok = session["tok"]
    missing = session["missing"]
    capture_speech = session["capture_speech"]
    endpoint = "study/lesson-state"
    spoken = pictures = sections = 0
    for topic in topic_names:
        rows = rules[topic]
        lesson = curriculum[topic]
        for index in range(1, len(rows)):
            report["stage"] = f"{topic} section {index}"
            # Stay within the normal lesson-state write limit. Do not
            # disable rate controls or retry/ignore a 429 response.
            started = time.monotonic()
            q_item = wire(f"lessons/{topic}/practice?count=3&kp_ordinal={index}", tok)["questions"][0]
            seq = wire(endpoint, tok).get("client_seq", 0)
            wire(endpoint, tok, dict(client_seq=seq+1, concept_id=topic, kp_index=index-1, pending_question=q_item))
            label = f"{topic} section {index}"
            report["stage"] = f"{label} navigation"
            page.goto(base + "/learn?concept=" + topic, wait_until="domcontentloaded")
            report["stage"] = f"{label} presentation"
            try:
                n, m = check_section(page, topic, index, rows, lesson, capture_speech)
            except Exception as err:
                # Distinguish a stalled route from a broken example. Never log page contents.
                if type(err).__name__ == "TimeoutError":
                    state = page.evaluate("""() => {
                        if (document.querySelector('[data-testid="think-before-reveal"]')) return 'prediction'
                        if (document.querySelector('details[open]')) return 'explanation'
                        if (document.querySelector('math-field')) return 'input'
                        if (!/loading/i.test(document.body.innerText)) return 'other'
                        const assets = performance.getEntriesByType('resource')
                        if (assets.some(entry => new URL(entry.name).pathname.startsWith('/api/'))) return 'loading with API'
                        return window.next ? 'startup before API' : 'startup before runtime'
                    }""")
                    report["stage"] = f"{label} presentation {state}"
                raise
            require(not missing, label + ": failed app asset")
            require(page.evaluate("id => localStorage.mathua_guest_id === id", uid), f"{label} changed learner")
            spoken += n
            pictures += m
            sections += 1
            if sections % 25 == 0:
                print("Restored examples checked:", sections, flush=True)
                # Bound document history in one tab without changing the profile,
                # service worker, saved drafts or the server between sections.
                page.close()
                page = ctx.new_page()
            time.sleep(max(0, 0.7 - (time.monotonic() - started)))
    return page, sections, spoken, pictures


def run_worker(browser, base, db, wire, capture_speech, report, rules, topic_names):
    """Run a slice of restored section examples against an isolated server and learner."""
    tok, uid, state = learner(base, db, wire)
    ctx = browser.new_context(viewport={"width": 390, "height": 844}, storage_state=state)
    ctx.set_default_timeout(10000)
    missing = watch_assets(ctx, base)
    try:
        curriculum = {topic: wire(f"lessons/{topic}/kp") for topic in topic_names}
        posts = []
        ctx.on("request", lambda r: posts.append(True) if r.url.endswith(("/api/study/answer", "/api/auth/guest")) else None)
        page = ctx.new_page()
        session = dict(ctx=ctx, base=base, uid=uid, tok=tok, missing=missing, capture_speech=capture_speech)
        page, sections, spoken, pictures = _sweep_topics(
            page, wire, session, topic_names, curriculum, rules, report
        )
        with closing(sqlite3.connect(db.as_uri() + "?mode=ro", uri=True)) as c:
            require(not posts and not c.execute("SELECT 1 FROM attempts WHERE student_id=?", (uid,)).fetchone(),
                    "opening examples created an attempt or another learner")
        return sections, spoken, pictures
    finally:
        ctx.close()


def run_primary(browser, base, db, wire, capture_speech, report, rules, topic_names):
    """Run contract checks, primary example slice, Lantern replay and phone flows."""
    curriculum = {}
    count = 0
    # Bind this synthetic learner before the first document loads. Visiting the
    # landing page unlinked would start a competing guest registration.
    tok, uid, state = learner(base, db, wire)
    ctx = browser.new_context(viewport={"width": 390, "height": 844}, storage_state=state)
    ctx.set_default_timeout(10000)
    missing = watch_assets(ctx, base)
    report["stage"] = STAGES[0]
    try:
        for topic, rows in rules.items():
            lesson = wire(f"lessons/{topic}/kp")
            path = lesson["diagram"]
            require(path.startswith("/diagrams/") and path.endswith(".svg"), f"{topic}: bad diagram")
            asset = ctx.request.get(base + path, max_redirects=0)
            require(asset.ok, f"{topic}: missing diagram")
            count += inspect_lesson(topic, rows, lesson, asset.body())
            curriculum[topic] = lesson
        require(count >= 616, "reduced arithmetic coverage")
        report["live"].append(STAGES[0])
        print("Checked", len(curriculum), "lesson contracts and", count, "exact comparisons", flush=True)
        report["stage"] = STAGES[1]
        # Server-issued questions and bookmarks, never a mocked application or
        # alternate grading path. Seed access only. No credit for opening help.
        report["stage"] = "production math font preloads"
        verify_preloads(ctx, base)
        posts = []
        ctx.on("request", lambda r: posts.append(True) if r.url.endswith(("/api/study/answer", "/api/auth/guest")) else None)
        page = ctx.new_page()
        session = dict(ctx=ctx, base=base, uid=uid, tok=tok, missing=missing, capture_speech=capture_speech)
        page, sections, spoken, pictures = _sweep_topics(
            page, wire, session, topic_names, curriculum, rules, report
        )
        report["live"].append(STAGES[1])
        report["stage"] = STAGES[2]
        lantern_replay(page, base, capture_speech)
        require(not missing, "Lantern: failed app asset")
        report["live"].append(STAGES[2])
        report["stage"] = STAGES[3]
        interrupted_startup(browser, base, uid, state)
        with closing(sqlite3.connect(db.as_uri() + "?mode=ro", uri=True)) as c:
            require(not posts and not c.execute("SELECT 1 FROM attempts WHERE student_id=?", (uid,)).fetchone(),
                    "opening examples created an attempt or another learner")
        report["live"].append(STAGES[3])
        report["stage"] = STAGES[4]
        phone_question_flow(browser, base, db, wire)
        report["live"].append(STAGES[4])
        report["stage"] = STAGES[5]
        equivalent_feedback(browser, base, db, wire, capture_speech)
        report["live"].append(STAGES[5])
        return curriculum, count, sections, spoken, pictures
    finally:
        ctx.close()


def run(browser, base, db, wire, capture_speech, report):
    rules = inventory()
    topics = split_topics(rules, 1)[0]
    curriculum, count, sections, spoken, pictures = run_primary(
        browser, base, db, wire, capture_speech, report, rules, topics
    )
    require((sections, spoken, pictures) == (155, 306, 96), "incomplete presentation sweep")
    report["curriculum"] = dict(topics=len(curriculum), sections=sum(len(l["kps"]) for l in curriculum.values()),
                                comparisons=count, presented=sections, utterances=spoken, pictures=pictures,
                                lantern_replay=True)
