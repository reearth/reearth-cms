package app

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setenv(t *testing.T, key, value string) {
	t.Helper()
	t.Setenv(key, value) // restores the variable after the test
	if value == "" {
		require.NoError(t, os.Unsetenv(key))
	}
}

func TestReadConfig_AccountsMode(t *testing.T) {
	tests := []struct {
		name       string
		mock       string
		accountAPI string
		wantMock   bool
		wantErr    error
	}{
		{name: "unset reads the accounts database", wantMock: false},
		{name: "accounts API without the mock", accountAPI: "true", wantMock: false},
		{name: "mock", mock: "true", wantMock: true},
		{name: "mock and the accounts API", mock: "true", accountAPI: "true", wantMock: true, wantErr: ErrAccountsMockWithAccountAPI},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// These tests set environment variables, so they can't run in parallel.

			setenv(t, "REEARTH_CMS_ACCOUNTS_MOCK", tt.mock)
			setenv(t, "REEARTH_CMS_ACCOUNT_API_ENABLED", tt.accountAPI)

			conf, err := ReadConfig(false)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.wantMock, conf.Accounts_Mock)
		})
	}
}
