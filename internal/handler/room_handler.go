package handler

import (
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

type RoomHandler struct {
	uc *usecase.RoomUsecase
}

func NewRoomHandler(i do.Injector) (*RoomHandler, error) {
	return &RoomHandler{
		uc: do.MustInvoke[*usecase.RoomUsecase](i),
	}, nil
}

func RegisterRoomRoutes(i do.Injector, r *gin.Engine) {
	h := do.MustInvoke[*RoomHandler](i)
	jwtKey := []byte(os.Getenv("JWT_KEY"))

	g := r.Group("/rooms", middleware.AuthMiddleware(jwtKey))
	{
		g.GET(
			"/list",
			h.ListRooms,
		)
		g.POST(
			"/create",
			middleware.RoleMiddleware(common.AdminRole.String()),
			h.CreateRoom,
		)
	}
}

// @Summary Список переговорок (admin и user)
// @Tags Rooms
// @Security BearerAuth
// @Produce json
// @Success 200 {object} dto.ListRoomsResponse "Список переговорок"
// @Failure 401 "Не авторизован"
// @Failure 500 "Внутренняя ошибка сервера"
// @Router /rooms/list [get]
func (h *RoomHandler) ListRooms(ctx *gin.Context) {
	rooms, err := h.uc.ListAllRooms()
	if err != nil {
		ctx.JSON(FormErrorResponse(
			http.StatusInternalServerError,
			"internal error",
		))
		return
	}

	resp := dto.ListRoomsResponse{
		Rooms: make([]dto.RoomDTO, len(rooms)),
	}
	for i, room := range rooms {
		createdAt := room.CreatedAt.UTC()
		resp.Rooms[i] = dto.RoomDTO{
			ID:          room.ID,
			Name:        room.Name,
			Description: room.Description,
			Capacity:    room.Capacity,
			CreatedAt:   &createdAt,
		}
	}

	ctx.JSON(http.StatusOK, resp)
}

// @Summary Создать переговорку (только admin)
// @Tags Rooms
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.CreateRoomRequest true "Данные для создания переговорки"
// @Success 201 {object} dto.CreateRoomResponse "Переговорка создана"
// @Failure 400 "Неверный запрос"
// @Failure 401 "Не авторизован"
// @Failure 403 "Доступ запрещён (требуется роль admin)"
// @Failure 500 "Внутренняя ошибка сервера"
// @Router /rooms/create [post]
func (h *RoomHandler) CreateRoom(ctx *gin.Context) {
	var req dto.CreateRoomRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(FormErrorResponse(
			http.StatusBadRequest,
			"bad request",
		))
		return
	}

	cmd, err := command.NewCreateRoomCommand(&req)
	if err != nil {
		ctx.JSON(FormErrorResponse(
			http.StatusBadRequest,
			"bad request",
		))
		return
	}

	room, err := h.uc.CreateRoom(cmd)
	if err != nil {
		ctx.JSON(FormErrorResponse(
			http.StatusInternalServerError,
			"internal error",
		))
		return
	}

	createdAt := room.CreatedAt.UTC()
	roomDTO := dto.RoomDTO{
		ID:          room.ID,
		Name:        room.Name,
		Description: room.Description,
		Capacity:    room.Capacity,
		CreatedAt:   &createdAt,
	}

	ctx.JSON(http.StatusCreated, dto.CreateRoomResponse{
		Room: roomDTO,
	})
}
