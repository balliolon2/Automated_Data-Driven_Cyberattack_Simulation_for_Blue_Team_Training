-- 1.2 Write init.sql with enums and vector / pgcrypto extensions
CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TYPE role AS ENUM ('learner', 'specialist', 'admin');
CREATE TYPE test_type AS ENUM ('pre', 'post');
CREATE TYPE question_type AS ENUM ('multiple_choice', 'true_false', 'scenario_based', 'drag_drop');
CREATE TYPE scenario_status AS ENUM ('draft', 'active', 'archived');
CREATE TYPE session_status AS ENUM ('in_progress', 'completed', 'abandoned');
CREATE TYPE action_type AS ENUM ('view_log', 'triage_alert', 'query_rag', 'escalate', 'respond', 'help_click', 'submit_decision', 'select_evidence');
CREATE TYPE feedback_source AS ENUM ('rag', 'rule_based', 'expert');
CREATE TYPE difficulty_level AS ENUM ('beginner', 'intermediate', 'advanced');

-- 1.3 Add core tables
CREATE TABLE users (
  user_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  email VARCHAR UNIQUE NOT NULL,
  nickname VARCHAR UNIQUE NOT NULL,
  password_hash VARCHAR NOT NULL,
  role role DEFAULT 'learner',
  current_tier INT DEFAULT 1,
  preferred_language VARCHAR(10) NOT NULL DEFAULT 'en',
  training_level difficulty_level,
  selected_max_scenarios INT NOT NULL DEFAULT 10,
  training_config_locked_at TIMESTAMP,
  email_verified BOOLEAN NOT NULL DEFAULT false,
  email_verified_at TIMESTAMPTZ,
  verification_token_hash VARCHAR(64),
  verification_sent_at TIMESTAMPTZ,
  verification_expires_at TIMESTAMPTZ,
  created_at TIMESTAMP DEFAULT now(),
  last_login TIMESTAMP,
  is_active BOOLEAN DEFAULT true
);
CREATE INDEX IF NOT EXISTS idx_users_verification_token_hash ON users(verification_token_hash) WHERE verification_token_hash IS NOT NULL;

CREATE TABLE specialist_applications (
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
);

CREATE TABLE security_domains (
  domain_id VARCHAR PRIMARY KEY,
  name VARCHAR NOT NULL,
  description TEXT,
  weight_score FLOAT DEFAULT 1.0,
  compTIA_reference VARCHAR
);

CREATE TABLE mitre_techniques (
  technique_id VARCHAR PRIMARY KEY,
  tactic VARCHAR NOT NULL,
  name VARCHAR NOT NULL,
  description TEXT,
  url VARCHAR
);

-- 1.4 Add assessment tables
CREATE TABLE questions (
  question_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  domain_id VARCHAR REFERENCES security_domains(domain_id),
  sub_topic_id VARCHAR(16),
  type question_type NOT NULL,
  question_text TEXT NOT NULL,
  options JSONB,
  correct_answer VARCHAR NOT NULL,
  explanation TEXT,
  translations JSONB NOT NULL DEFAULT '{}'::jsonb,
  difficulty INT DEFAULT 3,
  difficulty_level difficulty_level NOT NULL DEFAULT 'advanced',
  source_ref TEXT,
  source_url TEXT,
  mitre_ref VARCHAR REFERENCES mitre_techniques(technique_id),
  is_active BOOLEAN DEFAULT true,
  created_at TIMESTAMP DEFAULT now()
);
CREATE INDEX idx_questions_domain_subtopic ON questions(domain_id, sub_topic_id) WHERE is_active = true;
CREATE INDEX idx_questions_level_domain ON questions(difficulty_level, domain_id) WHERE is_active = true;

CREATE TABLE exam_sessions (
  session_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID REFERENCES users(user_id),
  exam_type test_type NOT NULL,
  difficulty_level difficulty_level NOT NULL DEFAULT 'advanced',
  status session_status DEFAULT 'in_progress',
  score FLOAT,
  total_questions INT NOT NULL DEFAULT 30,
  post_test_unlock_reason VARCHAR(32) CHECK (post_test_unlock_reason IN ('all_domains_passed', 'max_scenarios_reached')),
  started_at TIMESTAMP DEFAULT now(),
  completed_at TIMESTAMP,
  time_spent_seconds INT
);
CREATE INDEX idx_exam_sessions_user_level ON exam_sessions(user_id, difficulty_level, exam_type);

