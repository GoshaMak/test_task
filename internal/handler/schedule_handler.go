package handler

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/internships-backend/test-backend-GoshaMak/internal/command"
	"github.com/internships-backend/test-backend-GoshaMak/internal/common"
	"github.com/internships-backend/test-backend-GoshaMak/internal/dto"
	"github.com/internships-backend/test-backend-GoshaMak/internal/middleware"
	"github.com/internships-backend/test-backend-GoshaMak/internal/usecase"
	"github.com/samber/do/v2"
)

type ScheduleHandler struct {
	uc *usecase.ScheduleUsecase
}

func NewScheduleHandler(i do.Injector) (*ScheduleHandler, error) {
	return &ScheduleHandler{
		uc: do.MustInvoke[*usecase.ScheduleUsecase](i),
	}, nil
}

func RegisterScheduleRoutes(i do.Injector, r *gin.Engine) {
	h := do.MustInvoke[*ScheduleHandler](i)
	jwtKey := []byte(os.Getenv("JWT_KEY"))

	r.POST("/rooms/:roomId/schedule/create",
		middleware.AuthMiddleware(jwtKey),
		middleware.RoleMiddleware(common.AdminRole.String()),
		h.CreateSchedule,
	)
}

// @Summary Создать расписание переговорки (только admin, только один раз). Длительность слота 30 мин. После создания расписание изменить нельзя.
// @Description Доступно только роли admin.
// @Description Расписание можно создать только один раз для каждой переговорки.
// @Description Поле `daysOfWeek` должно содержать значения от 1 до 7 (1=Пн, 7=Вс).
// @Description При передаче значений вне этого диапазона возвращается 400.
// @Tags Schedules
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param roomId path string true "Идентификатор переговорки" format(uuid)
// @Param request body dto.ScheduleDTO true "Данные расписания"
// @Success 201 {object} dto.CreateScheduleResponse "Расписание сохранено"
// @Failure 400 "Неверный запрос (в т.ч. недопустимые значения daysOfWeek)"
// @Failure 401 "Не авторизован"
// @Failure 403 "Доступ запрещён (требуется роль admin)"
// @Failure 404 "Переговорка не найдена"
// @Failure 409 "Расписание для переговорки уже создано, изменение не допускается"
// @Failure 500 "Внутренняя ошибка сервера"
// @Router /rooms/{roomId}/schedule/create [post]
func (h *ScheduleHandler) CreateSchedule(ctx *gin.Context) {
	op := "handler.CreateSchedule"
	var req dto.ScheduleDTO
	if err := ctx.ShouldBindJSON(&req); err != nil {
		slog.Debug(op, "err", err)
		ctx.JSON(FormErrorResponse(
			http.StatusBadRequest,
			"bad request",
		))
		return
	}
	roomID := ctx.Param("roomId")

	cmd, err := command.NewCreateScheduleCommand(roomID, &req)
	if err != nil {
		slog.Debug(op, "err", err)
		ctx.JSON(FormErrorResponse(
			http.StatusBadRequest,
			"bad request",
		))
		return
	}

	if err := h.uc.CreateSchedule(cmd); err != nil {
		slog.Debug(op, "err", err)
		switch err {
		case usecase.ErrRoomNotFound:
			ctx.JSON(FormErrorResponse(
				http.StatusNotFound,
				"room not found",
			))
			return
		case usecase.ErrScheduleAlreadyExists:
			ctx.JSON(FormErrorResponse(
				http.StatusConflict,
				"schedule already exists",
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

	resp := dto.CreateScheduleResponse{
		Schedule: req,
	}

	ctx.JSON(http.StatusCreated, resp)
}
