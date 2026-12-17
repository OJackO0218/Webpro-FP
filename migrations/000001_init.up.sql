-- CodeRush initial schema (MySQL 8, InnoDB, utf8mb4)
-- Owner: Hussein (CRUD & migrations)

CREATE TABLE IF NOT EXISTS users (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    username VARCHAR(50) NOT NULL,
    email VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role ENUM('user', 'admin') NOT NULL DEFAULT 'user',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_users_username (username),
    UNIQUE KEY uq_users_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS challenges (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL,
    difficulty ENUM('easy', 'medium', 'hard') NOT NULL DEFAULT 'easy',
    publish_date DATE NOT NULL,
    starter_code TEXT NOT NULL,
    created_by BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY idx_challenges_publish_date (publish_date),
    KEY idx_challenges_created_by (created_by),
    CONSTRAINT fk_challenges_created_by
        FOREIGN KEY (created_by) REFERENCES users (id)
        ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS test_cases (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    challenge_id BIGINT UNSIGNED NOT NULL,
    input TEXT NOT NULL,
    expected_output TEXT NOT NULL,
    is_hidden BOOLEAN NOT NULL DEFAULT FALSE,
    points_weight INT NOT NULL DEFAULT 10,
    PRIMARY KEY (id),
    KEY idx_test_cases_challenge_id (challenge_id),
    CONSTRAINT fk_test_cases_challenge_id
        FOREIGN KEY (challenge_id) REFERENCES challenges (id)
        ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS code_quizzes (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    title VARCHAR(200) NOT NULL,
    language ENUM('c', 'cpp', 'python') NOT NULL,
    code_template TEXT NOT NULL,
    expected_output TEXT NOT NULL,
    correct_answer TEXT NOT NULL,
    explanation TEXT NOT NULL,
    created_by BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (id),
    KEY idx_code_quizzes_created_by (created_by),
    CONSTRAINT fk_code_quizzes_created_by
        FOREIGN KEY (created_by) REFERENCES users (id)
        ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS bug_questions (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    title VARCHAR(200) NOT NULL,
    language ENUM('c', 'cpp', 'python') NOT NULL,
    buggy_code TEXT NOT NULL,
    bug_line_number INT NOT NULL,
    fixed_line TEXT NOT NULL,
    expected_output TEXT NOT NULL,
    explanation TEXT NOT NULL,
    created_by BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (id),
    KEY idx_bug_questions_created_by (created_by),
    CONSTRAINT fk_bug_questions_created_by
        FOREIGN KEY (created_by) REFERENCES users (id)
        ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS game_sessions (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    user_id BIGINT UNSIGNED NOT NULL,
    mode ENUM('daily', 'quiz', 'bug') NOT NULL,
    started_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    finished_at TIMESTAMP NULL DEFAULT NULL,
    PRIMARY KEY (id),
    KEY idx_game_sessions_user_id (user_id),
    CONSTRAINT fk_game_sessions_user_id
        FOREIGN KEY (user_id) REFERENCES users (id)
        ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS submissions (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    user_id BIGINT UNSIGNED NOT NULL,
    session_id BIGINT UNSIGNED NULL DEFAULT NULL,
    challenge_id BIGINT UNSIGNED NULL DEFAULT NULL,
    quiz_id BIGINT UNSIGNED NULL DEFAULT NULL,
    bug_question_id BIGINT UNSIGNED NULL DEFAULT NULL,
    language ENUM('c', 'cpp', 'python') NOT NULL,
    source_code TEXT NOT NULL,
    judge0_token VARCHAR(100) NULL DEFAULT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    stdout TEXT NULL,
    stderr TEXT NULL,
    time_ms INT NULL DEFAULT NULL,
    memory_kb INT NULL DEFAULT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_submissions_user_created (user_id, created_at),
    KEY idx_submissions_session_id (session_id),
    KEY idx_submissions_challenge_id (challenge_id),
    KEY idx_submissions_quiz_id (quiz_id),
    KEY idx_submissions_bug_question_id (bug_question_id),
    CONSTRAINT chk_submissions_single_target CHECK (
        (challenge_id IS NOT NULL) + (quiz_id IS NOT NULL) + (bug_question_id IS NOT NULL) = 1
    ),
    CONSTRAINT fk_submissions_user_id
        FOREIGN KEY (user_id) REFERENCES users (id)
        ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT fk_submissions_session_id
        FOREIGN KEY (session_id) REFERENCES game_sessions (id)
        ON DELETE SET NULL ON UPDATE CASCADE,
    CONSTRAINT fk_submissions_challenge_id
        FOREIGN KEY (challenge_id) REFERENCES challenges (id)
        ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT fk_submissions_quiz_id
        FOREIGN KEY (quiz_id) REFERENCES code_quizzes (id)
        ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT fk_submissions_bug_question_id
        FOREIGN KEY (bug_question_id) REFERENCES bug_questions (id)
        ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS scores (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    user_id BIGINT UNSIGNED NOT NULL,
    session_id BIGINT UNSIGNED NOT NULL,
    mode ENUM('daily', 'quiz', 'bug') NOT NULL,
    points INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_scores_user_id (user_id),
    KEY idx_scores_session_id (session_id),
    CONSTRAINT fk_scores_user_id
        FOREIGN KEY (user_id) REFERENCES users (id)
        ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT fk_scores_session_id
        FOREIGN KEY (session_id) REFERENCES game_sessions (id)
        ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
