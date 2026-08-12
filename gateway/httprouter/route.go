package httprouter

func (s *Server) SetRoutes() {

	api := s.router.Group("/api")
	v1 := api.Group("/v1")

	s.registerUserRoutes(v1)

}
