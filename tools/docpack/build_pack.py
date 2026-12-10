#!/usr/bin/env python3
"""Dissolve the exported training-plan document (markdown) into a content pack.

The pack is a JSON file of independent "modules" (pillars, routine, rotation,
weeks, songs, review checklist, ...). The app never stores the original
document; it only reads the pack. Run:

    python3 build_pack.py source.md en_overlay.json ../../pack/rhythm-guitar-voice.json

Strings that exist in more than one language are objects such as
{"pt-BR": "...", "en": "..."}. The overlay file adds English where available;
the app falls back to pt-BR for anything not translated.
"""
import json
import re
import sys

PILLAR_BY_HEADING = {
    "Tempo e groove": "tempo",
    "Mão direita": "right",
    "Mão esquerda e acordes": "left",
    "Ouvido e teoria prática": "ear",
    "Voz": "voice",
    "Coordenação e palco": "stage",
}
PILLAR_BY_LABEL = {
    "Tempo e mão direita": "right",
    "Acordes": "left",
    "Ouvido": "ear",
    "Voz": "voice",
    "Coordenação e repertório": "stage",
}
DAYS = {"Segunda": 1, "Terça": 2, "Quarta": 3, "Quinta": 4, "Sexta": 5, "Sábado": 6, "Domingo": 7}


def pt(s):
    return {"pt-BR": s.strip()}


def clean(s):
    return re.sub(r"\*\*", "", s).strip()


def slug(s):
    s = clean(s).lower()
    for a, b in (("ã", "a"), ("á", "a"), ("â", "a"), ("é", "e"), ("ê", "e"), ("í", "i"), ("ó", "o"), ("ô", "o"), ("õ", "o"), ("ú", "u"), ("ç", "c")):
        s = s.replace(a, b)
    return re.sub(r"[^a-z0-9]+", "-", s).strip("-")


class Doc:
    def __init__(self, text):
        self.lines = text.split("\n")

    def section(self, heading, level, direct=False):
        """Return lines of the section whose heading equals `heading`, up to the next heading of <= level
        (or up to any heading when direct=True)."""
        prefix = "#" * level + " "
        start = None
        for i, ln in enumerate(self.lines):
            if ln.startswith(prefix) and ln[len(prefix):].strip() == heading:
                start = i + 1
                break
        if start is None:
            for i, ln in enumerate(self.lines):
                if ln.startswith(prefix) and ln[len(prefix):].strip().startswith(heading):
                    start = i + 1
                    break
        if start is None:
            raise KeyError(heading)
        out = []
        for ln in self.lines[start:]:
            m = re.match(r"^(#+) ", ln)
            if m and (direct or len(m.group(1)) <= level):
                break
            out.append(ln)
        return out

    def starting(self, prefix_text, level):
        p = "#" * level + " " + prefix_text
        for ln in self.lines:
            if ln.startswith(p):
                return ln[len("#" * level + " "):].strip()
        raise KeyError(prefix_text)


def table(lines):
    rows = [ln for ln in lines if ln.startswith("|")]
    out = []
    for r in rows:
        cells = [c.strip() for c in r.strip().strip("|").split(" | ")]
        out.append(cells)
    return out[1:] if out else out  # drop header row


def table_with_header(lines):
    rows = [ln for ln in lines if ln.startswith("|")]
    cells = [[c.strip() for c in r.strip().strip("|").split(" | ")] for r in rows]
    return cells[0], cells[1:]


def paragraphs(lines):
    return [ln.strip() for ln in lines if ln.strip() and not ln.startswith("|") and not ln.startswith("- ") and not re.match(r"^\d+\. ", ln.strip())]


def bullets(lines):
    return [clean(re.sub(r"^- ", "", ln)) for ln in lines if ln.startswith("- ")]


