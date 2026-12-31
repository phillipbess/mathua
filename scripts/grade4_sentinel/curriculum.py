"""Curriculum contracts for the Grade 4 lesson API, deployed SVGs and issued answer forms."""
from collections import Counter
from fractions import Fraction
import hashlib
import json
from pathlib import Path
import re
from xml.etree import ElementTree

HERE = Path(__file__).resolve().parent
TOPICS, SECTIONS, DRAWS = 74, 156, 12
LANTERN = "arith.mult.double"
FIRST = ("arith.add.four_digit", 1)
NO_PREDICTION = {("arith.div.basic", 1), ("arith.div.concept", 2),
                 ("arith.mult.2_5_10", 1), ("arith.mult.tables", 1)}


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def normalize(text):
    # Keep units, signs, mixed-number spaces, thousands, money and angles distinct.
    text = text.replace(r"\$", "\x00").replace("$", "").replace("\x00", "$")
    for literal, symbol in [(r"{,}", ","), (r"\times", "×"), (r"\div", "÷"), (r"\circ", "°"),
                            ("^°", "°"), (r"\mathbf", ""), (r"\text", ""), (r"\,", " "),
                            (r"\cdot", "×"), ("−", "-"), (r"\ge", "≥"), (r"\le", "≤"),
                            (r"\to", "→"), (r"\ldots", "..."), ("**", "")]:
        text = text.replace(literal, symbol)
    text = re.sub(r"\\frac\{(\d+)\}\{(\d+)\}", r" \1/\2", text)
    text = re.sub(r"\\frac\{([^{}]+)\}\{(\d+)\}", r"(\1)/\2", text)
    text = re.sub(r"\\frac\{([^{}]+)\}\{([^{}]+)\}", r"(\1)/(\2)", text)
    return " ".join(text.replace("{", "").replace("}", "").split()).casefold()


def inventory(path=HERE / "lesson-meaning.txt"):
    """Each topic header pairs the description with visible SVG text.
    Each following line binds one prediction to its own worked result.
    """
    topics = {}
    topic = None
    for line in path.read_text(encoding="utf8").splitlines():
        if not line or line.startswith("#"):
            continue
        if line.startswith("@"):
            topic, alt, svg, shape = line[1:].split("|")
            require(re.fullmatch(r"[0-9a-f]{64}", shape), f"{topic}: missing diagram review")
            require(topic and topic not in topics, f"duplicate lesson {topic}")
            topics[topic] = [(alt, svg, shape)]
        else:
            prompt, worked = line.split("|")
            require(topic and (prompt == "-") == ((topic, len(topics[topic])) in NO_PREDICTION),
                    f"{topic}: missing or unreviewed prediction")
            topics[topic].append((prompt, worked))
    require(len(topics) == TOPICS and sum(len(v)-1 for v in topics.values()) == SECTIONS
            and all(len(v) > 1 for v in topics.values()), "incomplete curriculum inventory")
    return topics


def contains(text, expected):
    # A fragment of a decimal, fraction, grouped number or word is not a
    # match. An ordinary comma or period at the end of a clause is fine.
    left = r"(?<![a-z])" if expected[0].isalpha() else ""
    right = r"(?![a-z])" if expected[-1].isalpha() else ""
    if expected[0].isdigit():
        left = r"(?<!\d)(?<!\d[.,/])"
    if expected[-1].isdigit():
        right = r"(?!\d|[.,/]\d)"
    body = re.escape(expected.casefold()).replace(r",\ ", r",\s*")
    return re.search(left + body + right, text) is not None


def evidence(actual, anchors, label):
    if anchors == "-":
        require(not actual.strip(), label + ": unexpected prediction")
        return
    text = normalize(actual)
    for expected in anchors.split("~"):
        require(expected and contains(text, expected), f"{label}: missing {expected!r}")


def svg_text(body):
    root = ElementTree.fromstring(body)
    require(root.tag == "{http://www.w3.org/2000/svg}svg" and root.get("viewBox"), "missing SVG diagram")
    # LessonDiagram drops these elements when it sanitizes an inline asset.
    removed = {"use", "style", "script", "foreignObject", "image"}
    require(not any(el.tag.split("}")[-1] in removed for el in root.iter()), "unsupported diagram elements")
    return " ".join("".join(el.itertext()) for el in root.iter() if el.tag.endswith("}text"))


