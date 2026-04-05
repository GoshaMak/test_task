package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-GoshaMak/internal/command"
	"github.com/internships-backend/test-backend-GoshaMak/internal/common"
	"github.com/internships-backend/test-backend-GoshaMak/internal/dto"
	"github.com/internships-backend/test-backend-GoshaMak/internal/middleware"
	"github.com/internships-backend/test-backend-GoshaMak/internal/usecase"
	"github.com/samber/do/v2"
)

type BookingsHandler struct {
	uc *usecase.BookingsUsecase
}

func NewBookingsHandler(i do.Injector) (*BookingsHandler, error) {
	return &BookingsHandler{
		uc: do.MustInvoke[*usecase.BookingsUsecase](i),
	}, nil
}

func RegisterBookingsRoutes(i do.Injector, r *gin.Engine) {
	h := do.MustInvoke[*BookingsHandler](i)
	jwtKey := []byte(os.Getenv("JWT_KEY"))

	g := r.Group("/bookings", middleware.AuthMiddleware(jwtKey))
	{
		g.POST(
			"/create",
			middleware.RoleMiddleware(common.UserRole.String()),
			h.CreateBooking,
		)
		g.GET(
			"/list",
			middleware.RoleMiddleware(common.AdminRole.String()),
			h.ListBookings,
		)
		g.GET(
			"/my",
			middleware.RoleMiddleware(common.UserRole.String()),
			h.ListMyBookings,
		)
		g.POST(
			"/:bookingId/cancel",
			middleware.RoleMiddleware(common.UserRole.String()),
			h.CancelUserBooking,
		)
	}
}

// @Summary Создать бронь на слот (только user). Опционально — запросить ссылку на конференцию.
// @Description Доступно только роли user. Администратор не может создавать брони (403).
// @Description `userId` берётся из JWT-токена, а не из тела запроса.
// @Description Если временной слот находится в прошлом (start < now), возвращается 400 (INVALID_REQUEST).
// @Tags Bookings
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.CreateBookingRequest true "Данные для создания брони"
// @Success 201 {object} dto.CreateBookingResponse "Бронь создана"
// @Failure 400 "Неверный запрос"
// @Failure 401 "Не авторизован"
// @Failure 403 "Доступ запрещён (бронирование доступно только роли user)"
// @Failure 404 "Слот не найден"
// @Failure 409 "Слот уже занят"
// @Failure 500 "Внутренняя ошибка сервера"
// @Router /bookings/create [post]
func (h *BookingsHandler) CreateBooking(ctx *gin.Context) {
	userID, ok := ctx.Get("userID")
	if !ok {
		ctx.JSON(FormErrorResponse(
			http.StatusBadRequest,
			"bad request",
		))
		return
	}

	var req dto.CreateBookingRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(FormErrorResponse(
			http.StatusBadRequest,
			"bad request",
		))
		return
	}

	cmd, err := command.NewCreateBookingCommand(userID, &req)
	if err != nil {
		ctx.JSON(FormErrorResponse(
			http.StatusBadRequest,
			"bad request",
		))
		return
	}

	booking, err := h.uc.BookSlot(cmd)
	if err != nil {
		if errors.Is(err, usecase.ErrSlotNotFound) {
			ctx.JSON(FormErrorResponse(
				http.StatusNotFound,
				"slot not found",
			))
			return
		}
		if errors.Is(err, usecase.ErrBookingTimePassed) {
			ctx.JSON(FormErrorResponse(
				http.StatusBadRequest,
				"time passed",
			))
			return
		}
		if errors.Is(err, usecase.ErrSlotAlreadyBooked) {
			ctx.JSON(FormErrorResponse(
				http.StatusConflict,
				"slot booked",
			))
			return
		}
		ctx.JSON(FormErrorResponse(
			http.StatusInternalServerError,
			"internal error",
		))
		return
	}

	resp := dto.CreateBookingResponse{
		Booking: dto.BookingDTO{
			ID:             booking.ID,
			SlotID:         booking.SlotID,
			UserID:         booking.UserID,
			Status:         booking.Status.String(),
			ConferenceLink: booking.ConferenceLink,
			CreatedAt:      booking.CreatedAt.UTC(),
		},
	}

	ctx.JSON(http.StatusCreated, resp)
}

