package response

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	customErr "warehouse-worker-api/internal/domain/errors"
)

type Detail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func ParseUUID(c *gin.Context, param string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(param))
	if err != nil {
		c.JSON(http.StatusBadRequest, Err("INVALID_ID", param+" must be UUID"))
		return uuid.Nil, false
	}
	return id, true
}

func BindJSON(c *gin.Context, req any) bool {
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusBadRequest, Err("INVALID_REQUEST", err.Error()))
		return false
	}
	return true
}

type Body struct {
	Error Detail `json:"error"`
}

func Err(code, message string) Body {
	return Body{Error: Detail{Code: code, Message: message}}
}

func HandleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, customErr.ErrNotFound):
		c.JSON(http.StatusNotFound, Err("NOT_FOUND", "resource not found"))
	case errors.Is(err, customErr.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, Err("INVALID_REQUEST", err.Error()))
	case errors.Is(err, customErr.ErrForbidden):
		c.JSON(http.StatusForbidden, Err("FORBIDDEN", "not enough permissions"))
	case errors.Is(err, customErr.ErrWorkerHasReferences):
		c.JSON(http.StatusConflict, Err("WORKER_HAS_REFERENCES", "worker has shifts or operations"))
	default:
		c.JSON(http.StatusInternalServerError, Err("INTERNAL_ERROR", "internal server error"))
	}
}