def drawing(body):
    """Detect moved, removed or recolored marks even when all wording survives.
    Ignore indentation, accessibility metadata, font choice and attribute order.
    """
    marks = []
    for element in ElementTree.fromstring(body).iter():
        tag = element.tag.split("}")[-1]
        if tag in ("title", "desc"):
            continue
        attrs = sorted((k, " ".join(v.split())) for k, v in element.attrib.items()
                       if k not in ("role", "id", "font-family") and not k.startswith("aria-"))
        label = " ".join("".join(element.itertext()).split()) if tag == "text" else ""
        marks.append((tag, attrs, label))
    return hashlib.sha256(json.dumps(marks, separators=(",", ":")).encode()).hexdigest()


def verify_art(body, rules, label):
    evidence(svg_text(body), rules[1], label + " diagram")
    require(drawing(body) == rules[2], label + ": changed drawing, review its marks and labels")


def check_choice_counts(items, scan):
    # Count visible alternatives independently of the Go grader. One option
    # per question is correct. The others must each exercise first feedback.
    counts = Counter()
    for item in items:
        options = re.findall(r"(?m)^[A-D]\)\s*\S", item["Question"])
        if options:
            require(2 <= len(options) <= 4, "invalid option count")
            counts["guided_choices" if item["KP"] else "default_choices"] += len(options)-1
            continue
        # Independently count the possible nonnegative neighbors in ones and
        # tens. A one-digit key has no tens place. A zero cannot go lower.
        key = item["Answer"].strip()
        if re.fullmatch(r"[0-9]+|[1-9][0-9]{0,2}(?:,[0-9]{3})+", key):
            value = int(key.replace(",", ""))
            counts["guided_neighbors" if item["KP"] else "default_neighbors"] += 4 if value >= 10 else 2 if value else 1
    for key in ("default_choices", "guided_choices", "default_neighbors", "guided_neighbors"):
        require(counts[key] > 0 and counts[key] == scan[key], f"first feedback coverage mismatch: {key}")


def forms(path, digest, scan):
    body = path.read_bytes()
    require(hashlib.sha256(body).hexdigest() == digest, "wrong answer form handoff")
    expected = Counter({(topic, kp): DRAWS for topic, rows in inventory().items() for kp in range(len(rows))})
    items = json.loads(body)
    require(Counter((i["Topic"], i["KP"]) for i in items) == expected, "missing or repeated form sections")
    require(all(type(i["KP"]) is int and type(i["Whole"]) is bool and i["Question"].strip()
                and i["Answer"].strip() and i["Hint"].strip() for i in items), "invalid form fixture")
    check_choice_counts(items, scan)
    return len(items)


FRACTIONS = {2: "half", 3: "third", 4: "fourth", 5: "fifth", 6: "sixth", 8: "eighth",
             10: "tenth", 12: "twelfth", 100: "hundredth"}
SHORT_UNITS = {"g": "gram", "kg": "kilogram", "cm": "centimeter", "m": "meter", "km": "kilometer",
               "ft": "foot", "yd": "yard", "lb": "pound", "oz": "ounce", "hr": "hour",
               "min": "minute", "sec": "second", "l": "liter", "ml": "milliliter", "sq": "square"}
UNITS = ["dollar", "cent", "inch", "degree", "square", "row", "column", "light", "cup",
         "mile", "shell", "jump", *FRACTIONS.values(), *SHORT_UNITS.values()]
TOKENS = re.compile(r"\d+(?:\.\d+)?|[=<>≥≤×÷°+]|(?<=\s)-(?=\s)|\b(?:"
                    + "|".join(UNITS) + r")s?\b")


def price(match):
    whole, cents = int(match[1].replace(",", "")), int(match[2] or "0")
    return (f" {whole} dollar " if whole or not cents else "") + (f" {cents} cent " if cents else "")


def fraction(match):
    name = FRACTIONS.get(int(match[2]), "over " + match[2])
    return match[1] + " " + name + " "