// @Summary Список всех броней с пагинацией (только admin)
// @Description Доступно только роли admin.
// @Description Поддерживает пагинацию через параметры `page` и `pageSize`.
// @Description Оба параметра опциональны; значения по умолчанию: `page=1`, `pageSize=20`.
// @Description Максимальное значение `pageSize` — 100.“
// @Tags Bookings
// @Security BearerAuth
// @Produce json
// @Param page query int false "Номер страницы (начиная с 1). По умолчанию 1." minimum(1) default(1)
// @Param pageSize query int false "Количество записей на странице. По умолчанию 20, максимум 100." minimum(1) maximum(100) default(20)
// @Success 200 {object} dto.ListBookingsResponse "Список всех броней"
// @Failure 400 "Неверный запрос (некорректные параметры пагинации)"
// @Failure 401 "Не авторизован"
// @Failure 403 "Доступ запрещён (только admin)"
// @Failure 500 "Внутренняя ошибка сервера"
// @Router /bookings/list [get]
func (h *BookingsHandler) ListBookings(ctx *gin.Context) {
	page := parseIntQueryParam(ctx, "page", 1, 1, 10000)
	if page == -1 {
		ctx.JSON(FormErrorResponse(
			http.StatusBadRequest,
			"invalid page",
		))
		return
	}

	pageSize := parseIntQueryParam(ctx, "pageSize", 20, 1, 100)
	if pageSize == -1 {
		ctx.JSON(FormErrorResponse(
			http.StatusBadRequest,
			"invalid pageSize",
		))
		return
	}

	cmd, err := command.NewListBookingsCommand(page, pageSize)
	if err != nil {
		ctx.JSON(FormErrorResponse(
			http.StatusBadRequest,
			"bad request",
		))
		return
	}

	bookings, total, err := h.uc.ListBookings(cmd)
	if err != nil {
		ctx.JSON(FormErrorResponse(
			http.StatusInternalServerError,
			"internal error",
		))
		return
	}

	bookingDTOs := make([]dto.BookingDTO, len(bookings))
	for i, booking := range bookings {
		bookingDTOs[i] = dto.BookingDTO{
			ID:             booking.ID,
			SlotID:         booking.SlotID,
			UserID:         booking.UserID,
			Status:         booking.Status.String(),
			ConferenceLink: booking.ConferenceLink,
			CreatedAt:      booking.CreatedAt.UTC(),
		}
	}

	resp := dto.ListBookingsResponse{
		Bookings: bookingDTOs,
		Pagination: dto.PaginationDTO{
			Page:     page,
			PageSize: pageSize,
			Total:    total,
		},
	}

	ctx.JSON(http.StatusOK, resp)
}

// @Summary Список броней текущего пользователя (только user)
// @Description Доступно только роли user.
// @Description Возвращает брони пользователя, чей `user_id` содержится в JWT-токене.
// @Description Возвращаются только брони на будущие слоты (start >= now); брони на уже прошедшие слоты в ответ не включаются.
// @Tags Bookings
// @Security BearerAuth
// @Produce json
// @Success 200 {object} dto.ListMyBookingsResponse "Список броней текущего пользователя"
// @Failure 401 "Не авторизован"
// @Failure 403 "Доступ запрещён (только user)"
// @Failure 500 "Внутренняя ошибка сервера"
// @Router /bookings/my [get]
func (h *BookingsHandler) ListMyBookings(ctx *gin.Context) {
	op := "bookings handler"
	userID, ok := ctx.Get("userID")
	if !ok {
		slog.Debug(op, "err", "no user id")
		ctx.JSON(FormErrorResponse(
			http.StatusUnauthorized,
			"user not authorized",
		))
		return
	}

	cmd, err := command.NewListUserBookingsCommand(userID)
	if err != nil {
		slog.Debug(op, "err", err, "desc", "can't create command")
		ctx.JSON(FormErrorResponse(
			http.StatusUnauthorized,
			"user not authorized",
		))
		return
	}

	bookings, err := h.uc.ListUserBookings(cmd)
	if err != nil {
		slog.Debug(op, "err", err, "desc", "can't list user bookings")
		ctx.JSON(FormErrorResponse(
			http.StatusInternalServerError,
			"internal error",
		))
		return
	}

	bookingDTOs := make([]dto.BookingDTO, len(bookings))
	for i, booking := range bookings {
		bookingDTOs[i] = dto.BookingDTO{
			ID:             booking.ID,
			SlotID:         booking.SlotID,
			UserID:         booking.UserID,
			Status:         booking.Status.String(),
			ConferenceLink: booking.ConferenceLink,
			CreatedAt:      booking.CreatedAt.UTC(),
		}
	}

	ctx.JSON(http.StatusOK, dto.ListMyBookingsResponse{
		Bookings: bookingDTOs,
	})
}

