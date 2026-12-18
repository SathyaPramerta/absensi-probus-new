package attendance

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/probus/absensi-probus-v2/pkg/middleware"
	"github.com/probus/absensi-probus-v2/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Dashboard(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserID)
	data, err := h.service.GetStaffDashboard(c.Request.Context(), userID)
	if err != nil {
		response.InternalError(c, "Gagal memuat dashboard presensi", nil)
		return
	}

	response.OK(c, "Dashboard presensi berhasil dimuat", data)
}

func (h *Handler) Store(c *gin.Context) {
	var input StoreInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "Format data presensi tidak valid.", err.Error())
		return
	}

	input.IPAddress = c.ClientIP()
	input.UserAgent = c.GetHeader("User-Agent")

	userID := c.GetUint(middleware.ContextUserID)
	res, err := h.service.StorePresensi(c.Request.Context(), userID, input)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			errData := any(nil)
			if valErr.Code != "" {
				errData = gin.H{"code": valErr.Code}
			}
			response.Error(c, http.StatusUnprocessableEntity, valErr.Message, errData)
			return
		}
		response.InternalError(c, "Gagal menyimpan presensi", nil)
		return
	}

	response.OK(c, res.Message, res)
}