def labeled_items(lines):
    """Parse '**Label.** text' paragraphs/bullets; bullets under a label-only line attach to it."""
    items = []
    intro = []
    cur = None
    for ln in lines:
        s = ln.strip()
        if not s or s.startswith("|"):
            continue
        m = re.match(r"^(?:- |\d+\. )?\*\*(.+?)\*\*\s*(.*)$", s)
        if m and (s.startswith("**") or s.startswith("- **") or re.match(r"^\d+\. \*\*", s)):
            label = m.group(1).strip().rstrip(".:")
            text = m.group(2).strip()
            is_bullet = s.startswith("- ") or re.match(r"^\d+\. ", s) is not None
            if is_bullet and cur is not None and cur.get("_open") and not cur["text"]:
                # a bold bullet under an open label: treat as a child bullet
                cur["items"].append(clean(s.lstrip("- ")))
                continue
            cur = {"label": label, "text": text, "items": [], "_open": not text}
            items.append(cur)
        elif s.startswith("- ") or re.match(r"^\d+\. ", s):
            txt = clean(re.sub(r"^(- |\d+\. )", "", s))
            if cur is not None:
                cur["items"].append(txt)
            else:
                intro.append(txt)
        else:
            if cur is not None and not cur["text"] and not cur["items"]:
                cur["text"] = clean(s)
            elif cur is None:
                intro.append(clean(s))
            else:
                intro.append(clean(s))
    for it in items:
        it.pop("_open", None)
    return intro, items


def parse_title_artist(raw):
    raw = raw.strip()
    m = re.match(r"^(.*)\(([^()]*)\)\s*$", raw)
    if m:
        return m.group(1).strip(), m.group(2).strip()
    return raw, ""


def mmss(s):
    m, sec = s.split(":")
    return int(m) * 60 + int(sec)


