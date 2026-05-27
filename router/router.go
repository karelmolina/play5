package router

import "github.com/gofiber/fiber/v3"

func SetupRoutes(app *fiber.App) {
	api := app.Group("/api/v1")

	api.Post("/register", RegisterHandler)
	api.Post("/login", LoginHandler)

	api.Get("/me", AuthMiddleware, GetMeHandler)
	api.Patch("/me", AuthMiddleware, UpdateMeHandler)

	api.Get("/users", AuthMiddleware, AdminMiddleware, ListUsersHandler)
	api.Patch("/users/:id/approve", AuthMiddleware, AdminMiddleware, ApproveUserHandler)
	api.Patch("/users/:id/role", AuthMiddleware, AdminMiddleware, UpdateUserRoleHandler)

	api.Get("/positions", ListPositionsHandler)

	// Event routes
	api.Post("/events", AuthMiddleware, AdminMiddleware, CreateEventHandler)
	api.Get("/events", AuthMiddleware, ListEventsHandler)
	api.Get("/events/:id", AuthMiddleware, GetEventHandler)
	api.Patch("/events/:id", AuthMiddleware, AdminMiddleware, UpdateEventHandler)
	api.Delete("/events/:id", AuthMiddleware, AdminMiddleware, DeleteEventHandler)

	// RSVP routes
	api.Post("/events/:id/responses", AuthMiddleware, RespondToEventHandler)
	api.Patch("/events/:id/responses/me", AuthMiddleware, UpdateMyResponseHandler)
	api.Get("/events/:id/responses/me", AuthMiddleware, GetMyResponseHandler)
	api.Get("/events/:id/responses", AuthMiddleware, AdminMiddleware, ListEventResponsesHandler)
}
