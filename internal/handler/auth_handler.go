package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-GoshaMak/internal/command"
	"github.com/internships-backend/test-backend-GoshaMak/internal/common"
	"github.com/internships-backend/test-backend-GoshaMak/internal/dto"
	"github.com/internships-backend/test-backend-GoshaMak/internal/usecase"
	"github.com/samber/do/v2"
)

type AuthHandler struct {
	uc              *usecase.AuthUsecase
	jwtKey          []byte
	dummyUserToken  string
	dummyAdminToken string
}

func NewAuthHandler(i do.Injector) (*AuthHandler, error) {
	jwtKey := []byte(os.Getenv("JWT_KEY"))

	uc, err := do.Invoke[*usecase.AuthUsecase](i)
	if err != nil {
		slog.Debug("auth handler", "err", err)
		return nil, err
	}

	var dummyUserToken, dummyAdminToken string
	if err := presetUser(uc, &dummyUserToken, jwtKey, common.UserRole); err != nil {
		return nil, err
	}
	if err := presetUser(uc, &dummyAdminToken, jwtKey, common.AdminRole); err != nil {
		return nil, err
	}

	return &AuthHandler{
		uc:              uc,
		jwtKey:          jwtKey,
		dummyUserToken:  dummyUserToken,
		dummyAdminToken: dummyAdminToken,
	}, nil
}

func presetUser(
	uc *usecase.AuthUsecase,
	token *string,
	jwtKey []byte,
	role common.Role,
) error {
	uid := uuid.New()
	t, err := usecase.GenerateJWT(
		jwtKey,
		uid.String(),
		role.String(),
	)
	if err != nil {
		return err
	}
	*token = t

	cmd := command.RegisterDummyUserCommand{
		ID:       uid,
		Email:    role.String() + "@dummy.com",
		Password: "dummy" + role.String() + "pswd",
		Role:     role.String(),
	}
	_, err = uc.RegisterDummyUser(&cmd)
	if err != nil {
		return err
	}

	return nil
}

func RegisterAuthRoutes(i do.Injector, r *gin.Engine) {
	h := do.MustInvoke[*AuthHandler](i)
	{
		r.POST("/dummyLogin", h.DummyLogin)
		r.POST("/register", h.Register)
		r.POST("/login", h.Login)
	}
}

// @Summary Получить тестовый JWT по роли (ОБЯЗАТЕЛЬНО). Доступен без авторизации.
// @Description Выдаёт тестовый JWT для указанной роли (admin / user).
// @Description Для каждой роли возвращается **фиксированный UUID** пользователя:
// @Description один и тот же UUID для всех запросов с ролью admin и один и тот же UUID для роли user.
// @Description Это обеспечивает стабильность при тестировании сценариев, требующих проверки владельца брони.
// @Description JWT должен содержать как минимум `user_id` (UUID) и `role`.
// @Description Этот эндпоинт является **обязательным** и должен быть реализован в любом случае,
// @Description независимо от реализации `/register` и `/login`.
// @Description Принимает только допустимые значения роли: `admin` или `user`; иные значения — 400.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.DummyLoginRequest true "Роль"
// @Success 200 "Тестовый токен"
// @Failure 400 "Неверный запрос (недопустимое значение роли)"
// @Failure 500 "Внутренняя ошибка сервера"
// @Router /dummyLogin [post]
func (h *AuthHandler) DummyLogin(ctx *gin.Context) {
	var req dto.DummyLoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(FormErrorResponse(http.StatusBadRequest, "bad request"))
		return
	}

	role, err := common.NewRole(req.Role)
	if err != nil {
		ctx.JSON(FormErrorResponse(http.StatusBadRequest, "invalid role"))
		return
	}

	var token string
	switch role {
	case common.UserRole:
		token = h.dummyUserToken
	case common.AdminRole:
		token = h.dummyAdminToken
	}

	ctx.JSON(http.StatusOK, dto.DummyLoginResponse{
		Token: token,
	})
}

// @Summary Регистрация пользователя (ДОПОЛНИТЕЛЬНОЕ ЗАДАНИЕ — необязательно)
// @Description Создаёт нового пользователя и возвращает его данные.
// @Description Реализация этого эндпоинта является **дополнительным заданием**.
// @Description Для авторизации в рамках обязательной части используйте `/dummyLogin`.
// @Description Доступен без авторизации.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.RegisterUserRequest true "Данные для регистрации"
// @Success 201 {object} dto.RegisterUserResponse "Пользователь создан"
// @Failure 400 "Неверный запрос или email уже занят"
// @Failure 500 "Внутренняя ошибка сервера"
// @Router /register [post]
func (h *AuthHandler) Register(ctx *gin.Context) {
	var req dto.RegisterUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(FormErrorResponse(http.StatusBadRequest, "bad request"))
		return
	}

	cmd, err := command.NewRegisterCommand(&req)
	if err != nil {
		ctx.JSON(FormErrorResponse(http.StatusBadRequest, "bad request"))
		return
	}

	user, err := h.uc.RegisterUser(cmd)
	if err != nil {
		if errors.Is(err, usecase.ErrEmailAlreadyRegistered) {
			ctx.JSON(FormErrorResponse(
				http.StatusBadRequest,
				"email already registered",
			))
			return
		}
		ctx.JSON(FormErrorResponse(
			http.StatusInternalServerError,
			"internal error",
		))
		return
	}

	userDTO := dto.UserDTO{
		ID:        user.ID,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt.UTC(),
	}
	resp := dto.RegisterUserResponse{
		User: userDTO,
	}
	ctx.JSON(http.StatusCreated, resp)
}

// @Summary Авторизация по email и паролю (ДОПОЛНИТЕЛЬНОЕ ЗАДАНИЕ — необязательно)
// @Description Авторизует пользователя по email и паролю, возвращает JWT.
// @Description Реализация этого эндпоинта является **дополнительным заданием**.
// @Description Для авторизации в рамках обязательной части используйте `/dummyLogin`.
// @Description Доступен без авторизации.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Учетные данные пользователя"
// @Success 200 "Успешная авторизация"
// @Failure 401 "Неверные учётные данные"
// @Failure 500 "Внутренняя ошибка сервера"
// @Router /login [post]
func (h *AuthHandler) Login(ctx *gin.Context) {
	var req dto.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "bad request"})
		return
	}

	cmd, err := command.NewLoginCommand(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "bad request"})
		return
	}

	user, err := h.uc.Login(cmd)
	if err != nil {
		if errors.Is(err, usecase.ErrUserNotFound) ||
			errors.Is(err, usecase.ErrInvalidCredentials) {
			ctx.JSON(FormErrorResponse(
				http.StatusUnauthorized,
				"unauthorized",
			))
			return
		}
		ctx.JSON(FormErrorResponse(
			http.StatusInternalServerError,
			"internal error",
		))
		return
	}

	token, err := usecase.GenerateJWT(h.jwtKey, user.ID.String(), user.Role.String())
	if err != nil {
		ctx.JSON(FormErrorResponse(
			http.StatusInternalServerError,
			"internal error",
		))
		return
	}

	ctx.JSON(http.StatusOK, dto.LoginResponse{
		Token: token,
	})
}