def build(src_path, overlay_path):
    doc = Doc(open(src_path, encoding="utf-8").read())
    if overlay_path == "py":
        import importlib.util, os
        spec = importlib.util.spec_from_file_location("en_overlay", os.path.join(os.path.dirname(os.path.abspath(__file__)), "en_overlay.py"))
        mod = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(mod)
        overlay = mod.O
    else:
        overlay = json.load(open(overlay_path, encoding="utf-8")) if overlay_path else {}

    pack = {
        "schema": 1,
        "id": "rhythm-guitar-voice",
        "version": "1.0.0",
        "locales": ["pt-BR", "en"],
        "title": {"pt-BR": "Treino contínuo de guitarra base e voz", "en": "Lifelong rhythm guitar and voice training"},
    }

    # pillars
    _, rows = table_with_header(doc.section("Como o treino funciona", 2, direct=True))
    pillar_ids = ["tempo", "right", "left", "ear", "voice", "stage"]
    pack["pillars"] = []
    for pid, r in zip(pillar_ids, rows[:6]):
        pack["pillars"].append({"id": pid, "name": pt(re.sub(r"^\d+\.\s*", "", r[0])), "trains": pt(r[1]), "why": pt(r[2])})

    # cycles 1-3
    cycles = []
    sec = doc.section("Os três primeiros ciclos (12 semanas até o show)", 3)
    _, rows = table_with_header(sec)
    for r in rows:
        a, b = [int(x) for x in re.findall(r"\d+", r[1])][:2]
        cycles.append({"id": int(r[0]), "weeks": [a, b], "theme": pt(r[2]), "milestone": pt(r[3])})
    pack["cycles"] = cycles
    pack["planNote"] = pt(" ".join(paragraphs(sec)))

    # metronome rules (config + text)
    pack["metronome"] = {
        "startPercent": 70,
        "stepBpm": 5,
        "cleanToAdvance": 3,
        "errorsToDrop": 2,
        "dropBpm": 10,
        "cleanupMinutes": 5,
        "clickOnOneFromCycle": 2,
        "rules": [pt(b) for b in bullets(doc.section("Metrônomo: a regra dos 70% e do 3 de 3", 3))],
    }

    # timbres
    _, rows = table_with_header(doc.section("Dois timbres: lupa e banda", 3))
    pack["timbres"] = [{"id": slug(r[0]), "name": pt(r[0]), "how": pt(r[1]), "use": pt(r[2]), "share": pt(r[3])} for r in rows]

    # care
    care = doc.section("Cuidados com a voz", 3)
    cb = bullets(care)
    stop_lines = [clean(ln) for ln in care if ln.startswith("**Pare na hora se:**") or ln.startswith("**Procure um") or ln.startswith("**Se você canta")]
    pack["care"] = {"rules": [pt(x) for x in cb], "alerts": [pt(x) for x in stop_lines]}

    # routine
    sec = doc.section("Rotina diária: 5 blocos em cerca de 75 minutos", 2, direct=True)
    _, rows = table_with_header(sec)
    routine = []
    for i, r in enumerate(rows):
        mins = int(re.findall(r"\d+", r[1])[0])
        routine.append({"id": "b%d" % i if i < len(rows) - 1 else "log", "minutes": mins, "title": pt(re.sub(r"^\d+\.\s*", "", r[0])), "desc": pt(r[2])})
    pack["routine"] = {"standard": routine}
    pack["routine"]["shortDayNote"] = pt(paragraphs(doc.section("Rotação da semana", 3))[-1])
    c3 = doc.section("Ciclo 3 (semanas 9 a 12): resistência e show", 2, direct=True)
    _, rows = table_with_header(c3)
    setp = []
    for i, r in enumerate(rows):
        nums = [int(x) for x in re.findall(r"\d+", r[1])]
        setp.append({"id": ["warmup", "maint", "voice", "set", "log"][i], "minutes": nums[-1] if len(nums) > 1 else nums[0], "title": pt(r[0]), "desc": pt(r[2])})
    pack["routine"]["setPhase"] = setp
    pack["routine"]["setPhaseFromWeek"] = 9

    # warm-up
    wu = doc.section("Aquecimento (10 min)", 3)
    hands, voice, cur = [], [], None
    for ln in wu:
        if ln.startswith("**Mãos"):
            cur = hands
        elif ln.startswith("**Voz"):
            cur = voice
        elif ln.startswith("- ") and cur is not None:
            cur.append(pt(clean(ln[2:])))
    pack["warmup"] = {"hands": hands, "voice": voice}

    # rotation
    rows = table(doc.section("Rotação da semana", 3))
    pack["rotation"] = [{"day": DAYS[r[0]], "rest": r[1].strip().lower().startswith("descanso"), "guitar": pt(r[1]), "voice": pt(r[2])} for r in rows]

    # ladder + dissociation + lyric map + lost
    sec = doc.section("Cantar e tocar ao mesmo tempo", 2)
    _, rows = table_with_header(doc.section("A escada de coordenação (6 níveis)", 3))
    pack["ladder"] = {
        "levels": [{"level": int(r[0]), "guitar": pt(r[1]), "voice": pt(r[2]), "tempo": pt(r[3]), "volume": pt(r[4])} for r in rows],
        "rule": pt(clean([ln for ln in doc.section("A escada de coordenação (6 níveis)", 3) if ln.startswith("**Regra de passagem")][0].replace("**Regra de passagem.**", ""))),
    }
    dis = doc.section("Dissociação rítmica: voz em um ritmo, mão em outro", 3)
    pack["dissociation"] = {
        "intro": pt(paragraphs(dis)[0]),
        "exercises": [],
        "tail": pt(paragraphs(dis)[-1]),
    }
    for ln in dis:
        m = re.match(r"^(\d+)\. \*\*(.+?)\*\*\s*(.*)$", ln.strip())
        if m:
            pack["dissociation"]["exercises"].append({"n": int(m.group(1)), "title": pt(m.group(2).rstrip(".")), "desc": pt(m.group(3))})
    lm = doc.section("Mapa da letra", 3)
    pack["lyricMap"] = {"intro": pt(paragraphs(lm)[0]), "marks": [pt(b) for b in bullets(lm)], "tip": pt(paragraphs(lm)[-1])}
    _, rows = table_with_header(doc.section("Quando você se perde: o que provavelmente está acontecendo", 3))
    pack["lost"] = [{"symptom": pt(r[0]), "cause": pt(r[1]), "train": pt(r[2])} for r in rows]

    # catalog by pillar
    cat = {}
    for heading, pid in PILLAR_BY_HEADING.items():
        _, rows = table_with_header(doc.section(heading, 3)) if heading != "Voz" else table_with_header(doc.section("Voz", 3))
        cat[pid] = [{"name": pt(r[0]), "what": pt(r[1]), "train": pt(r[2])} for r in rows]
    pack["catalog"] = cat

    # fundamentals
    fund = doc.section("Guia das técnicas fundamentais", 2)
    out, cur = [], None
    for ln in fund:
        m = re.match(r"^### (\d+)\. (.+)$", ln)
        if m:
            cur = {"id": slug(m.group(2)), "n": int(m.group(1)), "title": pt(m.group(2)), "body": []}
            out.append(cur)
            continue
        if cur is not None:
            cur["body"].append(ln)
    for t in out:
        intro, items = labeled_items(t.pop("body"))
        t["sections"] = [{"label": pt(i["label"]), "text": pt(i["text"]), "items": [pt(x) for x in i["items"]]} for i in items]
        if intro:
            t["sections"].append({"label": pt(""), "text": pt(" ".join(intro)), "items": []})
    pack["fundamentals"] = out

    # weeks
    weeks = []
    for n in range(1, 13):
        head = doc.starting("Semana %d:" % n, 3)
        title = head.split(":", 1)[1].strip()
        title = title[0].upper() + title[1:]
        lines = doc.section(head, 3)
        intro, items = labeled_items(lines)
        w = {"n": n, "cycle": 1 if n <= 4 else 2 if n <= 8 else 3, "title": pt(title), "intro": pt(" ".join(intro)) if intro else None, "pillars": [], "extras": []}
        for it in items:
            lab = it["label"]
            if lab in PILLAR_BY_LABEL:
                w["pillars"].append({"pillar": PILLAR_BY_LABEL[lab], "label": pt(lab), "text": pt(it["text"])})
            elif lab.startswith("Marco"):
                w["milestone"] = pt(it["text"])
            elif lab.startswith("Critério"):
                w.setdefault("criteria", []).extend([pt(it["text"])] if it["text"] else [])
                w.setdefault("criteria", []).extend(pt(x) for x in it["items"])
                w["criteriaTitle"] = pt(lab)
            elif lab.startswith("Meta"):
                w["goal"] = pt(it["text"])
            else:
                w["extras"].append({"label": pt(lab), "text": pt(it["text"]), "items": [pt(x) for x in it["items"]]})
        if w["intro"] is None:
            w.pop("intro")
        weeks.append(w)
    # tracking milestones (authoritative short milestones per week)
    _, rows = table_with_header(doc.section("Planilha de acompanhamento", 3))
    for r in rows:
        weeks[int(r[0]) - 1]["shortMilestone"] = pt(r[1])
    pack["weeks"] = weeks
    pack["cycleIntros"] = {
        str(i): pt(paragraphs(doc.section(h, 2, direct=True))[0])
        for i, h in ((1, "Ciclo 1 (semanas 1 a 4): tempo, acordes limpos e fôlego"), (2, "Ciclo 2 (semanas 5 a 8): variedade, coordenação e encaixe"), (3, "Ciclo 3 (semanas 9 a 12): resistência e show"))
    }

    # thematic cycles
    _, rows = table_with_header(doc.section("Ciclos temáticos (repetem a cada 6 meses, com repertório novo)", 3))
    pack["thematicCycles"] = [{"id": int(r[0]), "theme": pt(r[1]), "content": pt(r[2])} for r in rows]

    # levels
    _, rows = table_with_header(doc.section("Níveis por pilar (teste a cada 12 semanas)", 3))
    pmap = {"Tempo e groove": "tempo", "Mão direita": "right", "Mão esquerda e acordes": "left", "Ouvido e teoria": "ear", "Voz": "voice", "Coordenação e palco": "stage"}
    pack["levels"] = [{"pillar": pmap[r[0]], "levels": [pt(r[1]), pt(r[2]), pt(r[3])]} for r in rows]
    pack["quarterlyRitual"] = [pt(b) for b in bullets(doc.section("Ritual trimestral (a cada 12 semanas)", 3))]

    # review
    _, rows = table_with_header(doc.section("Checklist de autoavaliação (9 itens, de 1 a 5, total de 45)", 3))
    items = []
    for r in rows:
        m = re.match(r"^(\d+)\.\s*(.+)$", r[0])
        items.append({"id": "r%s" % m.group(1), "name": pt(m.group(2)), "observe": pt(r[1])})
    pack["review"] = {
        "items": items,
        "scale": {"min": 1, "max": 5},
        "maxTotal": 45,
        "thresholds": {"sim1": 32, "sim2": 36},
        "scaleHint": pt("Dê 1 para \"muito instável\", 3 para \"oscila\" e 5 para \"firme do começo ao fim\"."),
        "priorities": pt(paragraphs(doc.section("Escolha das prioridades", 3))[0]),
        "how": {
            "record": [pt(clean(re.sub(r"^- ", "", ln))) for ln in doc.section("Como gravar", 3) if ln.startswith("- ")],
            "listen": [pt(clean(re.sub(r"^\d+\. ", "", ln))) for ln in doc.section("Como ouvir (3 passadas, 25 minutos)", 3) if re.match(r"^\d+\. ", ln)],
        },
    }

    # simulation
    pack["simulation"] = {
        "setup": [pt(b) for b in bullets(doc.section("Montagem", 3))],
        "rules": [pt(b) for b in bullets(doc.section("Regras", 3))],
        "after": [pt(b) for b in bullets(doc.section("Depois do set", 3))],
        "fields": [pt(r[0]) for r in table(doc.section("O que anotar", 3))],
    }

    # songs are entered by the user in the app, not shipped in the pack
    pack["songMethod"] = [pt(clean(re.sub(r"^\d+\. ", "", ln))) for ln in doc.section("Método de 4 passos para cada música nova", 3) if re.match(r"^\d+\. ", ln)]
    _, rows = table_with_header(doc.section("Exercícios por tipo de trecho difícil", 3))
    pack["hardSpots"] = [{"type": pt(r[0]), "notice": pt(r[1]), "exercise": pt(r[2])} for r in rows]

    # evidence-based practice rules the app uses
    pack["practiceRules"] = {
        "interleaveMinutes": [3, 5],
        "microRestSeconds": [10, 20],
        "notes": [
            pt("Alternar exercícios ou trechos a cada 3 a 5 minutos dentro de cada bloco."),
            pt("Pausa de 10 a 20 segundos entre séries de repetições limpas."),
        ],
    }

    # overlay (English etc.)
    apply_overlay(pack, overlay)
    return pack


def apply_overlay(pack, overlay):
    """overlay maps a JSON pointer-ish path ("pillars.0.name") to {"en": "..."}"""
    for path, tr in overlay.items():
        if path.startswith("_"):
            continue
        node = pack
        parts = path.split(".")
        for p in parts[:-1]:
            node = node[int(p)] if isinstance(node, list) else node[p]
        last = parts[-1]
        target = node[int(last)] if isinstance(node, list) else node[last]
        if isinstance(target, dict) and "pt-BR" in target:
            target.update(tr)
        else:
            raise SystemExit("overlay path is not a localized string: " + path)


if __name__ == "__main__":
    src, overlay, dst = sys.argv[1:4]
    pack = build(src, overlay if overlay != "-" else None)
    with open(dst, "w", encoding="utf-8") as f:
        json.dump(pack, f, ensure_ascii=False, indent=1)
    print("wrote", dst, len(json.dumps(pack, ensure_ascii=False)), "bytes")
