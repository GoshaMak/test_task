package handler

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/internships-backend/test-backend-GoshaMak/internal/command"
	"github.com/internships-backend/test-backend-GoshaMak/internal/dto"
	"github.com/internships-backend/test-backend-GoshaMak/internal/middleware"
	"github.com/internships-backend/test-backend-GoshaMak/internal/usecase"
	"github.com/samber/do/v2"
)

type SlotHandler struct {
	uc *usecase.SlotUsecase
}

func NewSlotHandler(i do.Injector) (*SlotHandler, error) {
	return &SlotHandler{
		uc: do.MustInvoke[*usecase.SlotUsecase](i),
	}, nil
}

func RegisterSlotRoutes(i do.Injector, r *gin.Engine) {
	h := do.MustInvoke[*SlotHandler](i)
	jwtKey := []byte(os.Getenv("JWT_KEY"))

	r.GET(
		"/rooms/:roomId/slots/list",
		middleware.AuthMiddleware(jwtKey),
		h.ListAvailableSlots,
	)
}

// @Summary Список доступных для бронирования слотов по переговорке и дате (admin и user). Наиболее нагруженный эндпоинт.
// @Description Возвращает слоты, не занятые активной бронью, для указанной переговорки на указанную дату.
// @Description Все даты и время передаются и возвращаются в UTC.
// @Description Параметр `date` является обязательным; при его отсутствии возвращается 400.
// @Description Если у переговорки нет расписания — возвращается пустой список (переговорка считается всегда недоступной).
// @Tags Slots
// @Security BearerAuth
// @Produce json
// @Param roomId path string true "Идентификатор переговорки" format(uuid)
// @Param date query string true "Дата в формате ISO 8601 (например: 2024-06-10). Обязательный параметр; при отсутствии — 400." format(date)
// @Success 200 {object} dto.ListSlotsResponse "Список доступных слотов (не занятых активной бронью). Пустой список, если у переговорки нет расписания или на эту дату нет слотов."
// @Failure 400 "Неверный запрос (отсутствует или некорректен параметр date)"
// @Failure 401 "Не авторизован"
// @Failure 404 "Переговорка не найдена"
// @Failure 500 "Внутренняя ошибка сервера"
// @Router /rooms/{roomId}/slots/list [get]
func (h *SlotHandler) ListAvailableSlots(ctx *gin.Context) {
	roomID := ctx.Param("roomId")
	date := ctx.Query("date")

	cmd, err := command.NewListAvailableSlotsCommand(roomID, date)
	if err != nil {
		slog.Debug("list slots", "err", err)
		ctx.JSON(FormErrorResponse(
			http.StatusBadRequest,
			"bad request",
		))
		return
	}

	slots, err := h.uc.ListSlots(cmd)
	if err != nil {
		switch err {
		case usecase.ErrRoomNotFound:
			ctx.JSON(FormErrorResponse(
				http.StatusNotFound,
				"room not found",
			))
			return
		default:
			ctx.JSON(FormErrorResponse(
				http.StatusInternalServerError,
				"internal error",
			))
			return
		}
	}

	resp := dto.ListSlotsResponse{
		Slots: make([]dto.SlotDTO, len(slots)),
	}
	for i, slot := range slots {
		resp.Slots[i] = dto.SlotDTO{
			ID:     slot.ID,
			RoomID: slot.RoomID,
			Start:  slot.Start.UTC(),
			End:    slot.End.UTC(),
		}
	}

	ctx.JSON(http.StatusOK, resp)
}