def signals(value, *, spoken=False):
    """Compare quantities, operation order and units independently of prose and punctuation."""
    text = value.casefold()
    if not spoken:
        text = normalize(re.sub(r"\\text\{\s*in\s*\}", " inch ", re.sub(r"^\s*-\s+", " ", value, flags=re.M)))
        # Distinguish a mathematical comparison from a sequence arrow.
        text = text.replace("->", "→")
        text = re.sub(r"(\d|\))\s*x\s*(?=\d|\()", r"\1 × ", text)
        text = re.sub(r"\$([\d,]*\d)(?:\.(\d{2}))?", price, text).replace("¢", " cent ")
        text = re.sub(r"(\d+)/(\d+)", fraction, text)
        text = re.sub(r"(\bft\s*=\s*\d+)\s+in\b", r"\1 inch", text)
        text = re.sub(r"(?<=\d)\s+(%s)\b" % "|".join(SHORT_UNITS), lambda m: " " + SHORT_UNITS[m[1]], text)
        text = re.sub(r"\bsquare ft\b", "square foot", text)
        text = text.replace("in cm", "in centimeters").replace("? ft", "? foot")
        text = text.replace("°", " degree ")
    else:
        for phrase, op in [("product of", "×"), ("sum of", "+"), ("difference between", "-")]:
            text = re.sub(phrase + r" (\d+) and (\d+)", r"\1 " + op + r" \2", text)
    text = text.replace("feet", "foot").replace("inches", "inch").replace("halves", "half")
    for word, op in [("is less than or equal to", "≤"), ("is greater than or equal to", "≥"),
                     ("is greater than", ">"), ("is less than", "<"), ("times", "×"),
                     ("divided by", "÷"), ("equals", "="), ("plus", "+"), ("minus", "-")]:
        text = re.sub(r"\b" + word + r"\b", " " + op + " ", text)
    return [m[0].removesuffix("s") for m in TOKENS.finditer(text.replace(",", ""))]


def verify_speech(raw, spoken, label):
    require(spoken and not re.search(r"[\\{}$*×÷<>°]|times times|minus is greater|\d/\d", spoken), f"{label}: raw math in speech")
    require(signals(raw) == signals(spoken, spoken=True), f"{label}: spoken mathematics differs")


# Only arithmetic expressions made entirely of numeric terms are eligible.
# Never evaluate code or try to "solve" prose or a deliberately incorrect
# prediction. Use rationals so that a decimal or a tie is exact.
def value(expr):
    import ast

    def visit(node):
        if isinstance(node, ast.Constant) and type(node.value) in (int, float):
            return Fraction(ast.get_source_segment(expr, node))
        if isinstance(node, ast.UnaryOp) and isinstance(node.op, ast.USub):
            return -visit(node.operand)
        if isinstance(node, ast.BinOp):
            a, b = visit(node.left), visit(node.right)
            if isinstance(node.op, ast.Add):
                return a + b
            if isinstance(node.op, ast.Sub):
                return a - b
            if isinstance(node.op, ast.Mult):
                return a * b
            if isinstance(node.op, ast.Div):
                return a / b
        raise ValueError("not a scalar expression")

    expr = expr.replace("×", "*").replace("÷", "/").strip()
    expr = re.sub(r"(?<=\d),(?=\d{3}\b)", "", expr)
    expr = re.sub(r"(\d+)\s+(\d+)/(\d+)", r"(\1 + \2/\3)", expr)
    # Simple fractions act as a single operand even after a division sign.
    expr = re.sub(r"(\d+)/(\d+)", r"(\1/\2)", expr)
    return visit(ast.parse(expr, mode="eval").body)


# Base units stay separate so a quantity cannot convert from length to
# mass, a second to a meter or a length to an area. Only the small set of
# displayed Grade 4 conversions is evaluated here.
MEASURE = {
    "km": ("metric", 100000), "m": ("metric", 100), "cm": ("metric", 1),
    "yd": ("customary", 36), "ft": ("customary", 12), "in": ("customary", 1),
    "kg": ("mass", 1000), "g": ("mass", 1), "lb": ("weight", 16), "oz": ("weight", 1),
    "hr": ("time", 3600), "min": ("time", 60), "sec": ("time", 1),
    "l": ("volume", 1000), "ml": ("volume", 1),
}
PART = r"([\d,]+) (" + "|".join(MEASURE) + r")\b"