CREATE TABLE exam_session_questions (
  session_id UUID REFERENCES exam_sessions(session_id),
  question_id UUID REFERENCES questions(question_id),
  order_index INT NOT NULL,
  user_answer VARCHAR,
  is_correct BOOLEAN,
  PRIMARY KEY (session_id, question_id)
);

-- 1.5 Add simulation tables
CREATE TABLE scenarios (
  scenario_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  title VARCHAR NOT NULL,
  description TEXT,
  mitre_technique VARCHAR REFERENCES mitre_techniques(technique_id),
  domain_id VARCHAR REFERENCES security_domains(domain_id),
  difficulty INT DEFAULT 3,
  difficulty_level difficulty_level NOT NULL DEFAULT 'advanced',
  initial_logs JSONB NOT NULL,
  playbook_steps JSONB,
  expected_outcomes JSONB,
  is_true_positive BOOLEAN NOT NULL DEFAULT true,
  tp_fp_explanation TEXT,
  translations JSONB NOT NULL DEFAULT '{}'::jsonb,
  source_ref TEXT,
  source_url TEXT,
  status scenario_status DEFAULT 'active',
  created_at TIMESTAMP DEFAULT now(),
  updated_at TIMESTAMP
);
CREATE INDEX idx_scenarios_level_domain ON scenarios(difficulty_level, domain_id, status);

CREATE TABLE simulation_sessions (
  session_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID REFERENCES users(user_id),
  scenario_id UUID REFERENCES scenarios(scenario_id),
  difficulty_level difficulty_level NOT NULL DEFAULT 'advanced',
  status session_status DEFAULT 'in_progress',
  completion_reason VARCHAR,
  failure_class VARCHAR,
  generation_type VARCHAR DEFAULT 'static_fallback',
  fallback_reason TEXT,
  selection_reason TEXT,
  final_score FLOAT,
  skill_gap JSONB,
  threshold_value FLOAT DEFAULT 70.0,
  max_scenarios INT DEFAULT 10,
  time_limit_seconds INT DEFAULT 7200,
  elapsed_seconds INT DEFAULT 0,
  calculation_version VARCHAR DEFAULT 'proficiency-v1',
  rubric_version VARCHAR DEFAULT 'rubric-v1',
  blueprint_version VARCHAR DEFAULT 'blueprint-v1',
  started_at TIMESTAMP DEFAULT now(),
  completed_at TIMESTAMP,
  total_actions INT DEFAULT 0
);
CREATE INDEX idx_simulation_sessions_user_level ON simulation_sessions(user_id, difficulty_level, status);

CREATE TABLE scenario_snapshots (
  snapshot_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  session_id UUID REFERENCES simulation_sessions(session_id),
  scenario_id UUID REFERENCES scenarios(scenario_id),
  scenario_data JSONB NOT NULL,
  source_type VARCHAR NOT NULL DEFAULT 'static_fallback',
  provider VARCHAR,
  model VARCHAR,
  prompt_version VARCHAR DEFAULT 'prompt-v1',
  blueprint_version VARCHAR DEFAULT 'blueprint-v1',
  rubric_version VARCHAR DEFAULT 'rubric-v1',
  validation_status VARCHAR DEFAULT 'valid',
  fallback_reason TEXT,
  selection_reason TEXT,
  rendered_at TIMESTAMP DEFAULT now()
);
CREATE INDEX idx_scenario_snapshots_session ON scenario_snapshots(session_id);

CREATE TABLE session_actions (
  action_id BIGSERIAL PRIMARY KEY,
  session_id UUID REFERENCES simulation_sessions(session_id),
  step_order INT NOT NULL,
  action_type action_type NOT NULL,
  payload JSONB,
  is_correct BOOLEAN,
  points INT DEFAULT 0,
  timestamp TIMESTAMP DEFAULT now(),
  UNIQUE (session_id, step_order)
);
CREATE INDEX idx_session_actions_type ON session_actions(action_type);
CREATE INDEX idx_session_actions_time ON session_actions(timestamp);

