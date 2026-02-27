package api

// setupRoutes contains all routes with handlers
func (s *Server) setupRoutes() {
	router := s.router
	// router.Use(middleware.Recover())

	router.Group("/api/v1/")
	router.GET("/", s.hello)
	router.GET("/users/list", s.listUsers)
}
