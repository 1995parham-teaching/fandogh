package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/1995parham-teaching/fandogh/internal/http/handler"
	"github.com/1995parham-teaching/fandogh/internal/http/jwt"
	"github.com/1995parham-teaching/fandogh/internal/http/request"
	"github.com/1995parham-teaching/fandogh/internal/model"
	store "github.com/1995parham-teaching/fandogh/internal/store/user"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/suite"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
	"go.uber.org/fx"
	"go.uber.org/fx/fxtest"
	"go.uber.org/zap"
)

const (
	parhamName  = "Parham Alvani"
	parhamEmail = "parham.alvani@gmail.com"
	elaheEmail  = "elahe.dstn@gmail.com"
)

type UserSuite struct {
	suite.Suite

	store  store.User
	engine *echo.Echo
}

func (suite *UserSuite) SetupSuite() {
	var (
		engine    *echo.Echo
		userStore store.User
	)

	app := fxtest.New(
		suite.T(),
		fx.Provide(zap.NewNop),
		fx.Provide(func() trace.Tracer {
			return noop.NewTracerProvider().Tracer("")
		}),
		fx.Provide(func() jwt.Config {
			return jwt.Config{
				AccessTokenSecret: "secret",
			}
		}),
		fx.Provide(jwt.Provide),
		fx.Provide(
			fx.Annotate(
				store.NewMemoryUser,
				fx.As(new(store.User)),
			),
		),
		fx.Provide(func(
			userStore store.User,
			logger *zap.Logger,
			tracer trace.Tracer,
			jwtHandler jwt.JWT,
		) *echo.Echo {
			e := echo.New()
			handler.User{
				Store:  userStore,
				Logger: logger,
				Tracer: tracer,
				JWT:    jwtHandler,
			}.Register(e.Group(""))

			return e
		}),
		fx.Populate(&engine, &userStore),
	)
	defer app.RequireStart().RequireStop()

	suite.engine = engine
	suite.store = userStore
}

func (suite *UserSuite) TestBadRequest() {
	require := suite.Require()

	// because there is no content-type header, request is categorized as a bad request.
	b, err := json.Marshal(request.Register{
		Name:     parhamName,
		Password: "123456",
		Email:    parhamEmail,
	})
	require.NoError(err)

	{
		w := httptest.NewRecorder()
		req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "/register", bytes.NewReader(b))

		suite.engine.ServeHTTP(w, req)
		require.Equal(http.StatusBadRequest, w.Code)
	}
	{
		w := httptest.NewRecorder()
		req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "/login", bytes.NewReader(b))

		suite.engine.ServeHTTP(w, req)
		require.Equal(http.StatusBadRequest, w.Code)
	}
}

func (suite *UserSuite) TestRegister() {
	require := suite.Require()

	cases := []struct {
		name     string
		code     int
		register request.Register
	}{
		{
			name: "Successful",
			code: http.StatusCreated,
			register: request.Register{
				Name:     parhamName,
				Email:    parhamEmail,
				Password: "123456",
			},
		}, {
			name: "Duplicate Key",
			code: http.StatusBadRequest,
			register: request.Register{
				Name:     parhamName,
				Email:    parhamEmail,
				Password: "123456",
			},
		}, {
			name: "Invalid URL",
			code: http.StatusBadRequest,
			register: request.Register{
				Name:     parhamName,
				Email:    "parham.alvani@gmail",
				Password: "123456",
			},
		},
	}

	for _, c := range cases {
		suite.Run(c.name, func() {
			b, err := json.Marshal(c.register)
			require.NoError(err)

			w := httptest.NewRecorder()
			req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "/register", bytes.NewReader(b))
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

			suite.engine.ServeHTTP(w, req)
			require.Equal(c.code, w.Code)

			if c.code == http.StatusCreated {
				u, err := suite.store.Get(context.Background(), c.register.Email)
				require.NoError(err)
				require.NoError(u.CheckPassword(c.register.Password))
			}
		})
	}
}

func (suite *UserSuite) TestLogin() {
	require := suite.Require()

	u := model.User{
		Name:     "Elahe Dastan",
		Email:    elaheEmail,
		Password: "",
		Admin:    false,
	}
	require.NoError(u.SetPassword("123456"))
	require.NoError(suite.store.Set(context.Background(), &u))

	cases := []struct {
		name  string
		code  int
		login request.Login
	}{
		{
			name: "Successful",
			code: http.StatusOK,
			login: request.Login{
				Email:    elaheEmail,
				Password: "123456",
			},
		}, {
			name: "Incorrect Password",
			code: http.StatusUnauthorized,
			login: request.Login{
				Email:    elaheEmail,
				Password: "1234567",
			},
		}, {
			name: "No Email",
			code: http.StatusNotFound,
			login: request.Login{
				Email:    "noone@gmail.com",
				Password: "123456",
			},
		}, {
			name: "Inavlid Email",
			code: http.StatusBadRequest,
			login: request.Login{
				Email:    "@gmail.com",
				Password: "123456",
			},
		},
	}

	for _, c := range cases {
		suite.Run(c.name, func() {
			b, err := json.Marshal(c.login)
			require.NoError(err)

			w := httptest.NewRecorder()
			req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "/login", bytes.NewReader(b))
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

			suite.engine.ServeHTTP(w, req)
			require.Equal(c.code, w.Code)
		})
	}
}

func TestURLSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(UserSuite))
}
