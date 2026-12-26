SELECT jsonb_build_object(
  'requestId', r.id, 'generationAttempt', r.generation_attempt,
  'revision', r.tracking_revision::text, 'observedAt', clock_timestamp(),
  'pipelineStatus', r.pipeline_status, 'title', COALESCE(c.title, r.confirmed_brief->>'title', ''),
  'courseId', c.id, 'createdAt', r.created_at,
  'completedAt', r.completed_at,
  'isOutOfScope', (COALESCE(rs.status, '') = 'out_of_scope'), 'requirementsStatus', rs.status, 'historyComplete', r.history_complete,
  'contentComplete', COALESCE(cs.content_complete, false),
  'hasCourseQuiz', EXISTS (SELECT 1 FROM quizzes q WHERE q.course_id = c.id AND q.scope = 'course'),
  'modules', COALESCE((SELECT jsonb_agg(jsonb_build_object(
    'id', m.id, 'title', m.title, 'order', m.module_order,
    'hasQuiz', EXISTS (SELECT 1 FROM quizzes q WHERE q.module_id = m.id),
    'lessons', COALESCE((SELECT jsonb_agg(jsonb_build_object(
      'id', l.id, 'title', l.title, 'order', l.lesson_order,
      'hasContent', lesson_has_content(l.content_mdx)
    ) ORDER BY l.lesson_order) FROM lessons l WHERE l.module_id = m.id), '[]'::jsonb)
  ) ORDER BY m.module_order) FROM modules m WHERE m.course_id = c.id), '[]'::jsonb),
  'operations', COALESCE((SELECT jsonb_agg(jsonb_build_object(
    'id', j.id, 'parentJobId', j.parent_job_id, 'targetId', j.target_id,
    'kind', j.kind, 'status', j.status, 'operationVersion', j.operation_version,
    'supersedesJobId', j.supersedes_job_id, 'attemptCount', j.attempt_count,
    'maxAttempts', j.max_attempts, 'availableAt', j.available_at,
    'startedAt', j.started_at, 'completedAt', j.completed_at,
    'failureCode', CASE
      WHEN j.status = 'cancelled' THEN 'cancelled'
      WHEN j.status NOT IN ('failed', 'retry_scheduled') THEN NULL
      WHEN j.last_error_code IN ('invalid_command', 'invalid_api_key', 'insufficient_quota', 'model_not_found', 'invalid_request_error', 'openai_http_400', 'openai_http_401', 'openai_http_403', 'openai_http_404') THEN 'operator_action_required'
      WHEN j.status = 'failed' AND j.attempt_count >= j.max_attempts THEN 'retry_exhausted'
      ELSE 'generation_failed' END
  ) ORDER BY j.created_at, j.id) FROM generation_jobs j
    WHERE j.request_id = r.id AND j.generation_attempt = r.generation_attempt AND j.is_current), '[]'::jsonb)
)::jsonb AS snapshot
FROM generation_requests r LEFT JOIN courses c ON c.request_id = r.id
LEFT JOIN requirements_sessions rs ON rs.request_id = r.id
LEFT JOIN course_content_states cs ON cs.course_id = c.id WHERE r.id = :request AND r.owner_id = :owner;