def scalar_statement(expr, label):
    expr = re.sub(r"\s*=\s*", " = ", expr)
    dividend = re.fullmatch(r"([\d,]+)\s*÷\s*(\d+) = (\d+)\s*(?:r|remainder)\s*(\d+)", expr)
    if dividend:
        a, b, q, r = [int(s.replace(",", "")) for s in dividend.groups()]
        require(b > 0 and divmod(a, b) == (q, r), f"{label}: check quotient and remainder {expr}")
        return f"{a}={b}×{q}+{r}"
    parts = expr.split(" = ")
    if len(parts) > 1:
        if parts[0] == "n" and len(parts) > 2:
            parts.pop(0)
        last = re.fullmatch(r"([\d,]+) (" + "|".join(MEASURE) + r")", parts[-1])
        if last:
            dimension, step = MEASURE[last[2]]
            for i, part in enumerate(parts):
                if re.fullmatch(PART + r"(?: " + PART + r")?", part):
                    units = re.findall(PART, part)
                    require(all(MEASURE[u][0] == dimension for _, u in units), f"{label}: unit mismatch {expr}")
                    parts[i] = "(" + "+".join(f"{n}×{MEASURE[u][1]}" for n, u in units) + f")/{step}"
        expr = " = ".join(parts)
    return expr.replace("$", "").replace(" tens", " × 10")


def arithmetic(raw, label):
    import operator
    ops = {"=": operator.eq, "<": operator.lt, ">": operator.gt, "≥": operator.ge, "≤": operator.le}
    count = 0
    # Match the opening delimiter exactly. An unmatched half of a display
    # delimiter otherwise pairs with the next inline example and hides it.
    for _, span in re.findall(r"(?<![\\$])(\${1,2})(?!\$)((?:\\\$|[^$])+?)(?<!\\)\1(?!\$)", raw):
        expr = scalar_statement(normalize(span).replace("°", ""), label)
        if not re.fullmatch(r"[0-9,.+÷×()=<>≥≤/ \-]+", expr):
            continue
        pieces = re.split("([=<>≥≤])", expr)
        if len(pieces) < 3 or not all(p.strip() for p in pieces):
            continue
        try:
            values = [value(p) for p in pieces[::2]]
        except (SyntaxError, ValueError):
            continue
        except ZeroDivisionError as exc:
            raise ValueError(label + ": division by zero") from exc
        for a, op, b in zip(values, pieces[1::2], values[1:]):
            require(ops[op](a, b), f"{label}: check {expr}")
            count += 1
    return count


PLACE_UNITS = {
    "ones": 1, "tens": 10, "hundreds": 100, "thousands": 1000,
    "ten-thousands": 10000, "hundred-thousands": 100000, "millions": 1000000,
}
SMALL_WORDS = {"one": 1, "two": 2, "three": 3, "ten": 10, "hundred": 100, "thousand": 1000}


def _parse_int(token):
    t = token.strip().casefold().replace(",", "")
    return SMALL_WORDS[t] if t in SMALL_WORDS else int(t)


