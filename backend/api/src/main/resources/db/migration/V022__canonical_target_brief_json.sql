-- The target brief now uses the lowerCamelCase names of the OpenAPI
-- TargetBriefResponse in storage, in worker commands and in HTTP responses.
-- Existing briefs were written with Go field names (PascalCase). This
-- migration rewrites their keys, and completes the resolution of briefs
-- that the user confirmed before the API recorded that confirmation.
-- The envelope of requirements_sessions.payload keeps its existing names.

CREATE FUNCTION course_ai_camel_brief_keys(value jsonb) RETURNS jsonb
LANGUAGE plpgsql IMMUTABLE AS $$
BEGIN
  CASE jsonb_typeof(value)
  WHEN 'object' THEN
    RETURN COALESCE((
      SELECT jsonb_object_agg(
        CASE WHEN key IN ('ReferenceURL', 'referenceURL') THEN 'referenceUrl'
             ELSE lower(left(key, 1)) || substr(key, 2) END,
        course_ai_camel_brief_keys(item))
      FROM jsonb_each(value) AS entry(key, item)), '{}'::jsonb);
  WHEN 'array' THEN
    RETURN COALESCE((
      SELECT jsonb_agg(course_ai_camel_brief_keys(item) ORDER BY position)
      FROM jsonb_array_elements(value) WITH ORDINALITY AS element(item, position)), '[]'::jsonb);
  ELSE
    RETURN value;
  END CASE;
END $$;

CREATE FUNCTION course_ai_brief_array(value jsonb) RETURNS jsonb
LANGUAGE sql IMMUTABLE AS $$
  SELECT CASE WHEN jsonb_typeof(value) = 'array' THEN value ELSE '[]'::jsonb END
$$;

UPDATE requirements_sessions
SET payload = payload
  || jsonb_build_object('DraftBrief', course_ai_camel_brief_keys(COALESCE(payload -> 'DraftBrief', '{}'::jsonb)))
  || jsonb_build_object('Assumptions', course_ai_camel_brief_keys(course_ai_brief_array(payload -> 'Assumptions')))
  || jsonb_build_object('Conflicts', course_ai_camel_brief_keys(course_ai_brief_array(payload -> 'Conflicts')));

-- The only way to set confirmed_brief is the confirmation endpoint, so every
-- stored brief was confirmed by its owner.
UPDATE generation_requests request
SET confirmed_brief = brief.value
  || jsonb_build_object('resolution',
       COALESCE(brief.value -> 'resolution', '{}'::jsonb)
       || jsonb_build_object(
            'confirmedByUser', true,
            'needsDiagnostic', COALESCE(brief.value -> 'resolution' -> 'needsDiagnostic', 'false'::jsonb),
            'assumptions', course_ai_brief_array(session.payload -> 'Assumptions'),
            'conflicts', course_ai_brief_array(session.payload -> 'Conflicts'),
            'evidence', course_ai_brief_array(brief.value -> 'resolution' -> 'evidence')))
FROM (SELECT id, course_ai_camel_brief_keys(confirmed_brief) AS value
      FROM generation_requests WHERE confirmed_brief IS NOT NULL) AS brief
LEFT JOIN requirements_sessions session ON session.request_id = brief.id
WHERE request.id = brief.id;

DROP FUNCTION course_ai_camel_brief_keys(jsonb);
DROP FUNCTION course_ai_brief_array(jsonb);
