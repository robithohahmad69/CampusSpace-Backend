package route

import (
	"github.com/gofiber/fiber/v2"

	"github.com/Arvvvii/CampusSpace-Backend/app/repository"
	"github.com/Arvvvii/CampusSpace-Backend/app/service"
	"github.com/Arvvvii/CampusSpace-Backend/middleware"
)

// RegisterRoutes menjadi pintu tunggal pendaftaran middleware (dasar, CORS, autentikasi, otorisasi)
// serta seluruh endpoint aplikasi CampusSpace.
func RegisterRoutes(
	app *fiber.App,
	userRepo repository.UserRepository,
	authService service.AuthService,
	userService service.UserService,
	roomService service.RoomService,
	bookingService service.BookingService,
	jwtSecret string,
	corsAllowedOrigins string,
) {
	middleware.Register(app, corsAllowedOrigins)
	auth := middleware.Authenticate(userRepo, jwtSecret)
	adminOnly := middleware.AuthorizeRoles("admin")

	// 1. Health Check (Publik)
	app.Get("/", func(c *fiber.Ctx) error {
		return jsonSuccess(c, fiber.StatusOK, "CampusSpace Backend API is running", fiber.Map{
			"service": "CampusSpace-Backend",
			"version": "1.0.0",
		})
	})

	// 2. Endpoint Auth (Register & Login publik; /me wajib autentikasi)
	authRoute := NewAuthRoute(authService)
	authGroup := app.Group("/auth")
	authGroup.Post("/register", authRoute.Register)
	authGroup.Post("/login", authRoute.Login)
	authGroup.Get("/me", auth, authRoute.Me)

	// 3. Endpoint Manajemen User & Approver Rooms (Khusus admin)
	userRoute := NewUserRoute(userService)
	users := app.Group("/users", auth, adminOnly)
	users.Get("/", userRoute.GetAllUsers)
	users.Patch("/:id/status", userRoute.UpdateUserStatus)
	users.Patch("/:id/role", userRoute.UpdateUserRole)

	approverRooms := app.Group("/approver-rooms", auth, adminOnly)
	approverRooms.Get("/", userRoute.GetAllApproverRooms)
	approverRooms.Post("/", userRoute.AssignApproverRoom)
	approverRooms.Delete("/:id", userRoute.RemoveApproverRoom)

	// 4. Endpoint Rooms (Read publik; Create/Update/Soft Delete khusus admin)
	roomRoute := NewRoomRoute(roomService)
	rooms := app.Group("/rooms")
	rooms.Get("/", roomRoute.GetAllRooms)
	rooms.Get("/:id", roomRoute.GetRoomByID)
	rooms.Post("/", auth, adminOnly, roomRoute.CreateRoom)
	rooms.Put("/:id", auth, adminOnly, roomRoute.UpdateRoom)
	rooms.Delete("/:id", auth, adminOnly, roomRoute.DeactivateRoom)

	// 5. Endpoint Bookings (Availability publik; operasi lain wajib autentikasi + RBAC)
	bookingRoute := NewBookingRoute(bookingService)
	bookings := app.Group("/bookings")
	bookings.Get("/availability", bookingRoute.CheckAvailability)
	bookings.Get("/", auth, middleware.AuthorizeRoles("student", "approver", "admin"), bookingRoute.GetAllBookings)
	bookings.Get("/:id", auth, middleware.AuthorizeRoles("student", "approver", "admin"), bookingRoute.GetBookingByID)
	bookings.Get("/:id/logs", auth, middleware.AuthorizeRoles("student", "approver", "admin"), bookingRoute.GetBookingLogs)
	bookings.Post("/", auth, middleware.AuthorizeRoles("student"), bookingRoute.CreateBooking)
	bookings.Patch("/:id/status", auth, middleware.AuthorizeRoles("student", "approver"), bookingRoute.UpdateBookingStatus)
}
