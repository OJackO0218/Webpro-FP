-- Rollback CodeRush initial schema
-- Owner: Hussein (CRUD & migrations)

DROP TABLE IF EXISTS scores;
DROP TABLE IF EXISTS submissions;
DROP TABLE IF EXISTS game_sessions;
DROP TABLE IF EXISTS bug_questions;
DROP TABLE IF EXISTS code_quizzes;
DROP TABLE IF EXISTS test_cases;
DROP TABLE IF EXISTS challenges;
DROP TABLE IF EXISTS users;
