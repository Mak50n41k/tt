package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type createNumberRequest struct {
	Number int `json:"number"`
}

// @Summary Create Number
// @Tags number
// @Accept json
// @Produce json
// @Param data body createNumberRequest true "request"
// @Success 200 {array} int "response"
// @Router /api/v1/numbers [post]
func (s *Server) CreateNumber(c *gin.Context) {
	var req createNumberRequest

	if err := c.BindJSON(&req); err != nil {
		s.BadRequest(c, err)
		return
	}

	resp, err := s.baseUC.GetAll(req.Number)
	if err != nil {
		s.InternalServerError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}
