-- One quiz per lesson, per module and per course, corrected by the server.
ALTER TYPE generation_job_kind ADD VALUE 'module_quiz' BEFORE 'module_content';
ALTER TYPE generation_job_kind ADD VALUE 'course_quiz' BEFORE 'module_content';

ALTER TABLE generation_events DROP CONSTRAINT generation_events_kind_check;
ALTER TABLE generation_events ADD CONSTRAINT generation_events_kind_check
  CHECK (kind IN ('brief_questionnaire', 'brief_finalize', 'architecture', 'lesson_plan', 'lesson_content',
                  'module_quiz', 'course_quiz', 'module_content', 'finalize_course', 'pipeline'));

CREATE TYPE quiz_scope AS ENUM ('lesson', 'module', 'course');

CREATE TABLE quizzes (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  course_id uuid NOT NULL REFERENCES courses (id) ON DELETE CASCADE,
  scope quiz_scope NOT NULL,
  module_id uuid REFERENCES modules (id) ON DELETE CASCADE,
  lesson_id uuid REFERENCES lessons (id) ON DELETE CASCADE,
  title text NOT NULL,
  objective text NOT NULL,
  -- [{order, type, question, options: [{id, text}], answer: [id], explanation, sourceLessonId}]
  questions jsonb NOT NULL,
  raw_ai_output jsonb,
  created_at timestamptz NOT NULL DEFAULT current_timestamp,
  updated_at timestamptz NOT NULL DEFAULT current_timestamp,
  CONSTRAINT quizzes_target_check CHECK (
    (scope = 'lesson') = (lesson_id IS NOT NULL) AND (scope = 'module') = (module_id IS NOT NULL)),
  CONSTRAINT quizzes_questions_check CHECK (
    CASE WHEN jsonb_typeof(questions) = 'array' THEN jsonb_array_length(questions) > 0 ELSE false END)
);
CREATE INDEX quizzes_course_idx ON quizzes (course_id);
CREATE UNIQUE INDEX quizzes_lesson_unique ON quizzes (lesson_id) WHERE scope = 'lesson';
CREATE UNIQUE INDEX quizzes_module_unique ON quizzes (module_id) WHERE scope = 'module';
CREATE UNIQUE INDEX quizzes_course_unique ON quizzes (course_id) WHERE scope = 'course';

CREATE TABLE quiz_attempts (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  quiz_id uuid NOT NULL REFERENCES quizzes (id) ON DELETE CASCADE,
  owner_id text NOT NULL,
  -- [{questionOrder, selectedOptionIds: [id]}]
  answers jsonb NOT NULL CHECK (jsonb_typeof(answers) = 'array'),
  score_percent integer NOT NULL CHECK (score_percent BETWEEN 0 AND 100),
  passed boolean NOT NULL,
  created_at timestamptz NOT NULL DEFAULT current_timestamp
);
CREATE INDEX quiz_attempts_quiz_idx ON quiz_attempts (quiz_id, created_at DESC);
CREATE INDEX quiz_attempts_passed_idx ON quiz_attempts (quiz_id) WHERE passed;

-- Progression rule, defined once. A course has one owner, so an attempt always
-- belongs to the owner of the quiz.
CREATE VIEW quiz_states AS
SELECT q.id AS quiz_id,
  EXISTS (SELECT 1 FROM quiz_attempts a WHERE a.quiz_id = q.id AND a.passed) AS passed,
  CASE q.scope
    WHEN 'lesson' THEN true
    WHEN 'module' THEN NOT EXISTS (
      SELECT 1 FROM lessons l WHERE l.module_id = q.module_id AND NOT EXISTS (
        SELECT 1 FROM quizzes lq JOIN quiz_attempts a ON a.quiz_id = lq.id
        WHERE lq.lesson_id = l.id AND a.passed))
    ELSE NOT EXISTS (
      SELECT 1 FROM modules m WHERE m.course_id = q.course_id AND NOT EXISTS (
        SELECT 1 FROM quizzes mq JOIN quiz_attempts a ON a.quiz_id = mq.id
        WHERE mq.module_id = m.id AND a.passed))
  END AS unlocked
FROM quizzes q;
