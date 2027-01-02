package handler

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/1995parham-teaching/fandogh/internal/http/jwt"
	"github.com/1995parham-teaching/fandogh/internal/http/request"
	"github.com/1995parham-teaching/fandogh/internal/http/response"
	"github.com/1995parham-teaching/fandogh/internal/model"
	"github.com/1995parham-teaching/fandogh/internal/store/user"
	"github.com/labstack/echo/v5"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

type User struct {
	Store  user.User
	Tracer trace.Tracer
	Logger *zap.Logger
	JWT    jwt.JWT
}

func (h User) Create(c *echo.Context) error {
	ctx, span := h.Tracer.Start(c.Request().Context(), "handler.user.create")
	defer span.End()

	var rq request.Register

	err := c.Bind(&rq)
	if err != nil {
		span.RecordError(err)

		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	err = rq.Validate()
	if err != nil {
		span.RecordError(err)

		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	u := model.User{
		Email:    rq.Email,
		Password: "",
		Name:     rq.Name,
		Admin:    false,
	}

	err = u.SetPassword(rq.Password)
	if err != nil {
		span.RecordError(err)

		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	err = h.Store.Set(ctx, &u)
	if err != nil {
		span.RecordError(err)

		if errors.Is(err, user.ErrEmailDuplicate) {
			return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("email %s already exists", u.Email))
		}

		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusCreated, u)
}

// Login checks given credentials and generate jwt token
// nolint: wrapcheck
func (h User) Login(c *echo.Context) error {
	ctx, span := h.Tracer.Start(c.Request().Context(), "handler.user.login")
	defer span.End()

	var rq request.Login

	err := c.Bind(&rq)
	if err != nil {
		span.RecordError(err)

		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	err = rq.Validate()
	if err != nil {
		span.RecordError(err)

		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	u, err := h.Store.Get(ctx, rq.Email)
	if err != nil {
		span.RecordError(err)

		if errors.Is(err, user.ErrEmailNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("email %s does not exist", rq.Email))
		}

		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	err = u.CheckPassword(rq.Password)
	if err != nil {
		span.RecordError(err)

		return echo.NewHTTPError(http.StatusUnauthorized, "incorrect password")
	}

	var res response.Login

	res.User = u

	t, err := h.JWT.NewAccessToken(u)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	res.AccessToken = t

	return c.JSON(http.StatusOK, res)
}

// Register registers the routes of User handler on given group.
func (h User) Register(g *echo.Group) {
	g.POST("/register", h.Create)
	g.POST("/login", h.Login)
}
