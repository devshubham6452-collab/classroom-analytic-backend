CREATE TABLE schools    (
                        id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
                        name VARCHAR(255) NOT NULL,
                        location VARCHAR(255) NOT NULL
);

CREATE TABLE classrooms (
                        id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
                        school_id BIGINT UNSIGNED NOT NULL,
                        name VARCHAR(255) NOT NULL,
                        FOREIGN KEY (school_id) REFERENCES schools(id)
);

CREATE TABLE users      (
                        id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
                        school_id BIGINT UNSIGNED NOT NULL,
                        role ENUM('student','teacher') NOT NULL,
                        name VARCHAR(255) NOT NULL,
                        email VARCHAR(255) NOT NULL UNIQUE,
                        FOREIGN KEY (school_id) REFERENCES schools(id)
);

CREATE TABLE quizzes    (
                        id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
                        classroom_id BIGINT UNSIGNED NOT NULL,
                        teacher_id BIGINT UNSIGNED NOT NULL,
                        title VARCHAR(255) NOT NULL,
                        start_time DATETIME NOT NULL,
                        end_time DATETIME NOT NULL,
                        FOREIGN KEY (classroom_id) REFERENCES classrooms(id),
                        FOREIGN KEY (teacher_id) REFERENCES users(id)
);

CREATE TABLE questions  (
                        id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
                        quiz_id BIGINT UNSIGNED NOT NULL,
                        content TEXT NOT NULL,
                        options JSON NOT NULL,
                        correct_option VARCHAR(255) NOT NULL,
                        FOREIGN KEY (quiz_id) REFERENCES quizzes(id)
);

CREATE TABLE responses  (
                        id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
                        student_id BIGINT UNSIGNED NOT NULL,
                        question_id BIGINT UNSIGNED NOT NULL,
                        selected_option VARCHAR(255) NOT NULL,
                        submitted_at DATETIME NOT NULL,
                        duration_ms INT NOT NULL,
                        is_correct BOOLEAN NOT NULL,
                        FOREIGN KEY (student_id) REFERENCES users(id),
                        FOREIGN KEY (question_id) REFERENCES questions(id)
);

CREATE TABLE events     (
                        id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
                        user_id BIGINT UNSIGNED NOT NULL,
                        quiz_id BIGINT UNSIGNED NULL,
                        question_id BIGINT UNSIGNED NULL,
                        event_type VARCHAR(255) NOT NULL,
                        source_app ENUM('whiteboard','notebook') NOT NULL,
                        timestamp DATETIME NOT NULL,
                        payload JSON NOT NULL,
                        FOREIGN KEY (user_id) REFERENCES users(id),
                        FOREIGN KEY (quiz_id) REFERENCES quizzes(id),
                        FOREIGN KEY (question_id) REFERENCES questions(id)
);
