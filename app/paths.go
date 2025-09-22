package app

import (
	"quiz-app/api/controller"
)

func registerPaths(healthController *controller.HealthController,
	whiteboardController *controller.WhiteboardAppController, notebookController *controller.NotebookAppController) {

	engine.GET("/ping", healthController.PingCheck)

	apiV1 := engine.Group("/api/v1")

	apiV1.POST("/quizzes", whiteboardController.CreateQuiz)
	apiV1.GET("/quizzes", whiteboardController.ListQuizzes)
	apiV1.POST("/quizzes/:quizID/submit", notebookController.SubmitAnswer)
	apiV1.GET("/reports/student/:studentID", notebookController.StudentReport)
}
