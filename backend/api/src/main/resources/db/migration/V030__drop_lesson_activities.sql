-- Removes what the quizzes and the MDX lessons replace. V027 emptied these tables.
DROP TABLE lesson_exercises;
DROP TABLE lesson_quizzes;

ALTER TABLE lessons
  DROP COLUMN type,
  DROP COLUMN requires_diagram,
  DROP COLUMN completed_at;
ALTER TABLE courses
  DROP COLUMN final_project_title,
  DROP COLUMN final_project_description,
  DROP COLUMN final_project_constraints;

DROP TYPE lesson_type;
DROP TYPE exercise_type;
DROP TYPE quiz_type;
DROP TYPE activity_difficulty;
