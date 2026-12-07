-- Create "magic_links" table
CREATE TABLE "magic_links" (
  "id" uuid NOT NULL,
  "email_normalized" character varying(320) NOT NULL,
  "token_hash" character varying(64) NOT NULL,
  "created_at" timestamptz NOT NULL,
  "expires_at" timestamptz NOT NULL,
  "consumed_at" timestamptz NULL,
  PRIMARY KEY ("id")
);
-- Create index "idx_magic_links_email_created" to table: "magic_links"
CREATE INDEX "idx_magic_links_email_created" ON "magic_links" ("email_normalized", "created_at");
-- Create index "idx_magic_links_token_hash" to table: "magic_links"
CREATE UNIQUE INDEX "idx_magic_links_token_hash" ON "magic_links" ("token_hash");
-- Create "users" table
CREATE TABLE "users" (
  "id" uuid NOT NULL,
  "email_normalized" character varying(320) NOT NULL,
  "email_display" character varying(320) NOT NULL,
  "created_at" timestamptz NOT NULL,
  "timezone" character varying(64) NOT NULL DEFAULT 'UTC',
  "timezone_confirmed" boolean NOT NULL DEFAULT false,
  "daily_goal" bigint NOT NULL DEFAULT 1,
  PRIMARY KEY ("id"),
  CONSTRAINT "chk_users_daily_goal" CHECK ((daily_goal >= 1) AND (daily_goal <= 3))
);
-- Create index "idx_users_email_normalized" to table: "users"
CREATE UNIQUE INDEX "idx_users_email_normalized" ON "users" ("email_normalized");
-- Create "auth_rate_limits" table
CREATE TABLE "auth_rate_limits" (
  "bucket" character varying(64) NOT NULL,
  "window_start" timestamptz NOT NULL,
  "count" bigint NOT NULL,
  "expires_at" timestamptz NOT NULL,
  PRIMARY KEY ("bucket", "window_start")
);
-- Create index "idx_auth_rate_limits_expires_at" to table: "auth_rate_limits"
CREATE INDEX "idx_auth_rate_limits_expires_at" ON "auth_rate_limits" ("expires_at");
-- Create "achievements" table
CREATE TABLE "achievements" (
  "user_id" uuid NOT NULL,
  "achievement_id" character varying(64) NOT NULL,
  "earned_at" timestamptz NOT NULL,
  PRIMARY KEY ("user_id", "achievement_id"),
  CONSTRAINT "fk_achievements_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create "activity_days" table
CREATE TABLE "activity_days" (
  "user_id" uuid NOT NULL,
  "local_date" date NOT NULL,
  "timezone_at_credit" character varying(64) NOT NULL,
  "credited_at" timestamptz NOT NULL,
  "session_count" bigint NOT NULL DEFAULT 1,
  PRIMARY KEY ("user_id", "local_date"),
  CONSTRAINT "fk_activity_days_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create "learning_sessions" table
CREATE TABLE "learning_sessions" (
  "id" uuid NOT NULL,
  "user_id" uuid NOT NULL,
  "kind" character varying(16) NOT NULL,
  "lesson_id" character varying(64) NULL,
  "content_version" character varying(64) NOT NULL,
  "seed" bigint NOT NULL,
  "status" character varying(16) NOT NULL,
  "current_position" bigint NOT NULL DEFAULT 0,
  "filters" jsonb NULL,
  "created_at" timestamptz NOT NULL,
  "completed_at" timestamptz NULL,
  "checkpoint_result" jsonb NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_learning_sessions_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "chk_learning_sessions_kind" CHECK ((kind)::text = ANY ((ARRAY['lesson'::character varying, 'review'::character varying, 'practice'::character varying])::text[])),
  CONSTRAINT "chk_learning_sessions_status" CHECK ((status)::text = ANY ((ARRAY['active'::character varying, 'completed'::character varying, 'abandoned'::character varying])::text[]))
);
-- Create index "idx_learning_sessions_one_active" to table: "learning_sessions"
CREATE UNIQUE INDEX "idx_learning_sessions_one_active" ON "learning_sessions" ("user_id") WHERE ((status)::text = 'active'::text);
-- Create index "idx_learning_sessions_user_id" to table: "learning_sessions"
CREATE INDEX "idx_learning_sessions_user_id" ON "learning_sessions" ("user_id");
-- Create "session_items" table
CREATE TABLE "session_items" (
  "id" uuid NOT NULL,
  "session_id" uuid NOT NULL,
  "position" bigint NOT NULL,
  "template_id" character varying(32) NOT NULL,
  "item_key" character varying(160) NOT NULL,
  "snapshot" jsonb NOT NULL,
  "state" character varying(16) NOT NULL,
  "hint_used" boolean NOT NULL DEFAULT false,
  "remedial" boolean NOT NULL DEFAULT false,
  "remedial_for" uuid NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_session_items_session" FOREIGN KEY ("session_id") REFERENCES "learning_sessions" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "chk_session_items_state" CHECK ((state)::text = ANY ((ARRAY['pending'::character varying, 'answered'::character varying, 'done'::character varying])::text[]))
);
-- Create index "idx_session_items_position" to table: "session_items"
CREATE UNIQUE INDEX "idx_session_items_position" ON "session_items" ("session_id", "position");
-- Create "attempts" table
CREATE TABLE "attempts" (
  "id" uuid NOT NULL,
  "session_item_id" uuid NOT NULL,
  "user_id" uuid NOT NULL,
  "idempotency_key" character varying(64) NOT NULL,
  "response_hash" character varying(64) NOT NULL,
  "answer" jsonb NOT NULL,
  "result" jsonb NOT NULL,
  "hint_used" boolean NOT NULL,
  "first_attempt" boolean NOT NULL,
  "correct" boolean NOT NULL,
  "created_at" timestamptz NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_attempts_session_item" FOREIGN KEY ("session_item_id") REFERENCES "session_items" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "fk_attempts_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "idx_attempts_session_item_id" to table: "attempts"
CREATE UNIQUE INDEX "idx_attempts_session_item_id" ON "attempts" ("session_item_id");
-- Create index "idx_attempts_user_key" to table: "attempts"
CREATE UNIQUE INDEX "idx_attempts_user_key" ON "attempts" ("user_id", "idempotency_key");
-- Create "auth_sessions" table
CREATE TABLE "auth_sessions" (
  "id" uuid NOT NULL,
  "user_id" uuid NOT NULL,
  "token_hash" character varying(64) NOT NULL,
  "created_at" timestamptz NOT NULL,
  "expires_at" timestamptz NOT NULL,
  "last_seen_at" timestamptz NOT NULL,
  "revoked_at" timestamptz NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_auth_sessions_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "idx_auth_sessions_token_hash" to table: "auth_sessions"
CREATE UNIQUE INDEX "idx_auth_sessions_token_hash" ON "auth_sessions" ("token_hash");
-- Create index "idx_auth_sessions_user_id" to table: "auth_sessions"
CREATE INDEX "idx_auth_sessions_user_id" ON "auth_sessions" ("user_id");
-- Create "lesson_progresses" table
CREATE TABLE "lesson_progresses" (
  "user_id" uuid NOT NULL,
  "lesson_id" character varying(64) NOT NULL,
  "content_version" character varying(64) NOT NULL,
  "status" character varying(16) NOT NULL,
  "seen_steps" jsonb NOT NULL,
  "started_at" timestamptz NOT NULL,
  "completed_at" timestamptz NULL,
  "best_score" numeric NOT NULL DEFAULT 0,
  PRIMARY KEY ("user_id", "lesson_id", "content_version"),
  CONSTRAINT "fk_lesson_progresses_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "chk_lesson_progress_status" CHECK ((status)::text = ANY ((ARRAY['in_progress'::character varying, 'completed'::character varying])::text[]))
);
-- Create "review_targets" table
CREATE TABLE "review_targets" (
  "user_id" uuid NOT NULL,
  "target_id" character varying(96) NOT NULL,
  "stage" bigint NOT NULL,
  "due_at" timestamptz NOT NULL,
  "last_review_at" timestamptz NULL,
  "last_result" character varying(16) NOT NULL DEFAULT '',
  "independent_correct" bigint NOT NULL DEFAULT 0,
  "independent_wrong" bigint NOT NULL DEFAULT 0,
  "lapse_count" bigint NOT NULL DEFAULT 0,
  "content_version" character varying(64) NOT NULL,
  PRIMARY KEY ("user_id", "target_id"),
  CONSTRAINT "fk_review_targets_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "chk_review_targets_stage" CHECK ((stage >= 0) AND (stage <= 5))
);
-- Create index "idx_review_targets_due" to table: "review_targets"
CREATE INDEX "idx_review_targets_due" ON "review_targets" ("user_id", "due_at");
-- Create "target_evidences" table
CREATE TABLE "target_evidences" (
  "attempt_id" uuid NOT NULL,
  "target_id" character varying(96) NOT NULL,
  "session_id" uuid NOT NULL,
  "user_id" uuid NOT NULL,
  "outcome" character varying(16) NOT NULL,
  "hinted" boolean NOT NULL,
  "independent" boolean NOT NULL,
  "stage_changed" boolean NOT NULL DEFAULT false,
  "created_at" timestamptz NOT NULL,
  PRIMARY KEY ("attempt_id", "target_id"),
  CONSTRAINT "fk_target_evidences_attempt" FOREIGN KEY ("attempt_id") REFERENCES "attempts" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "chk_target_evidence_outcome" CHECK ((outcome)::text = ANY ((ARRAY['correct'::character varying, 'wrong'::character varying])::text[]))
);
-- Create index "idx_target_evidence_session" to table: "target_evidences"
CREATE INDEX "idx_target_evidence_session" ON "target_evidences" ("session_id");
-- Create index "idx_target_evidences_user_id" to table: "target_evidences"
CREATE INDEX "idx_target_evidences_user_id" ON "target_evidences" ("user_id");
-- Create "user_concepts" table
CREATE TABLE "user_concepts" (
  "user_id" uuid NOT NULL,
  "concept_id" character varying(96) NOT NULL,
  "introduced_at" timestamptz NOT NULL,
  "content_version" character varying(64) NOT NULL,
  PRIMARY KEY ("user_id", "concept_id"),
  CONSTRAINT "fk_user_concepts_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create "user_lexemes" table
CREATE TABLE "user_lexemes" (
  "user_id" uuid NOT NULL,
  "lexeme_id" character varying(64) NOT NULL,
  "introduced_at" timestamptz NOT NULL,
  "content_version" character varying(64) NOT NULL,
  PRIMARY KEY ("user_id", "lexeme_id"),
  CONSTRAINT "fk_user_lexemes_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create "xp_events" table
CREATE TABLE "xp_events" (
  "user_id" uuid NOT NULL,
  "event_key" character varying(128) NOT NULL,
  "amount" bigint NOT NULL,
  "source" character varying(32) NOT NULL,
  "created_at" timestamptz NOT NULL,
  PRIMARY KEY ("user_id", "event_key"),
  CONSTRAINT "fk_xp_events_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
