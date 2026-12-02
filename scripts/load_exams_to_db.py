import json
import os
from pathlib import Path
import sys

import psycopg2

SCRIPT_DIR = os.path.dirname(os.path.abspath(__file__))
REPO_ROOT = Path(SCRIPT_DIR).resolve().parent
if SCRIPT_DIR not in sys.path:
    sys.path.insert(0, SCRIPT_DIR)

import translate_questions_th
import validate_question_banks

LEGACY_R1_SOURCE_REF = "[R1] CompTIA Security+ SY0-701 Practice Tests (Gorgotsias, 2024)"
MULTI_LEVELS = ("beginner", "intermediate")


def load_optional_question_translations(questions, translations_path=None):
    target = translations_path or os.path.join(SCRIPT_DIR, "question_translations_th.json")
    if not os.path.isfile(target):
        return {}
    with open(target, "r", encoding="utf-8") as f:
        translations = json.load(f)
    errs, _ = translate_questions_th.validate_translations_dataset(
        questions, translations, require_full=False
    )
    if errs:
        raise ValueError("Invalid question_translations_th.json:\n- " + "\n- ".join(errs[:15]))
    return translations


def load_multilevel_banks(exam_dir: Path | None = None) -> list[dict]:
    base = exam_dir or (REPO_ROOT / "examination")
    present_levels = [lvl for lvl in MULTI_LEVELS if (base / lvl).is_dir()]
    if not present_levels:
        return []

    errs, _ = validate_question_banks.validate_banks(
        levels=present_levels, check_urls=False, allow_catalog_fallback=True
    )
    if errs:
        raise ValueError(
            "Invalid Beginner/Intermediate question banks:\n- " + "\n- ".join(errs[:20])
        )

    loaded: list[dict] = []
    for level in present_levels:
        for domain_id in validate_question_banks.EXPECTED_DOMAIN_COUNTS:
            bank_path = base / level / f"{domain_id}.json"
            with bank_path.open("r", encoding="utf-8") as f:
                loaded.extend(json.load(f))
    return loaded


def _upsert_question_row(
    cursor,
    *,
    difficulty_level: str,
    domain_id: str,
    sub_topic_id,
    q_type: str,
    question_text: str,
    options,
    correct_answer: str,
    explanation: str,
    has_translation: bool,
    translations_json: str,
    difficulty: int,
    source_ref: str | None,
    source_url: str | None,
) -> bool:
    """Upsert one question by (difficulty_level, domain_id, normalized stem). Returns True if inserted."""
    cursor.execute(
        """
        SELECT question_id
        FROM questions
        WHERE difficulty_level = %s
          AND domain_id = %s
          AND btrim(regexp_replace(regexp_replace(question_text, '[*][*]', '', 'g'), '[[:space:]]+', ' ', 'g'))
            = btrim(regexp_replace(regexp_replace(%s, '[*][*]', '', 'g'), '[[:space:]]+', ' ', 'g'))
        """,
        (difficulty_level, domain_id, question_text),
    )
    existing = cursor.fetchone()

    if existing:
        cursor.execute(
            """
            UPDATE questions SET
                sub_topic_id = %s,
                type = %s,
                question_text = %s,
                options = %s,
                correct_answer = %s,
                explanation = %s,
                translations = CASE WHEN %s THEN %s::jsonb ELSE translations END,
                difficulty = %s,
                source_ref = %s,
                source_url = %s,
                is_active = true
            WHERE question_id = %s
            """,
            (
                sub_topic_id,
                q_type,
                question_text,
                json.dumps(options),
                correct_answer,
                explanation,
                has_translation,
                translations_json,
                difficulty,
                source_ref,
                source_url,
                existing[0],
            ),
        )
        return False

    cursor.execute(
        """
        INSERT INTO questions
        (domain_id, sub_topic_id, type, question_text, options, correct_answer, explanation, translations, difficulty, difficulty_level, source_ref, source_url)
        VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s)
        """,
        (
            domain_id,
            sub_topic_id,
            q_type,
            question_text,
            json.dumps(options),
            correct_answer,
            explanation,
            translations_json,
            difficulty,
            difficulty_level,
            source_ref,
            source_url,
        ),
    )
    return True


