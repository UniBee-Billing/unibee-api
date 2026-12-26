package config

import (
	"github.com/stretchr/testify/require"
	"os"
	"testing"
)

func TestSecurityAdminCredentialHasNoDefaultAndEnvWins(t *testing.T) {
	t.Setenv("SYSTEM_ADMIN_PASSWORD", "temporary")
	require.NoError(t, os.Unsetenv("SYSTEM_ADMIN_PASSWORD"))
	previous := GetConfigInstance().Server.SystemAdminPassword
	t.Cleanup(func() { GetConfigInstance().Server.SystemAdminPassword = previous })
	GetConfigInstance().Server.SystemAdminPassword = ""
	require.Empty(t, SystemAdminCredential())
	GetConfigInstance().Server.SystemAdminPassword = "yaml-secret"
	require.Equal(t, "yaml-secret", SystemAdminCredential())
	t.Setenv("SYSTEM_ADMIN_PASSWORD", "environment-secret")
	require.Equal(t, "environment-secret", SystemAdminCredential())
	t.Setenv("SYSTEM_ADMIN_PASSWORD", "")
	require.Empty(t, SystemAdminCredential())
}
