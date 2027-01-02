package model_test

import (
	"strings"
	"testing"

	"github.com/1995parham-teaching/fandogh/internal/model"
	"github.com/stretchr/testify/require"
)

func TestPassword(t *testing.T) {
	t.Parallel()

	var u model.User

	require.NoError(t, u.SetPassword("123456"))
	require.NotContains(t, u.Password, "123456")
	require.NoError(t, u.CheckPassword("123456"))
	require.ErrorIs(t, u.CheckPassword("1234567"), model.ErrIncorrectPassword)
}

func TestPasswordTooLong(t *testing.T) {
	t.Parallel()

	var u model.User

	require.Error(t, u.SetPassword(strings.Repeat("a", 73)))
	require.Empty(t, u.Password)
}

func TestPlainTextPasswordIsRefused(t *testing.T) {
	t.Parallel()

	u := model.User{Email: "ada@example.com", Name: "Ada", Password: "123456", Admin: false}

	require.Error(t, u.CheckPassword("123456"))
}
