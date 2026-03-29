#!/usr/bin/env python3
"""Parse questions from questions.md and output questions_seed.json"""
import json
import re

MD_FILE = "/Users/arsenozhetov/Projects/pet/invisionu-sjt/questions.md"
OUT_FILE = "/Users/arsenozhetov/Projects/pet/invisionu-sjt/questions_seed.json"

DIMENSION_MAP = {
    1: "Challenge Injustice",
    2: "Growth Mindset",
    3: "Community Impact",
    4: "Teamwork",
    5: "Initiative",
    6: "Integrity",
    7: "Resilience",
    8: "Leadership Without Status",
    9: "Interdisciplinary Thinking",
    10: "Access & Equity",
}

def parse_questions(text):
    questions = []
    current_dim = 0

    # Split by question headers
    dim_pattern = re.compile(r'^## Измерение (\d+)', re.MULTILINE)
    q_pattern = re.compile(r'^### Вопрос (\d+) `\[(\w+)\]`', re.MULTILINE)

    # Find all dimension headers
    dim_matches = list(dim_pattern.finditer(text))
    q_matches = list(q_pattern.finditer(text))

    # Build dimension index by question number range
    dim_for_q = {}
    for i, dm in enumerate(dim_matches):
        dim_num = int(dm.group(1))
        start_q = (dim_num - 1) * 10 + 1
        end_q = dim_num * 10
        for qn in range(start_q, end_q + 1):
            dim_for_q[qn] = dim_num

    for i, qm in enumerate(q_matches):
        q_num = int(qm.group(1))
        technique = qm.group(2)
        dim = dim_for_q.get(q_num, (q_num - 1) // 10 + 1)

        # Extract block until next question or dimension header
        start = qm.start()
        if i + 1 < len(q_matches):
            end = q_matches[i + 1].start()
        else:
            end = len(text)

        block = text[start:end]

        # Extract bold context (scenario text in **...**)
        body_lines = []
        context_lines = []
        in_body = False

        lines = block.split('\n')
        # First bold paragraph is the body
        body_text = ""
        context_text = ""
        for line in lines[1:]:  # skip the header line
            bold_match = re.match(r'^\*\*(.+)\*\*$', line.strip())
            italic_match = re.match(r'^\*(.+)\*$', line.strip())
            if bold_match and not body_text:
                body_text = bold_match.group(1).strip()
            elif italic_match and body_text and not context_text:
                context_text = italic_match.group(1).strip()

        if not body_text:
            # Try multiline bold
            bold_ml = re.search(r'\*\*(.+?)\*\*', block, re.DOTALL)
            if bold_ml:
                body_text = bold_ml.group(1).strip()

        # Extract options from table rows
        option_pattern = re.compile(
            r'^\|\s*\*\*([A-D])\*\*\s*\|\s*(.+?)\s*\|', re.MULTILINE
        )
        options = []
        for om in option_pattern.finditer(block):
            label = om.group(1)
            text_ru = om.group(2).strip()
            options.append({
                "label": label,
                "text_ru": text_ru,
                "text_en": text_ru,  # placeholder — same text
                "text_kk": text_ru,  # placeholder — same text
            })

        if len(options) < 2:
            print(f"WARNING: Q{q_num} has only {len(options)} options, skipping")
            continue

        questions.append({
            "number": q_num,
            "technique": technique,
            "dimension": dim,
            "body_ru": body_text or f"Вопрос {q_num}",
            "body_en": body_text or f"Question {q_num}",
            "body_kk": body_text or f"Сұрақ {q_num}",
            "context_ru": context_text or None,
            "context_en": context_text or None,
            "context_kk": context_text or None,
            "options": options,
        })

    return questions

def main():
    with open(MD_FILE, encoding="utf-8") as f:
        text = f.read()

    questions = parse_questions(text)
    print(f"Parsed {len(questions)} questions")

    if len(questions) < 10:
        print("Too few questions parsed, using fallback samples")
        questions = generate_fallback()

    with open(OUT_FILE, "w", encoding="utf-8") as f:
        json.dump(questions, f, ensure_ascii=False, indent=2)

    print(f"Written to {OUT_FILE}")


def generate_fallback():
    """10 sample questions (2 per dimension, dims 1-5)"""
    samples = []
    for dim in range(1, 6):
        for qn in range(2):
            n = (dim - 1) * 2 + qn + 1
            samples.append({
                "number": n,
                "technique": ["FC", "TF", "PB", "FR", "DT", "RS"][n % 6],
                "dimension": dim,
                "body_ru": f"Пример вопроса {n} для измерения {dim}",
                "body_en": f"Sample question {n} for dimension {dim}",
                "body_kk": f"Өлшем {dim} үшін {n} үлгі сұрақ",
                "context_ru": None,
                "context_en": None,
                "context_kk": None,
                "options": [
                    {"label": "A", "text_ru": f"Вариант A вопроса {n}", "text_en": f"Option A of question {n}", "text_kk": f"{n} сұрақтың A нұсқасы"},
                    {"label": "B", "text_ru": f"Вариант B вопроса {n}", "text_en": f"Option B of question {n}", "text_kk": f"{n} сұрақтың B нұсқасы"},
                    {"label": "C", "text_ru": f"Вариант C вопроса {n}", "text_en": f"Option C of question {n}", "text_kk": f"{n} сұрақтың C нұсқасы"},
                    {"label": "D", "text_ru": f"Вариант D вопроса {n}", "text_en": f"Option D of question {n}", "text_kk": f"{n} сұрақтың D нұсқасы"},
                ],
            })
    return samples


if __name__ == "__main__":
    main()
