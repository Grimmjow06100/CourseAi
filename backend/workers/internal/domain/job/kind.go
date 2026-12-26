// Package job names the computations requested by the API.
package job

type Kind string

const (
	KindBriefQuestionnaire Kind = "brief_questionnaire"
	KindBriefFinalize      Kind = "brief_finalize"
	KindArchitecture       Kind = "architecture"
	KindLessonPlan         Kind = "lesson_plan"
	KindLessonContent      Kind = "lesson_content"
	KindModuleQuiz         Kind = "module_quiz"
	KindCourseQuiz         Kind = "course_quiz"
)
