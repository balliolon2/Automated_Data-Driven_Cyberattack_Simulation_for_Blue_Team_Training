package models

import (
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// ErrSelectionEnumUnavailable indicates that the action_type enum does not
// contain select_evidence. Startup must fail rather than serve selection
// endpoints that would return 500 at runtime.
var ErrSelectionEnumUnavailable = errors.New("action_type enum is missing select_evidence")

// ensureSelectionActionEnum adds select_evidence if needed and verifies the
// value afterwards. Fresh databases already have it via init.sql, so the ALTER
// is a no-op there.
func ensureSelectionActionEnum(db *gorm.DB) error {
	// This must run outside table migrations: PostgreSQL does not allow a newly
	// added enum value to be used in the same transaction that added it.
	alterErr := db.Exec(`ALTER TYPE action_type ADD VALUE IF NOT EXISTS 'select_evidence'`).Error

	exists, verifyErr := actionTypeEnumValueExists(db, "select_evidence")
	if verifyErr != nil {
		return fmt.Errorf("%w: verification failed: %v (alter error: %v)", ErrSelectionEnumUnavailable, verifyErr, alterErr)
	}
	if !exists {
		return fmt.Errorf("%w (alter error: %v)", ErrSelectionEnumUnavailable, alterErr)
	}
	if alterErr != nil {
		log.Printf("select_evidence action type is present despite ALTER error: %v", alterErr)
	}
	return nil
}

func actionTypeEnumValueExists(db *gorm.DB, value string) (bool, error) {
	var exists bool
	err := db.Raw(`
		SELECT EXISTS (
			SELECT 1
			FROM pg_enum e
			JOIN pg_type t ON t.oid = e.enumtypid
			WHERE t.typname = 'action_type' AND e.enumlabel = ?
		)
	`, value).Scan(&exists).Error
	if err != nil {
		return false, err
	}
	return exists, nil
}

func RunMigrations(db *gorm.DB) error {
	// 1. Safely ensure 'specialist' value exists in PostgreSQL enum 'role'
	_ = db.Exec(`ALTER TYPE role ADD VALUE IF NOT EXISTS 'specialist'`).Error

	// 1b. Ensure 'select_evidence' exists and is usable. Returning an error here
	// lets startup refuse to serve selection endpoints when the enum is missing.
	if err := ensureSelectionActionEnum(db); err != nil {
		return err
	}

	// 2. Add nickname column if missing
	var columnExists bool
	row := db.Raw(`
		SELECT EXISTS (
			SELECT 1 
			FROM information_schema.columns 
			WHERE table_name = 'users' AND column_name = 'nickname'
		)
	`).Row()
	if row != nil {
		_ = row.Scan(&columnExists)
	}

	if !columnExists {
		log.Println("Migrating users table: adding nickname column...")
		if err := db.Exec(`ALTER TABLE users ADD COLUMN IF NOT EXISTS nickname VARCHAR`).Error; err != nil {
			log.Printf("Warning adding nickname column: %v", err)
		}
	}

	// 3. Backfill any NULL or empty nicknames using email prefix
	_ = db.Exec(`
		UPDATE users 
		SET nickname = split_part(email, '@', 1) 
		WHERE nickname IS NULL OR nickname = ''
	`).Error

	// Ensure unique index on nickname
	_ = db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_nickname ON users(nickname)`).Error

	// 4. Ensure community and specialist tables exist (idempotent DDL from init.sql)
	ddl := []string{
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS preferred_language VARCHAR(10) NOT NULL DEFAULT 'en'`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS email_verified BOOLEAN NOT NULL DEFAULT true`,
		`ALTER TABLE users ALTER COLUMN email_verified SET DEFAULT false`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS email_verified_at TIMESTAMPTZ`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS verification_token_hash VARCHAR(64)`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS verification_sent_at TIMESTAMPTZ`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS verification_expires_at TIMESTAMPTZ`,
		`DO $$ BEGIN
			IF EXISTS (
				SELECT 1 FROM information_schema.columns
				WHERE table_name = 'users' AND column_name = 'verification_sent_at' AND data_type = 'timestamp without time zone'
			) THEN
				ALTER TABLE users
					ALTER COLUMN email_verified_at TYPE TIMESTAMPTZ USING email_verified_at AT TIME ZONE 'UTC',
					ALTER COLUMN verification_sent_at TYPE TIMESTAMPTZ USING verification_sent_at AT TIME ZONE 'UTC',
					ALTER COLUMN verification_expires_at TYPE TIMESTAMPTZ USING verification_expires_at AT TIME ZONE 'UTC';
			END IF;
		END $$`,
		`CREATE INDEX IF NOT EXISTS idx_users_verification_token_hash ON users(verification_token_hash) WHERE verification_token_hash IS NOT NULL`,
		`ALTER TABLE exam_sessions ADD COLUMN IF NOT EXISTS post_test_unlock_reason VARCHAR(32)`,
		`DO $$ BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM pg_constraint WHERE conname = 'chk_exam_sessions_post_test_unlock_reason'
			) THEN
				ALTER TABLE exam_sessions
					ADD CONSTRAINT chk_exam_sessions_post_test_unlock_reason
					CHECK (post_test_unlock_reason IS NULL OR post_test_unlock_reason IN ('all_domains_passed', 'max_scenarios_reached'));
			END IF;
		END $$`,
		`ALTER TABLE scenarios ADD COLUMN IF NOT EXISTS translations JSONB NOT NULL DEFAULT '{}'::jsonb`,
		`ALTER TABLE questions ADD COLUMN IF NOT EXISTS translations JSONB NOT NULL DEFAULT '{}'::jsonb`,
		`CREATE TABLE IF NOT EXISTS specialist_applications (
			application_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
			status VARCHAR NOT NULL DEFAULT 'pending',
			bio TEXT NOT NULL,
			resume_path VARCHAR NOT NULL,
			certificate_path VARCHAR,
			linkedin_url VARCHAR,
			portfolio_url VARCHAR,
			rejection_reason TEXT,
			reviewed_by UUID REFERENCES users(user_id),
			reviewed_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT now(),
			updated_at TIMESTAMP DEFAULT now()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_specialist_applications_user ON specialist_applications(user_id)`,
		`CREATE TABLE IF NOT EXISTS analysis_threads (
			thread_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			author_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
			scenario_id UUID REFERENCES scenarios(scenario_id) ON DELETE SET NULL,
			title VARCHAR(255) NOT NULL,
			content TEXT NOT NULL,
			tags JSONB,
			upvote_count INT DEFAULT 0,
			view_count INT DEFAULT 0,
			is_pinned BOOLEAN DEFAULT false,
			is_locked BOOLEAN DEFAULT false,
			created_at TIMESTAMP DEFAULT now(),
			updated_at TIMESTAMP DEFAULT now()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_analysis_threads_scenario ON analysis_threads(scenario_id)`,
		`CREATE INDEX IF NOT EXISTS idx_analysis_threads_author ON analysis_threads(author_id)`,
		`CREATE TABLE IF NOT EXISTS thread_comments (
			comment_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			thread_id UUID REFERENCES analysis_threads(thread_id) ON DELETE CASCADE,
			user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
			parent_comment_id UUID REFERENCES thread_comments(comment_id) ON DELETE CASCADE,
			content TEXT NOT NULL,
			upvote_count INT DEFAULT 0,
			is_pinned BOOLEAN DEFAULT false,
			is_hidden BOOLEAN DEFAULT false,
			created_at TIMESTAMP DEFAULT now(),
			updated_at TIMESTAMP DEFAULT now()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_thread_comments_thread ON thread_comments(thread_id)`,
		`CREATE INDEX IF NOT EXISTS idx_thread_comments_parent ON thread_comments(parent_comment_id)`,
		`CREATE TABLE IF NOT EXISTS thread_upvotes (
			thread_id UUID REFERENCES analysis_threads(thread_id) ON DELETE CASCADE,
			user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
			created_at TIMESTAMP DEFAULT now(),
			PRIMARY KEY (thread_id, user_id)
		)`,
		`CREATE TABLE IF NOT EXISTS comment_upvotes (
			comment_id UUID REFERENCES thread_comments(comment_id) ON DELETE CASCADE,
			user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
			created_at TIMESTAMP DEFAULT now(),
			PRIMARY KEY (comment_id, user_id)
		)`,
		`CREATE TABLE IF NOT EXISTS user_notifications (
			notification_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
			title VARCHAR(120) NOT NULL,
			message TEXT NOT NULL,
			template_key VARCHAR(64),
			template_params JSONB NOT NULL DEFAULT '{}'::jsonb,
			link_url VARCHAR(255),
			is_read BOOLEAN DEFAULT false,
			created_at TIMESTAMP DEFAULT now()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_user_notifications_user ON user_notifications(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_user_notifications_unread ON user_notifications(user_id, is_read)`,
		`CREATE TABLE IF NOT EXISTS user_theory_progress (
			user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
			domain_id VARCHAR REFERENCES security_domains(domain_id) ON DELETE CASCADE,
			completed_at TIMESTAMP DEFAULT now(),
			PRIMARY KEY (user_id, domain_id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_user_theory_progress_user ON user_theory_progress(user_id)`,
		`CREATE TABLE IF NOT EXISTS theory_subtopics (
			sub_topic_id VARCHAR(16) PRIMARY KEY,
			domain_id VARCHAR REFERENCES security_domains(domain_id) ON DELETE CASCADE NOT NULL,
			order_index INT NOT NULL,
			title VARCHAR(255) NOT NULL,
			content TEXT NOT NULL,
			source_url TEXT,
			updated_at TIMESTAMP DEFAULT now()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_theory_subtopics_domain ON theory_subtopics(domain_id, order_index)`,
		`CREATE TABLE IF NOT EXISTS theory_translations (
			entity_type VARCHAR(16) NOT NULL CHECK (entity_type IN ('domain_overview', 'subtopic')),
			entity_id VARCHAR(32) NOT NULL,
			locale VARCHAR(10) NOT NULL,
			title VARCHAR(255) NOT NULL,
			content TEXT NOT NULL,
			updated_at TIMESTAMP DEFAULT now(),
			PRIMARY KEY (entity_type, entity_id, locale)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_theory_translations_locale ON theory_translations(locale, entity_type)`,
		`CREATE TABLE IF NOT EXISTS user_theory_subtopic_progress (
			user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
			sub_topic_id VARCHAR(16) REFERENCES theory_subtopics(sub_topic_id) ON DELETE CASCADE,
			completed_at TIMESTAMP DEFAULT now(),
			PRIMARY KEY (user_id, sub_topic_id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_user_theory_subtopic_progress_user ON user_theory_subtopic_progress(user_id)`,
		`ALTER TABLE questions ADD COLUMN IF NOT EXISTS sub_topic_id VARCHAR(16)`,
		`CREATE INDEX IF NOT EXISTS idx_questions_domain_subtopic ON questions(domain_id, sub_topic_id) WHERE is_active = true`,
		`CREATE TABLE IF NOT EXISTS user_theory_sample_questions (
			user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
			sub_topic_id VARCHAR(16) REFERENCES theory_subtopics(sub_topic_id) ON DELETE CASCADE,
			question_id UUID REFERENCES questions(question_id) ON DELETE CASCADE,
			order_index INT NOT NULL,
			is_fallback BOOLEAN NOT NULL DEFAULT false,
			submitted_answer VARCHAR(10),
			is_correct BOOLEAN,
			assigned_at TIMESTAMP DEFAULT now(),
			answered_at TIMESTAMP,
			PRIMARY KEY (user_id, sub_topic_id, question_id),
			UNIQUE (user_id, question_id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_user_theory_sample_q_user ON user_theory_sample_questions(user_id)`,
		`ALTER TABLE user_notifications ADD COLUMN IF NOT EXISTS template_key VARCHAR(64)`,
		`ALTER TABLE user_notifications ADD COLUMN IF NOT EXISTS template_params JSONB NOT NULL DEFAULT '{}'::jsonb`,
		`CREATE TABLE IF NOT EXISTS nfr_evaluation_runs (
			run_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			triggered_by UUID REFERENCES users(user_id) ON DELETE SET NULL,
			run_label VARCHAR(120) NOT NULL DEFAULT 'Live NFR Snapshot',
			environment VARCHAR(64) NOT NULL DEFAULT 'local',
			source VARCHAR(32) NOT NULL CHECK (source IN ('live_snapshot', 'in_app_probe', 'cli_benchmark', 'imported_json')),
			rubric_version VARCHAR(32) NOT NULL DEFAULT 'nfr-rubric-v1',
			overall_status VARCHAR(32) NOT NULL CHECK (overall_status IN ('all_passed', 'pass_with_warnings', 'partial_pending', 'fail')),
			passed_count INT NOT NULL DEFAULT 0,
			warn_count INT NOT NULL DEFAULT 0,
			fail_count INT NOT NULL DEFAULT 0,
			not_measured_count INT NOT NULL DEFAULT 0,
			measured_pass_rate FLOAT NOT NULL DEFAULT 0,
			non_llm_p95_ms FLOAT,
			availability_pct FLOAT,
			report_payload JSONB NOT NULL,
			notes TEXT,
			created_at TIMESTAMP DEFAULT now()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_nfr_evaluation_runs_created_at ON nfr_evaluation_runs(created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_nfr_evaluation_runs_source ON nfr_evaluation_runs(source)`,
		`CREATE TABLE IF NOT EXISTS user_proficiency_history (
			history_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
			domain_id VARCHAR(32) NOT NULL REFERENCES security_domains(domain_id),
			event_type VARCHAR(16) NOT NULL CHECK (event_type IN ('pre_test', 'scenario')),
			session_id UUID NOT NULL,
			step_index INT NOT NULL CHECK (step_index >= 0),
			score_before DOUBLE PRECISION,
			score_after DOUBLE PRECISION NOT NULL,
			delta DOUBLE PRECISION NOT NULL DEFAULT 0,
			recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			CONSTRAINT uq_user_proficiency_history_user_session_domain UNIQUE (user_id, session_id, domain_id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_user_proficiency_history_user_step ON user_proficiency_history(user_id, step_index, domain_id)`,
		`CREATE INDEX IF NOT EXISTS idx_user_proficiency_history_session ON user_proficiency_history(session_id)`,
		`DO $$ BEGIN
			IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'difficulty_level') THEN
				CREATE TYPE difficulty_level AS ENUM ('beginner', 'intermediate', 'advanced');
			END IF;
		END $$`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS selected_max_scenarios INT NOT NULL DEFAULT 10`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS training_config_locked_at TIMESTAMP`,
		`DO $$ BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM information_schema.columns
				WHERE table_name = 'users' AND column_name = 'training_level'
			) THEN
				ALTER TABLE users ADD COLUMN training_level difficulty_level;

				-- One-time backfill for pre-existing users: migrate to 'advanced',
				-- preserve prior simulation max_scenarios where present, and lock
				-- only users who have already started/completed a Pre-Test.
				UPDATE users SET training_level = 'advanced' WHERE training_level IS NULL;

				UPDATE users u
				SET selected_max_scenarios = s.max_scenarios
				FROM (
					SELECT DISTINCT ON (user_id) user_id, max_scenarios
					FROM simulation_sessions
					WHERE max_scenarios > 0
					ORDER BY user_id, started_at DESC
				) s
				WHERE u.user_id = s.user_id;

				UPDATE users u
				SET training_config_locked_at = p.first_started_at
				FROM (
					SELECT user_id, MIN(started_at) AS first_started_at
					FROM exam_sessions
					WHERE exam_type = 'pre'
					GROUP BY user_id
				) p
				WHERE u.user_id = p.user_id AND u.training_config_locked_at IS NULL;
			END IF;
		END $$`,
		`ALTER TABLE questions ADD COLUMN IF NOT EXISTS difficulty_level difficulty_level NOT NULL DEFAULT 'advanced'`,
		`CREATE INDEX IF NOT EXISTS idx_questions_level_domain ON questions(difficulty_level, domain_id) WHERE is_active = true`,
		`ALTER TABLE theory_subtopics ADD COLUMN IF NOT EXISTS difficulty_level difficulty_level NOT NULL DEFAULT 'advanced'`,
		`CREATE INDEX IF NOT EXISTS idx_theory_subtopics_level_domain ON theory_subtopics(difficulty_level, domain_id, order_index)`,
		`ALTER TABLE rag_documents ADD COLUMN IF NOT EXISTS difficulty_level difficulty_level NOT NULL DEFAULT 'advanced'`,
		`CREATE INDEX IF NOT EXISTS idx_rag_documents_level_domain ON rag_documents(difficulty_level, domain_id)`,
		`ALTER TABLE scenarios ADD COLUMN IF NOT EXISTS difficulty_level difficulty_level NOT NULL DEFAULT 'advanced'`,
		`CREATE INDEX IF NOT EXISTS idx_scenarios_level_domain ON scenarios(difficulty_level, domain_id, status)`,
		`ALTER TABLE exam_sessions ADD COLUMN IF NOT EXISTS difficulty_level difficulty_level NOT NULL DEFAULT 'advanced'`,
		`CREATE INDEX IF NOT EXISTS idx_exam_sessions_user_level ON exam_sessions(user_id, difficulty_level, exam_type)`,
		`ALTER TABLE simulation_sessions ADD COLUMN IF NOT EXISTS difficulty_level difficulty_level NOT NULL DEFAULT 'advanced'`,
		`CREATE INDEX IF NOT EXISTS idx_simulation_sessions_user_level ON simulation_sessions(user_id, difficulty_level, status)`,
		`DO $$ DECLARE
			pk_name text;
			has_level_in_pk boolean;
		BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM information_schema.columns
				WHERE table_name = 'user_theory_progress' AND column_name = 'difficulty_level'
			) THEN
				ALTER TABLE user_theory_progress ADD COLUMN difficulty_level difficulty_level NOT NULL DEFAULT 'advanced';
			END IF;

			SELECT con.conname,
			       EXISTS (
			           SELECT 1
			           FROM unnest(con.conkey) AS k(attnum)
			           JOIN pg_attribute a ON a.attrelid = con.conrelid AND a.attnum = k.attnum
			           WHERE a.attname = 'difficulty_level'
			       )
			INTO pk_name, has_level_in_pk
			FROM pg_constraint con
			WHERE con.conrelid = 'user_theory_progress'::regclass
			  AND con.contype = 'p'
			LIMIT 1;

			IF pk_name IS NOT NULL AND NOT COALESCE(has_level_in_pk, false) THEN
				EXECUTE format('ALTER TABLE user_theory_progress DROP CONSTRAINT %I', pk_name);
				ALTER TABLE user_theory_progress ADD PRIMARY KEY (user_id, domain_id, difficulty_level);
			END IF;
		END $$`,
		`CREATE INDEX IF NOT EXISTS idx_user_theory_progress_user_level ON user_theory_progress(user_id, difficulty_level)`,
		`CREATE TABLE IF NOT EXISTS training_settings (
			id INT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
			default_max_scenarios INT NOT NULL DEFAULT 10 CHECK (default_max_scenarios BETWEEN 1 AND 50),
			min_allowed_scenarios INT NOT NULL DEFAULT 3 CHECK (min_allowed_scenarios BETWEEN 1 AND 50),
			max_allowed_scenarios INT NOT NULL DEFAULT 15 CHECK (max_allowed_scenarios BETWEEN 1 AND 50),
			default_training_level difficulty_level,
			updated_by UUID REFERENCES users(user_id) ON DELETE SET NULL,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			CONSTRAINT chk_training_settings_bounds CHECK (
				min_allowed_scenarios <= default_max_scenarios
				AND default_max_scenarios <= max_allowed_scenarios
			)
		)`,
		`INSERT INTO training_settings (id, default_max_scenarios, min_allowed_scenarios, max_allowed_scenarios) VALUES (1, 10, 3, 15) ON CONFLICT (id) DO NOTHING`,
	}

	for _, stmt := range ddl {
		if err := db.Exec(stmt).Error; err != nil {
			log.Printf("Migration DDL error: %v", err)
			return err
		}
	}

	// 5. AutoMigrate remaining model configurations
	if err := db.AutoMigrate(
		&SpecialistApplication{},
		&AnalysisThread{},
		&ThreadComment{},
		&ThreadUpvote{},
		&CommentUpvote{},
		&UserNotification{},
	); err != nil {
		log.Printf("Error during AutoMigrate: %v", err)
		return err
	}

	// 6. Provision or synchronize admin user from environment variables (.env)
	adminEmail := os.Getenv("ADMIN_EMAIL")
	adminPassword := os.Getenv("ADMIN_PASSWORD")
	adminNickname := os.Getenv("ADMIN_NICKNAME")
	if adminNickname == "" {
		adminNickname = "admin"
	}

	if adminEmail != "" && adminPassword != "" {
		var existingAdmin User
		result := db.Where("email = ? AND role = ?", adminEmail, "admin").First(&existingAdmin)
		if result.Error != nil {
			// Admin does not exist, provision new admin user
			hash, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
			if err == nil {
				verifiedAt := time.Now().UTC()
				admin := User{
					Email:             adminEmail,
					Nickname:          adminNickname,
					PasswordHash:      string(hash),
					Role:              "admin",
					CurrentTier:       1,
					PreferredLanguage: "en",
					EmailVerified:     true,
					EmailVerifiedAt:   &verifiedAt,
					IsActive:          true,
				}
				if err := db.Create(&admin).Error; err != nil {
					log.Printf("Warning creating admin account: %v", err)
				} else {
					log.Printf("Admin account provisioned from environment: %s", adminEmail)
				}
			} else {
				log.Printf("Error hashing admin password: %v", err)
			}
		} else {
			if !existingAdmin.EmailVerified {
				verifiedAt := time.Now().UTC()
				db.Model(&existingAdmin).Updates(map[string]any{
					"email_verified":    true,
					"email_verified_at": &verifiedAt,
				})
			}
			// Admin account exists: verify or update password if changed in .env
			if err := bcrypt.CompareHashAndPassword([]byte(existingAdmin.PasswordHash), []byte(adminPassword)); err != nil {
				hash, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
				if err == nil {
					db.Model(&existingAdmin).Update("password_hash", string(hash))
					log.Printf("Admin password synchronized with current .env for: %s", adminEmail)
				}
			}
		}
	} else {
		var adminCount int64
		db.Model(&User{}).Where("role = ?", "admin").Count(&adminCount)
		if adminCount == 0 {
			log.Println("Notice: No admin account found in database. Configure ADMIN_EMAIL and ADMIN_PASSWORD in .env to provision an initial administrator.")
		}
	}

	// 5b. Add question citation columns (Issue #108) and backfill legacy SY0-701 items to [R1]
	if err := db.Exec(`ALTER TABLE questions ADD COLUMN IF NOT EXISTS source_ref TEXT`).Error; err != nil {
		log.Printf("Warning adding questions.source_ref column: %v", err)
	}
	if err := db.Exec(`ALTER TABLE questions ADD COLUMN IF NOT EXISTS source_url TEXT`).Error; err != nil {
		log.Printf("Warning adding questions.source_url column: %v", err)
	}
	if err := db.Exec(`ALTER TABLE scenarios ADD COLUMN IF NOT EXISTS source_ref TEXT`).Error; err != nil {
		log.Printf("Warning adding scenarios.source_ref column: %v", err)
	}
	if err := db.Exec(`ALTER TABLE scenarios ADD COLUMN IF NOT EXISTS source_url TEXT`).Error; err != nil {
		log.Printf("Warning adding scenarios.source_url column: %v", err)
	}
	if err := db.Exec(`
		UPDATE questions
		SET source_ref = '[R1] CompTIA Security+ SY0-701 Practice Tests (Gorgotsias, 2024)'
		WHERE difficulty_level = 'advanced'
		  AND (source_ref IS NULL OR btrim(source_ref) = '')
	`).Error; err != nil {
		log.Printf("Warning backfilling questions.source_ref for legacy SY0-701 items: %v", err)
	}

	// 5c. Per-level user_skill_profiles & user_proficiency_history + training_level_transitions (Issue #111 / #145)
	levelScopingMigrations := []string{
		`DO $$ BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM information_schema.columns
				WHERE table_name = 'user_skill_profiles' AND column_name = 'difficulty_level'
			) THEN
				ALTER TABLE user_skill_profiles ADD COLUMN difficulty_level difficulty_level NOT NULL DEFAULT 'advanced';

				UPDATE user_skill_profiles p
				SET difficulty_level = COALESCE(
					(
						SELECT es.difficulty_level
						FROM exam_sessions es
						WHERE es.user_id = p.user_id
						  AND es.exam_type = 'pre'
						ORDER BY COALESCE(es.completed_at, es.started_at) DESC
						LIMIT 1
					),
					(SELECT u.training_level FROM users u WHERE u.user_id = p.user_id),
					'advanced'::difficulty_level
				);
			END IF;
		END $$`,
		`ALTER TABLE user_skill_profiles DROP CONSTRAINT IF EXISTS user_skill_profiles_user_id_domain_id_key`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uq_user_skill_profiles_user_level_domain ON user_skill_profiles (user_id, difficulty_level, domain_id)`,
		`CREATE INDEX IF NOT EXISTS idx_user_skill_profiles_user_level ON user_skill_profiles (user_id, difficulty_level)`,
		`DO $$ BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM information_schema.columns
				WHERE table_name = 'user_proficiency_history' AND column_name = 'difficulty_level'
			) THEN
				ALTER TABLE user_proficiency_history ADD COLUMN difficulty_level difficulty_level NOT NULL DEFAULT 'advanced';

				UPDATE user_proficiency_history h
				SET difficulty_level = COALESCE(
					(SELECT es.difficulty_level FROM exam_sessions es WHERE es.session_id = h.session_id),
					(SELECT ss.difficulty_level FROM simulation_sessions ss WHERE ss.session_id = h.session_id),
					(SELECT u.training_level FROM users u WHERE u.user_id = h.user_id),
					'advanced'::difficulty_level
				);
			END IF;
		END $$`,
		`CREATE INDEX IF NOT EXISTS idx_user_proficiency_history_user_level ON user_proficiency_history (user_id, difficulty_level, recorded_at)`,
		`CREATE TABLE IF NOT EXISTS training_level_transitions (
			transition_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
			from_level difficulty_level NOT NULL,
			to_level difficulty_level NOT NULL,
			reason VARCHAR(40) NOT NULL CHECK (reason IN ('pre_test_early_pass', 'post_test_completed')),
			previous_max_scenarios INT NOT NULL CHECK (previous_max_scenarios BETWEEN 1 AND 50),
			new_max_scenarios INT NOT NULL CHECK (new_max_scenarios BETWEEN 1 AND 50),
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			CONSTRAINT chk_training_level_transitions_upward CHECK (
				(from_level = 'beginner' AND to_level = 'intermediate')
				OR (from_level = 'intermediate' AND to_level = 'advanced')
			)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_training_level_transitions_user ON training_level_transitions (user_id, created_at DESC)`,
	}
	for _, stmt := range levelScopingMigrations {
		if err := db.Exec(stmt).Error; err != nil {
			log.Printf("Warning applying Issue #111 level-scoping migration: %v", err)
		}
	}

	log.Println("Database schema migration completed successfully.")
	return nil
}