// @Summary Отменить бронь (только своя бронь, только user)
// @Description Доступно только роли user. Пользователь может отменить только свою бронь.
// @Description Операция **идемпотентна**: повторный вызов на уже отменённой брони не является// @Description        и возвращает 200 с актуальным состоянием брони (status: cancelled).
// @Description При попытке отменить чужую бронь — 403.
// @Description При отсутствии брони с указанным ID — 404.
// @Tags Bookings
// @Security BearerAuth
// @Produce json
// @Param bookingId path string true "Идентификатор брони" format(uuid)
// @Success 200 {object} dto.CancelBookingResponse "Бронь отменена (или уже была отменена ранее)"
// @Failure 401 "Не авторизован"
// @Failure 403 "Не своя бронь или роль не user"
// @Failure 404 "Бронь не найдена"
// @Failure 500 "Внутренняя ошибка сервера"
// @Router /bookings/{bookingId}/cancel [post]
func (h *BookingsHandler) CancelUserBooking(ctx *gin.Context) {
	userID, ok := ctx.Get("userID")
	if !ok {
		ctx.JSON(FormErrorResponse(
			http.StatusUnauthorized,
			"user not authorized",
		))
		return
	}

	bookingID, err := uuid.Parse(ctx.Param("bookingId"))
	if err != nil {
		ctx.JSON(FormErrorResponse(
			http.StatusNotFound,
			"booking not found",
		))
		return
	}

	cmd, err := command.NewCancelUserBookingCommand(userID, bookingID)
	if err != nil {
		ctx.JSON(FormErrorResponse(
			http.StatusUnauthorized,
			"user not authorized",
		))
		return
	}

	booking, err := h.uc.CancelUserBooking(cmd)
	if err != nil {
		if errors.Is(err, usecase.ErrBookingNotFound) ||
			errors.Is(err, usecase.ErrSlotNotFound) {
			ctx.JSON(FormErrorResponse(
				http.StatusNotFound,
				"not found",
			))
			return
		}
		if errors.Is(err, usecase.ErrBookingForbidden) {
			ctx.JSON(FormErrorResponse(
				http.StatusForbidden,
				"forbidden",
			))
			return
		}
		ctx.JSON(FormErrorResponse(
			http.StatusInternalServerError,
			"internal error",
		))
		return
	}

	bookingDTO := dto.BookingDTO{
		ID:             booking.ID,
		SlotID:         booking.SlotID,
		UserID:         booking.UserID,
		Status:         booking.Status.String(),
		ConferenceLink: booking.ConferenceLink,
		CreatedAt:      booking.CreatedAt.UTC(),
	}

	ctx.JSON(http.StatusOK, dto.CancelBookingResponse{
		Booking: bookingDTO,
	})
}

func parseIntQueryParam(
	ctx *gin.Context,
	paramName string,
	defaultValue,
	minValue,
	maxValue int,
) int {
	paramVal := ctx.Query(paramName)
	if paramVal == "" {
		return defaultValue
	}

	val, err := strconv.Atoi(paramVal)
	if err != nil {
		return -1
	}

	if val < minValue || val > maxValue {
		return -1
	}

	return val
}
