-- A learner's latest sessions, newest first, without reading the rest of
-- their history (recent verses for the passage pools, ADR 0012).
-- The generator also proposed dropping and re-adding five unchanged CHECK
-- constraints (a difference of spelling only); those statements were removed.
-- Create index "idx_learning_sessions_user_created" to table: "learning_sessions"
CREATE INDEX "idx_learning_sessions_user_created" ON "learning_sessions" ("user_id", "created_at" DESC);
