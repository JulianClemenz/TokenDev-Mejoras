package main

import (
	"AppFitness/handlers"
	"AppFitness/middleware"
	"AppFitness/repositories"
	"AppFitness/services"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	fmt.Println("Iniciando AppFitness...")

	// 1. Conexión a la Base de Datos
	db := repositories.NewMongoDB()

	defer func() {
		log.Println("Cerrando conexion con MongoDB...")
		if err := db.Disconnect(); err != nil {
			log.Fatalf("Error al desconectar MongoDB: %v", err)
		}
	}()
	log.Println("Conectado a MongoDB exitosamente.")

	// 2. Dependencias y Repositorios
	userRepo := repositories.NewUserRepository(db)
	sessionRepo := repositories.NewSessionRepository(db)
	exerciseRepo := repositories.NewExcerciseRepository(db)
	routineRepo := repositories.NewRoutineRepository(db)
	workoutRepo := repositories.NewWorkoutRepository(db)

	// 3. Servicios
	authService := services.NewAuthService(userRepo, sessionRepo)
	userService := services.NewUserService(userRepo)
	exerciseService := services.NewExcerciseService(exerciseRepo)
	routineService := services.NewRoutineService(routineRepo, exerciseRepo)
	workoutService := services.NewWorkoutService(workoutRepo, routineRepo, userRepo)
	adminService := services.NewAdminService(userRepo, exerciseRepo, routineRepo, sessionRepo)

	// 4. Handlers
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)
	exerciseHandler := handlers.NewExerciseHandler(exerciseService)
	routineHandler := handlers.NewRoutineHandler(routineService)
	workoutHandler := handlers.NewWorkoutHadler(workoutService)
	adminHandler := handlers.NewAdminHandler(adminService)

	router := gin.Default()

	// Configuración de estáticos y plantillas
	router.Static("/statics", "./statics")
	router.LoadHTMLGlob("templates/*")

	// --- RUTAS DE VISTA PÚBLICAS ---
	router.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})
	router.GET("/login", func(c *gin.Context) {
		c.HTML(http.StatusOK, "login.html", nil)
	})
	router.GET("/register", func(c *gin.Context) {
		c.HTML(http.StatusOK, "register1.html", nil)
	})
	router.GET("/register2", func(c *gin.Context) {
		c.HTML(http.StatusOK, "register2.html", nil)
	})
	router.GET("/saber-mas", func(c *gin.Context) {
		c.HTML(http.StatusOK, "info.html", nil)
	})

	// --- RUTAS DE VISTA PRIVADAS (Con Layout Maestro) ---

	// Dashboards
	router.GET("/dashboard-user", func(c *gin.Context) {
		c.HTML(http.StatusOK, "layout", gin.H{"Title": "Panel de Usuario", "IsAdmin": false})
	})
	router.GET("/dashboard-admin", func(c *gin.Context) {
		c.HTML(http.StatusOK, "layout", gin.H{"Title": "Panel de Administración", "IsAdmin": true})
	})

	// Vistas de Usuario
	router.GET("/user-exercise", func(c *gin.Context) {
		c.HTML(http.StatusOK, "layout", gin.H{"Title": "Ejercicios", "IsAdmin": false})
	})
	router.GET("/user-routines", func(c *gin.Context) {
		c.HTML(http.StatusOK, "layout", gin.H{"Title": "Mis Rutinas", "IsAdmin": false})
	})
	router.GET("/user-progress", func(c *gin.Context) {
		c.HTML(http.StatusOK, "layout", gin.H{"Title": "Mi Progreso", "IsAdmin": false})
	})
	router.GET("/user-record", func(c *gin.Context) {
		c.HTML(http.StatusOK, "layout", gin.H{"Title": "Historial", "IsAdmin": false})
	})

	// Vistas de Perfil
	router.GET("/profile", func(c *gin.Context) {
		c.HTML(http.StatusOK, "layout", gin.H{"Title": "Mi Perfil", "IsAdmin": false})
	})

	// Vistas de Administración
	router.GET("/admin-users", func(c *gin.Context) {
		c.HTML(http.StatusOK, "layout", gin.H{"Title": "Gestión de Usuarios", "IsAdmin": true})
	})
	router.GET("/admin-system-logs", func(c *gin.Context) {
		c.HTML(http.StatusOK, "layout", gin.H{"Title": "Logs del Sistema", "IsAdmin": true})
	})

	// --- RUTAS DE ACCIÓN Y API (Uso de Handlers para evitar errores de compilación) ---

	// Autenticación pública
	router.POST("/register", userHandler.PostUser)
	router.POST("/login", authHandler.PostLogin)
	router.POST("/logout", authHandler.PostLogout)
	router.POST("/refresh", authHandler.PostRefresh)

	api := router.Group("/api")
	api.Use(middleware.AuthMiddleware())

	// Gestión de Usuarios API
	userRoutes := api.Group("/users")
	{
		userRoutes.GET("/:id", userHandler.GetUserByID)
		userRoutes.PUT("/:id", userHandler.PutUser)
		userRoutes.POST("/:id/password", userHandler.PasswordModify)
	}

	// Gestión de Ejercicios API
	exerciseRoutes := api.Group("/exercises")
	{
		exerciseRoutes.GET("/", exerciseHandler.GetExcercises)
		exerciseRoutes.GET("/filter", exerciseHandler.GetByFilters)
		exerciseRoutes.GET("/:id", exerciseHandler.GetExcerciseByID)

		adminExercise := exerciseRoutes.Group("/")
		adminExercise.Use(middleware.CheckAdmin())
		{
			adminExercise.POST("/", exerciseHandler.PostExcercise)
			adminExercise.PUT("/:id", exerciseHandler.PutExcercise)
			adminExercise.DELETE("/:id", exerciseHandler.DeleteExcercise)
		}
	}

	// Rutas de Rutinas API
	routineRoutes := api.Group("/routines")
	routineRoutes.Use(middleware.CheckUser())
	{
		routineRoutes.POST("/", routineHandler.PostRoutine)
		routineRoutes.GET("/", routineHandler.GetRoutines)
		routineRoutes.GET("/:id", routineHandler.GetRoutineByID)
		routineRoutes.PUT("/:id", routineHandler.PutRoutine)
		routineRoutes.DELETE("/:id", routineHandler.DeleteRoutine)
		routineRoutes.POST("/:id/exercises", routineHandler.AddExcerciseToRoutine)
		routineRoutes.PUT("/:id/exercises/:exercise_id", routineHandler.UpdateExerciseInRoutine)
		routineRoutes.DELETE("/exercises", routineHandler.RemoveExerciseFromRoutine)
	}

	// Rutas de Seguimiento API
	workoutRoutes := api.Group("/workouts")
	workoutRoutes.Use(middleware.CheckUser())
	{
		workoutRoutes.GET("/", workoutHandler.GetWorkouts)
		workoutRoutes.POST("/:id_routine", workoutHandler.PostWorkout)
		workoutRoutes.GET("/stats", workoutHandler.GetWorkoutStats)
		workoutRoutes.GET("/:id", workoutHandler.GetWorkoutByID)
		workoutRoutes.DELETE("/:id", workoutHandler.DeleteWorkout)
	}

	// Rutas de Administración API
	adminRoutes := api.Group("/admin")
	adminRoutes.Use(middleware.CheckAdmin())
	{
		adminRoutes.GET("/users", userHandler.GetUsers)
		adminRoutes.GET("/stats/users", adminHandler.GetLogs)
		adminRoutes.GET("/stats/exercises", adminHandler.GetGlobalStats)
	}

	// 5. Iniciar Servidor
	log.Println("Servidor escuchando en http://localhost:8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Error al iniciar el servidor Gin: %v", err)
	}
}