-- 1.6 Add AI & Feedback tables
CREATE TABLE rag_documents (
  doc_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  title VARCHAR NOT NULL,
  content TEXT NOT NULL,
  domain_id VARCHAR REFERENCES security_domains(domain_id),
  difficulty_level difficulty_level NOT NULL DEFAULT 'advanced',
  embedding vector(768),
  source_url VARCHAR,
  mitre_ref VARCHAR REFERENCES mitre_techniques(technique_id),
  updated_at TIMESTAMP DEFAULT now()
);
CREATE INDEX idx_rag_docs_embedding ON rag_documents USING hnsw (embedding vector_cosine_ops);
CREATE INDEX idx_rag_documents_level_domain ON rag_documents(difficulty_level, domain_id);

CREATE TABLE feedback_logs (
  feedback_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  session_id UUID REFERENCES simulation_sessions(session_id),
  trigger_action_id BIGINT REFERENCES session_actions(action_id),
  feedback_text TEXT NOT NULL,
  reference_theory VARCHAR,
  source feedback_source NOT NULL,
  relevance_score FLOAT,
  timestamp TIMESTAMP DEFAULT now()
);

-- 1.7 Add analytics tables
CREATE TABLE user_skill_profiles (
  profile_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID REFERENCES users(user_id),
  difficulty_level difficulty_level NOT NULL DEFAULT 'advanced',
  domain_id VARCHAR REFERENCES security_domains(domain_id),
  proficiency_score FLOAT DEFAULT 0,
  last_practiced TIMESTAMP,
  scenarios_completed INT DEFAULT 0,
  CONSTRAINT uq_user_skill_profiles_user_level_domain UNIQUE (user_id, difficulty_level, domain_id)
);
CREATE INDEX idx_user_skill_profiles_user_level ON user_skill_profiles(user_id, difficulty_level);

CREATE TABLE user_proficiency_history (
  history_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
  difficulty_level difficulty_level NOT NULL DEFAULT 'advanced',
  domain_id VARCHAR(32) NOT NULL REFERENCES security_domains(domain_id),
  event_type VARCHAR(16) NOT NULL CHECK (event_type IN ('pre_test', 'scenario')),
  session_id UUID NOT NULL,
  step_index INT NOT NULL CHECK (step_index >= 0),
  score_before DOUBLE PRECISION,
  score_after DOUBLE PRECISION NOT NULL,
  delta DOUBLE PRECISION NOT NULL DEFAULT 0,
  recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT uq_user_proficiency_history_user_session_domain UNIQUE (user_id, session_id, domain_id)
);
CREATE INDEX idx_user_proficiency_history_user_step ON user_proficiency_history(user_id, step_index, domain_id);
CREATE INDEX idx_user_proficiency_history_user_level ON user_proficiency_history(user_id, difficulty_level, recorded_at);
CREATE INDEX idx_user_proficiency_history_session ON user_proficiency_history(session_id);

CREATE TABLE training_level_transitions (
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
);
CREATE INDEX idx_training_level_transitions_user ON training_level_transitions(user_id, created_at DESC);

CREATE TABLE user_theory_progress (
  user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
  domain_id VARCHAR REFERENCES security_domains(domain_id) ON DELETE CASCADE,
  difficulty_level difficulty_level NOT NULL DEFAULT 'advanced',
  completed_at TIMESTAMP DEFAULT now(),
  PRIMARY KEY (user_id, domain_id, difficulty_level)
);
CREATE INDEX idx_user_theory_progress_user ON user_theory_progress(user_id);
CREATE INDEX idx_user_theory_progress_user_level ON user_theory_progress(user_id, difficulty_level);

CREATE TABLE theory_subtopics (
  sub_topic_id VARCHAR(16) PRIMARY KEY,
  domain_id VARCHAR REFERENCES security_domains(domain_id) ON DELETE CASCADE NOT NULL,
  difficulty_level difficulty_level NOT NULL DEFAULT 'advanced',
  order_index INT NOT NULL,
  title VARCHAR(255) NOT NULL,
  content TEXT NOT NULL,
  source_url TEXT,
  updated_at TIMESTAMP DEFAULT now()
);
CREATE INDEX idx_theory_subtopics_domain ON theory_subtopics(domain_id, order_index);
CREATE INDEX idx_theory_subtopics_level_domain ON theory_subtopics(difficulty_level, domain_id, order_index);

CREATE TABLE training_settings (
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
);

