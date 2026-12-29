# Running Grade 4 Sentinel

Run from a clean checkout of the commit under review. Use the Go version in `go.mod`, a CGO compiler, Node 24.22.1 or later in the 24.x series, Python 3.12 and an installed browser. The workflow in [grade4-sentinel.yml](../../.github/workflows/grade4-sentinel.yml) installs dependencies and runs these checks on Linux.

```sh
go mod download
npm ci --prefix web/next-app
python -m pip install playwright==1.59.0
python -m playwright install chromium
python -B -m unittest discover -s scripts/grade4_sentinel -p test_journey.py
python -B scripts/grade4_sentinel/journey.py --channel chromium --reports ../nightfall-qa
```

Use `--channel msedge` on a Windows host with Edge, or `--channel chrome` with Chrome. Set `CC` for CGO if needed. Keep the output directory outside the checkout and give concurrent runs separate destinations. Each run begins with HOLD and uses a temporary database and isolated browser profiles. There is no need for a family account or an existing browser session.

Sentinel builds in a temporary directory using the same default Next compiler as the packaged export. Reserve room for one temporary copy of the installed web dependencies. The browser checks that all four declared math font preloads resolve to WOFF2 assets. For two-part long division it also checks that unfinished responses can be resumed and never reach grading, then matches a completed response to SQLite.

## What the result establishes

* [journey.py](journey.py) names the required Go groups and browser stages. The production Go service, exported web app and disposable SQLite data must agree on the same submitted answer. A skipped group, missing browser step or dirty checkout fails the run.
* After a parent restores a saved learner in a second tab, releasing an earlier guest registration must leave that choice intact. Home must request the selected learner’s next task, the parent lock must work and no attempt can be added. Client tests separately cover expired sessions, concurrent renewal and clearing the profile.
* A successful draft write requires the correct POST body, acknowledgment and fresh server read. The two-tab cases exercise both delivery orders, an automatic next question, edits, clearing and a service restart. A draft belongs to its original question. Home follows the most recent intentional switch.
* When a learner edits a draft, the browser clicks the original center of Check. It tests all five routes and the Lantern warm-up at two widths. A button that moved out of reach cannot pass just because a test driver found its new location.
* In Timed Quiz the browser closes the first feedback card by reloading the page. The last question of a two-question quiz must still say 2 of 2. The browser verifies the feedback once, answers the second question, and compares the 50% result with both timed items and the two saved attempts.
* The real fraction editor must reopen an incomplete fraction with an editable blank. The browser fills the blank and taps the same spot twice to move each strip counter from 9 to 11. These edits must leave the score unchanged.
* [recovery.py](recovery.py) checks the quiet queue with scheduler-only access to all 74 topics. Home and Sky must distinguish saved activities from independent evidence. Two intentional misses must each trigger a different, fresh decision without recording a second attempt. A separate learner recovers on a parity product, loses the connection during the next question and retries it. The next product must contrast with the successful retry. The same tab, a new Sky link, a second open tab and a fresh browser context must agree on the completed round. SQLite must retain exactly the three submitted practice answers. The Go controls require independent records for the completion claim, including the three Lantern dimensions, and reconstruct the parent next step after a restart.
* A finished Lantern wall and a genuinely available follow-up require different prerequisite guidance. The browser checks two dependent lessons, the review link and unchanged attempts. Go walks all direct dependents, including after a restart. Three separate practice journeys revisit a missed exact multiple, list of multiples or square factor with a different question.
* A separate 390-pixel browser completes the three independent multiplication questions, verifies one star, works on factors, takes a fresh check and opens the first Area Model problem. Six distinct correct quiz records must be present. A reload alone cannot generate a second check. This uses the existing assessment gate, evidence floor and unused questions. A separate learner corrects a single misplaced mark on a restored plot and reloads it again without scoring.
* The browser measures opaque text and fill on the Sky prerequisite, open, resume and detail links, the return action and the fresh lesson check. Each state must reach 4.5 to 1 at rest, with the pointer over the control and on focus. If a design introduces a gradient or transparency, review the resulting pixels and update the check before accepting the new design.
* [routes.py](routes.py) drives Starting Check, Learn, Review, Quiz and Timed Quiz at 390 and 1280 CSS pixels. Each receives an unfinished fraction, a reload, an intentional clear, a wrong form and a malformed comma. Only the final complete answer should reach the grader. The narrow run uses a genuine miss and the wide run uses an independently computed correct result. Fixtures prepare access. They do not establish natural placement or progression.
* On a phone-width plot question, pressing Enter while the denominator is empty must leave the item unscored. Typing 7/2 immediately followed by Enter must agree in the live editor, request and one saved practice row. The expected verdict is computed separately from the displayed plot.
* [curriculum.py](curriculum.py) verifies the exact handoff to [the TypeScript form guard](../../web/next-app/test/answerFormat.test.ts). Every section and topic-level pool contributes 12 generated samples. The Go grader must accept the key and the browser guard must permit it. The separate scan samples 300 items per pool. Every topic must have a worked-example rule. A missing required quantity, an uncovered topic or a known reverse fact blocks the check. These rules target specific examples, not every possible way to express the same idea.
* [lesson-meaning.txt](lesson-meaning.txt) ties each prediction to its worked result and each description to diagram labels and drawing geometry. [presentation.py](presentation.py) checks the deployed API, rendered math, sanitized pictures and speech requests from every restored standard section. It checks the custom Lantern replay separately. Speech checks capture the text sent to a local voice. A human still needs to listen on the target device.
* A PASS covers these synthetic cases. It cannot certify all wording, the visual meaning of a new drawing, every possible generated question, delayed learning or release readiness.

## Investigating a failure

Read `journey-latest.json` for the failing stage, commit, tree, runner fingerprint and seed. Set `NIGHTFALL_REPLAY_SEED` to the recorded integer to replay the paired generator sample. Independent fresh draws, timing and live sessions can change. On failure, look up the runner file, function and line under `location` on that revision. A browser policy error is tagged separately. The check keeps the app's content security policy enabled. For Review and Timed Quiz it first verifies that a draft exists and then observes its removal after grading. Browser logs and credentials are excluded from the receipt.

Keep a failing example and a nearby valid contrast. When a lesson intentionally changes, check the mathematics and the rendered diagram before changing the corresponding line in the inventory. The final field on each topic header is returned by `curriculum.drawing(svg_bytes)`. It covers the drawing and visible labels, independent of XML attribute order, indentation and font choice. Never regenerate the expectations in the check itself.

## Updating the family branch

Push the reviewed commit to `family/grade4-candidate/<name>` on the fork. Wait for the **Grade 4 Sentinel** check on that exact commit, then fast-forward `family/grade4` to it or use a pull request targeting the family branch. Recheck any changed commit. The workflow has no path exclusions and runs again on the destination branch. Only the scoped JSON result is uploaded. The wider report, historical defect catalog and pilot approvals remain separate.
