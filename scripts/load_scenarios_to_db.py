import json
import os
import sys

import psycopg2

CANONICAL_MITRE_TECHNIQUES = {
    "T1005": ("Collection", "Data from Local System"),
    "T1052": ("Exfiltration", "Exfiltration Over Physical Medium"),
    "T1071": ("Command and Control", "Application Layer Protocol"),
    "T1078": ("Initial Access", "Valid Accounts"),
    "T1087": ("Discovery", "Account Discovery"),
    "T1110": ("Credential Access", "Brute Force"),
    "T1190": ("Initial Access", "Exploit Public-Facing Application"),
    "T1204": ("Execution", "User Execution"),
    "T1530": ("Collection", "Data from Cloud Storage"),
    "T1562": ("Defense Evasion", "Impair Defenses"),
    "T1566": ("Initial Access", "Phishing"),
    "T1595": ("Reconnaissance", "Active Scanning"),
}


def ensure_mitre_technique(cursor, technique_id):
    if not technique_id:
        return
    tactic, name = CANONICAL_MITRE_TECHNIQUES.get(
        technique_id, ("Enterprise", f"MITRE ATT&CK {technique_id}")
    )
    cursor.execute(
        """
        INSERT INTO mitre_techniques (technique_id, tactic, name, url)
        VALUES (%s, %s, %s, %s)
        ON CONFLICT (technique_id) DO NOTHING
        """,
        (technique_id, tactic, name, f"https://attack.mitre.org/techniques/{technique_id.replace('.', '/')}/"),
    )


def load_scenarios_to_db(json_file_path, db_connection_string):
    with open(json_file_path, "r", encoding="utf-8") as f:
        scenarios = json.load(f)

    if not scenarios:
        raise ValueError(f"No scenarios found in {json_file_path}; refusing to seed an empty scenario pool.")

    conn = psycopg2.connect(db_connection_string)
    cursor = conn.cursor()

    try:
        cursor.execute(
            """
            ALTER TABLE scenarios
            ADD COLUMN IF NOT EXISTS is_true_positive BOOLEAN NOT NULL DEFAULT true,
            ADD COLUMN IF NOT EXISTS tp_fp_explanation TEXT,
            ADD COLUMN IF NOT EXISTS translations JSONB NOT NULL DEFAULT '{}'::jsonb,
            ADD COLUMN IF NOT EXISTS difficulty_level difficulty_level NOT NULL DEFAULT 'advanced',
            ADD COLUMN IF NOT EXISTS source_ref TEXT,
            ADD COLUMN IF NOT EXISTS source_url TEXT;
            """
        )
        conn.commit()
        print("Database migration check completed (added scenarios columns if missing).")

        inserted_count = 0
        updated_count = 0

        for s in scenarios:
            difficulty_level = (s.get("difficulty_level") or "advanced").strip().lower()
            mitre_technique = s.get("mitre_technique")
            ensure_mitre_technique(cursor, mitre_technique)

            params = {
                "title": s["title"],
                "description": s["description"],
                "domain_id": s["domain_id"],
                "difficulty": s["difficulty"],
                "difficulty_level": difficulty_level,
                "mitre_technique": mitre_technique,
                "initial_logs": json.dumps(s["initial_logs"]),
                "playbook_steps": json.dumps(s["playbook_steps"]),
                "expected_outcomes": json.dumps(s["expected_outcomes"]),
                "is_true_positive": s["is_true_positive"],
                "tp_fp_explanation": s["tp_fp_explanation"],
                "translations": json.dumps(s.get("translations") or {}, ensure_ascii=False),
                "source_ref": s.get("source_ref"),
                "source_url": s.get("source_url"),
                "status": s.get("status", "active"),
            }

            cursor.execute(
                """
                SELECT scenario_id FROM scenarios
                WHERE title = %(title)s AND domain_id = %(domain_id)s AND difficulty_level = %(difficulty_level)s
                """,
                params,
            )
            existing = cursor.fetchone()

            if existing:
                params["scenario_id"] = existing[0]
                cursor.execute(
                    """
                    UPDATE scenarios SET
                        description = %(description)s,
                        difficulty = %(difficulty)s,
                        difficulty_level = %(difficulty_level)s,
                        mitre_technique = %(mitre_technique)s,
                        initial_logs = %(initial_logs)s,
                        playbook_steps = %(playbook_steps)s,
                        expected_outcomes = %(expected_outcomes)s,
                        is_true_positive = %(is_true_positive)s,
                        tp_fp_explanation = %(tp_fp_explanation)s,
                        translations = %(translations)s,
                        source_ref = %(source_ref)s,
                        source_url = %(source_url)s,
                        status = %(status)s,
                        updated_at = NOW()
                    WHERE scenario_id = %(scenario_id)s
                    """,
                    params,
                )
                updated_count += 1
            else:
                cursor.execute(
                    """
                    INSERT INTO scenarios
                    (title, description, domain_id, difficulty, difficulty_level, mitre_technique, initial_logs, playbook_steps, expected_outcomes, is_true_positive, tp_fp_explanation, translations, source_ref, source_url, status)
                    VALUES (%(title)s, %(description)s, %(domain_id)s, %(difficulty)s, %(difficulty_level)s, %(mitre_technique)s, %(initial_logs)s, %(playbook_steps)s, %(expected_outcomes)s, %(is_true_positive)s, %(tp_fp_explanation)s, %(translations)s, %(source_ref)s, %(source_url)s, %(status)s)
                    """,
                    params,
                )
                inserted_count += 1

        conn.commit()
        print(f"Safe seed completed: {inserted_count} inserted, {updated_count} updated. No session data modified.")
    except Exception:
        conn.rollback()
        raise
    finally:
        cursor.close()
        conn.close()


if __name__ == "__main__":
    db_conn_str = os.environ.get("DATABASE_URL")
    json_path = "scenarios_seed.json"

    if not db_conn_str:
        print("DATABASE_URL environment variable is required (no fallback credentials).", file=sys.stderr)
        sys.exit(1)

    if not os.path.isfile(json_path):
        print(f"File {json_path} not found. Please run scripts/generate_scenarios.py first.", file=sys.stderr)
        sys.exit(1)

    try:
        load_scenarios_to_db(json_path, db_conn_str)
    except Exception as e:
        print(f"Loading {json_path} failed: {e}", file=sys.stderr)
        sys.exit(1)