def _digit_value_in(number, digit, expected_val):
    if digit <= 0 or expected_val <= 0 or expected_val % digit != 0:
        return False
    place = expected_val // digit
    if place <= 0:
        return False
    p = 1
    while p < place:
        p *= 10
    return p == place and (number // place) % 10 == digit


def verify_place_shift_direction(text, label, *, require_shift=False):
    """Require left-shift place-value examples to move from smaller to larger place values."""
    norm = normalize(text)
    two_number = 0
    named = 0
    # Form 1: "Between A (vA) and B (vB), the D moves K step(s) left ... M times"
    pat_between = re.compile(
        r"between\s+([\d,]+)\s*\(\s*([\d,]+)\s*\)\s+and\s+([\d,]+)\s*\(\s*([\d,]+)\s*\)"
        r"[^.\n]*?\bthe\s+(\d)\s+moves?\s+(\d+|one|two|three)\s+(?:steps?|places?)\s+(?:farther\s+)?left"
        r"[^.\n]*?\b([\d,]+|ten|hundred|thousand)\s+times"
    )
    for m in pat_between.finditer(norm):
        n1, v1, n2, v2, d, steps, mult = (_parse_int(g) for g in m.groups())
        require(_digit_value_in(n1, d, v1) and _digit_value_in(n2, d, v2),
                f"{label}: place shift digit values do not match numbers ({n1}:{v1}, {n2}:{v2})")
        require(v2 > v1 and v2 == v1 * mult and mult == 10 ** steps,
                f"{label}: left shift reverses place order or multiplier ({v1} -> {v2}, {steps} left, {mult}x)")
        two_number += 1

    # Form 2: "In A, the D is worth vA. In B, the D is K place(s) farther left ... worth vB, M times"
    pat_in = re.compile(
        r"in\s+([\d,]+)\s*,\s*the\s+(\d)\s+is\s+worth\s+([\d,]+)\s*\.\s*"
        r"in\s+([\d,]+)\s*,\s*the\s+(\d)\s+is\s+(\d+|one|two|three)\s+(?:steps?|places?)\s+(?:farther\s+)?left"
        r"[^.\n]*?\.\s*(?:now\s+)?it\s+is\s+worth\s+([\d,]+)\s*,\s*([\d,]+|ten|hundred|thousand)\s+times"
    )
    for m in pat_in.finditer(norm):
        n1, d1, v1, n2, d2, steps, v2, mult = (_parse_int(g) for g in m.groups())
        require(d1 == d2 and _digit_value_in(n1, d1, v1) and _digit_value_in(n2, d2, v2),
                f"{label}: place shift digit values do not match numbers ({n1}:{v1}, {n2}:{v2})")
        require(v2 > v1 and v2 == v1 * mult and mult == 10 ** steps,
                f"{label}: left shift reverses place order or multiplier ({v1} -> {v2}, {steps} left, {mult}x)")
        two_number += 1

    # Form 3: "moving K steps left (from <start_place> to <end_place>) ... M times"
    pat_named = re.compile(
        r"(?:moving\s+)?(\d+|one|two|three)\s+(?:steps?|places?)\s+(?:farther\s+)?left\s*"
        r"\(\s*(?:from\s+)?([a-z-]+)\s+(?:to|vs\.?)\s+([a-z-]+)\s*\)"
        r"[^.\n]*?\b([\d,]+|ten|hundred|thousand)\s+times"
    )
    for m in pat_named.finditer(norm):
        steps, start_name, end_name, mult = _parse_int(m.group(1)), m.group(2), m.group(3), _parse_int(m.group(4))
        require(start_name in PLACE_UNITS and end_name in PLACE_UNITS,
                f"{label}: unknown place names ({start_name} -> {end_name})")
        s_unit, e_unit = PLACE_UNITS[start_name], PLACE_UNITS[end_name]
        require(e_unit > s_unit and e_unit == s_unit * (10 ** steps) and mult == 10 ** steps,
                f"{label}: named left shift reverses place order or multiplier ({start_name} -> {end_name}, {steps} left, {mult}x)")
        named += 1

    if require_shift:
        require(two_number >= 1 and named >= 1,
                f"{label}: missing checked two-number or named place-shift example (two_number={two_number}, named={named})")
    return two_number + named


def inspect_lesson(topic, rows, lesson, diagram):
    require(topic == lesson["concept_id"] and len(lesson["kps"]) == len(rows)-1,
            f"{topic}: incorrect lesson or section count")
    evidence(lesson["diagram_alt"], rows[0][0], topic + " description")
    verify_art(diagram, rows[0], topic)
    count = sum(arithmetic("$" + el.text + "$", topic + " diagram")
                for el in ElementTree.fromstring(diagram).iter() if el.tag.endswith("}text") and el.text)
    for i, kp in enumerate(lesson["kps"], 1):
        label = f"{topic} section {i}"
        require(kp["label"].strip() and kp["subgoals"] and not kp.get("visual"), label + ": review section metadata")
        require(kp.get("diagram_first", False) is ((topic, i) == FIRST), label + ": illustration order")
        evidence(kp.get("think_prompt", ""), rows[i][0], label + " prompt")
        evidence(kp["worked_example"], rows[i][1], label + " result")
        verify_place_shift_direction(
            kp["worked_example"],
            label + " place shift",
            require_shift=(topic == "arith.place.thousands" and i == 2),
        )
        count += arithmetic(kp.get("think_prompt", ""), label)
        count += arithmetic(kp["worked_example"], label)
    return count
