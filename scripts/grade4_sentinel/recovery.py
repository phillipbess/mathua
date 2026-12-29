"""An empty assignment queue is not proof. A fresh retry must exercise the missed decision."""
from contextlib import closing
import re
import sqlite3
from urllib.parse import parse_qs, urlsplit

from curriculum import inventory, require

STAGES = ["quiet queue and saved lessons", "ones-digit contrast", "factor direction contrast"]
STATE = "study/lesson-state"


def bookmark(wire, token, concept, section, item):
    seq = wire(STATE, token).get("client_seq", 0) + 1
    wire(STATE, token, dict(client_seq=seq, concept_id=concept, kp_index=section-1, pending_question=item))
    state = wire(STATE+"?concept="+concept, token)["state"]
    require(state["pending_question"]["question"] == item["question"], concept + ": wrong restored question")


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


def run(browser, base, db, wire, report):
    report["stage"] = STAGES[0]
    guest = wire("auth/guest", body={"name": "Guest"})
    uid, token = guest["student_id"], guest["token"]
    with closing(sqlite3.connect(db)) as c, c:
        c.execute("update students set diagnostic_completed=1 where id=?", (uid,))
        c.executemany("""insert into concept_progress(student_id,concept_id,status,attempts)
                         values(?,?,'MASTERED',5)""", [(uid, topic) for topic in inventory()])
    state = {"cookies": [], "origins": [{"origin": base, "localStorage": [
        {"name": "mathua_guest_id", "value": uid}, {"name": "mathua_guest_token", "value": token}]}]}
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