def load_json_to_db(json_file_path, db_connection_string, translations_path=None):
    with open(json_file_path, "r", encoding="utf-8") as f:
        questions = json.load(f)

    if not questions:
        raise ValueError(f"No questions found in {json_file_path}; refusing to seed an empty question pool.")

    for q in questions:
        sub_topic_id = (q.get("sub_topic_id") or "").strip()
        if not sub_topic_id or sub_topic_id[0] != q["domain_id"][-1]:
            raise ValueError(
                f"Question #{q.get('source_question_no')} ({q['domain_id']}) has missing or mismatched sub_topic_id: {sub_topic_id!r}"
            )

    translations_map = load_optional_question_translations(questions, translations_path=translations_path)
    multilevel_questions = load_multilevel_banks()

    conn = psycopg2.connect(db_connection_string)
    cursor = conn.cursor()

    try:
        cursor.execute(
            """
            DO $$ BEGIN
              IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'difficulty_level') THEN
                CREATE TYPE difficulty_level AS ENUM ('beginner', 'intermediate', 'advanced');
              END IF;
            END $$;
            """
        )
        cursor.execute("ALTER TABLE questions ADD COLUMN IF NOT EXISTS sub_topic_id VARCHAR(16)")
        cursor.execute("ALTER TABLE questions ADD COLUMN IF NOT EXISTS translations JSONB NOT NULL DEFAULT '{}'::jsonb")
        cursor.execute(
            "ALTER TABLE questions ADD COLUMN IF NOT EXISTS difficulty_level difficulty_level NOT NULL DEFAULT 'advanced'"
        )
        cursor.execute("ALTER TABLE questions ADD COLUMN IF NOT EXISTS source_ref TEXT")
        cursor.execute("ALTER TABLE questions ADD COLUMN IF NOT EXISTS source_url TEXT")

        domains = [
            ("domain1", "Security Concepts", "Core security concepts, principles, and control types", 1.0, "Security+ Domain 1"),
            ("domain2", "Threats, Vulnerabilities, and Mitigations", "Analyzing threat actors, vectors, vulnerabilities, and applying mitigations", 1.0, "Security+ Domain 2"),
            ("domain3", "Security Architecture", "Designing secure network, cloud, and host infrastructures", 1.0, "Security+ Domain 3"),
            ("domain4", "Security Operations", "Security monitoring, incident response, and operational security controls", 1.0, "Security+ Domain 4"),
            ("domain5", "Security Management", "Governance, risk management, compliance, and security policies", 1.0, "Security+ Domain 5"),
        ]
        for domain_id, name, desc, weight, ref in domains:
            cursor.execute(
                """
                INSERT INTO security_domains (domain_id, name, description, weight_score, compTIA_reference)
                VALUES (%s, %s, %s, %s, %s)
                ON CONFLICT (domain_id) DO NOTHING
                """,
                (domain_id, name, desc, weight, ref),
            )
        print("Successfully seeded security domains.")

        inserted_count = 0
        updated_count = 0
        translated_count = 0

        # 1. Seed Advanced (SY0-701) questions with [R1] citation
        for q in questions:
            q_key = translate_questions_th.question_key(q) if q.get("source_question_no") is not None else ""
            t_entry = translations_map.get(q_key)
            has_translation = bool(t_entry)
            translations_payload = {"th": t_entry["th"]} if has_translation else {}
            if has_translation:
                translated_count += 1
            translations_json = json.dumps(translations_payload, ensure_ascii=False)

            inserted = _upsert_question_row(
                cursor,
                difficulty_level="advanced",
                domain_id=q["domain_id"],
                sub_topic_id=q["sub_topic_id"],
                q_type=q["type"],
                question_text=q["question_text"],
                options=q["options"],
                correct_answer=q["correct_answer"],
                explanation=q["explanation"],
                has_translation=has_translation,
                translations_json=translations_json,
                difficulty=q["difficulty"],
                source_ref=LEGACY_R1_SOURCE_REF,
                source_url=None,
            )
            if inserted:
                inserted_count += 1
            else:
                updated_count += 1

        # 2. Seed Beginner & Intermediate cited bilingual question banks
        ml_inserted = 0
        ml_updated = 0
        for q in multilevel_questions:
            th_payload = (q.get("translations") or {}).get("th")
            has_th = bool(th_payload)
            translations_json = json.dumps({"th": th_payload} if has_th else {}, ensure_ascii=False)
            inserted = _upsert_question_row(
                cursor,
                difficulty_level=q["difficulty_level"],
                domain_id=q["domain_id"],
                sub_topic_id=None,
                q_type=q["type"],
                question_text=q["question_text"],
                options=q["options"],
                correct_answer=q["correct_answer"],
                explanation=q["explanation"],
                has_translation=has_th,
                translations_json=translations_json,
                difficulty=q["difficulty"],
                source_ref=q["source_ref"],
                source_url=q["source_url"],
            )
            if inserted:
                ml_inserted += 1
            else:
                ml_updated += 1

        conn.commit()
        print(
            f"Safe question seed completed: advanced({inserted_count} inserted, {updated_count} updated, "
            f"{translated_count} TH); multi-level({ml_inserted} inserted, {ml_updated} updated)."
        )
    except Exception:
        conn.rollback()
        raise
    finally:
        cursor.close()
        conn.close()


if __name__ == "__main__":
    db_conn_str = os.environ.get("DATABASE_URL")
    json_path = "parsed_questions.json"

    if not db_conn_str:
        print("DATABASE_URL environment variable is required (no fallback credentials).", file=sys.stderr)
        sys.exit(1)

    if not os.path.isfile(json_path):
        print(f"File {json_path} not found. Please run parse_exams.py first.", file=sys.stderr)
        sys.exit(1)

    try:
        load_json_to_db(json_path, db_conn_str)
    except Exception as e:
        print(f"Loading {json_path} failed: {e}", file=sys.stderr)
        sys.exit(1)
