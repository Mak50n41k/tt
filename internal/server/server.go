package server

import (
	"net/http"

	baseuc "github.com/MaksimTP/test/internal/base-uc"
	"github.com/MaksimTP/test/internal/deps"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Server struct {
	App *gin.Engine

	cfg *Config

	deps *deps.Deps

	baseUC *baseuc.UseCase
}

type Config struct {
	ExposeMetrics bool
}

func New(cfg *Config, deps *deps.Deps) *Server {
	s := &Server{
		App: gin.Default(),

		cfg: cfg,

		deps: deps,

		baseUC: baseuc.New(deps),
	}

	api := s.App.Group("/api")

	api.GET("/healthz", s.healthzHandler)
	v1 := api.Group("/v1")
	v1.POST("/numbers", s.CreateNumber)

	s.App.GET("/api", func(c *gin.Context) { c.Redirect(http.StatusSeeOther, "api/swagger/index.html") })
	s.App.GET("api/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return s
}

func (s *Server) healthzHandler(c *gin.Context) {
	c.JSON(http.StatusOK, "ok")
}

type okResponse struct {
	Response string `json:"response"`
}

func (s *Server) ResponseOK(c *gin.Context) {
	c.JSON(http.StatusOK, okResponse{
		Response: "ok",
	})
}

func (s *Server) InternalServerError(c *gin.Context, err error) {

	c.JSON(http.StatusConflict, gin.H{"error": err})
}

type badRequestResponse struct {
	Error string `json:"error"`
}

func (s *Server) BadRequest(c *gin.Context, err error) {
	c.JSON(http.StatusBadRequest, badRequestResponse{Error: err.Error()})
}