INSERT INTO training_settings (id, default_max_scenarios, min_allowed_scenarios, max_allowed_scenarios)
VALUES (1, 10, 3, 15)
ON CONFLICT (id) DO NOTHING;

CREATE TABLE theory_translations (
  entity_type VARCHAR(16) NOT NULL CHECK (entity_type IN ('domain_overview', 'subtopic')),
  entity_id VARCHAR(32) NOT NULL,
  locale VARCHAR(10) NOT NULL,
  title VARCHAR(255) NOT NULL,
  content TEXT NOT NULL,
  updated_at TIMESTAMP DEFAULT now(),
  PRIMARY KEY (entity_type, entity_id, locale)
);
CREATE INDEX idx_theory_translations_locale ON theory_translations(locale, entity_type);

CREATE TABLE user_theory_subtopic_progress (
  user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
  sub_topic_id VARCHAR(16) REFERENCES theory_subtopics(sub_topic_id) ON DELETE CASCADE,
  completed_at TIMESTAMP DEFAULT now(),
  PRIMARY KEY (user_id, sub_topic_id)
);
CREATE INDEX idx_user_theory_subtopic_progress_user ON user_theory_subtopic_progress(user_id);

CREATE TABLE user_theory_sample_questions (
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
);
CREATE INDEX idx_user_theory_sample_q_user ON user_theory_sample_questions(user_id);

CREATE TABLE evaluation_metrics (
  eval_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID REFERENCES users(user_id),
  pre_score FLOAT NOT NULL,
  post_score FLOAT NOT NULL,
  improvement_pct FLOAT,
  csuq_scores JSONB,
  nasa_tlx_scores JSONB,
  skill_gap_summary JSONB,
  eval_date TIMESTAMP DEFAULT now(),
  notes TEXT
);

CREATE TABLE help_click_analytics (
  click_id BIGSERIAL PRIMARY KEY,
  user_id UUID REFERENCES users(user_id),
  session_id UUID REFERENCES simulation_sessions(session_id),
  button_type VARCHAR,
  context_step INT,
  scenario_id UUID REFERENCES scenarios(scenario_id),
  timestamp TIMESTAMP DEFAULT now()
);
CREATE INDEX idx_help_clicks_user ON help_click_analytics(user_id);
CREATE INDEX idx_help_clicks_scenario ON help_click_analytics(scenario_id);
CREATE INDEX idx_help_clicks_time ON help_click_analytics(timestamp);

CREATE TABLE IF NOT EXISTS nfr_evaluation_runs (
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
);
CREATE INDEX IF NOT EXISTS idx_nfr_evaluation_runs_created_at ON nfr_evaluation_runs(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_nfr_evaluation_runs_source ON nfr_evaluation_runs(source);

-- 1.8 Specialist & Community tables
CREATE TABLE analysis_threads (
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
);
CREATE INDEX idx_analysis_threads_scenario ON analysis_threads(scenario_id);
CREATE INDEX idx_analysis_threads_author ON analysis_threads(author_id);

CREATE TABLE thread_comments (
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
);
CREATE INDEX idx_thread_comments_thread ON thread_comments(thread_id);
CREATE INDEX idx_thread_comments_parent ON thread_comments(parent_comment_id);

CREATE TABLE thread_upvotes (
  thread_id UUID REFERENCES analysis_threads(thread_id) ON DELETE CASCADE,
  user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
  created_at TIMESTAMP DEFAULT now(),
  PRIMARY KEY (thread_id, user_id)
);

CREATE TABLE comment_upvotes (
  comment_id UUID REFERENCES thread_comments(comment_id) ON DELETE CASCADE,
  user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
  created_at TIMESTAMP DEFAULT now(),
  PRIMARY KEY (comment_id, user_id)
);

CREATE TABLE user_notifications (
  notification_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
  title VARCHAR(120) NOT NULL,
  message TEXT NOT NULL,
  template_key VARCHAR(64),
  template_params JSONB NOT NULL DEFAULT '{}'::jsonb,
  link_url VARCHAR(255),
  is_read BOOLEAN DEFAULT false,
  created_at TIMESTAMP DEFAULT now()
);
CREATE INDEX idx_user_notifications_user ON user_notifications(user_id);
CREATE INDEX idx_user_notifications_unread ON user_notifications(user_id, is_read);

