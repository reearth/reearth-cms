package app

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const accountAPIEnabledEnv = "REEARTH_CMS_ACCOUNT_API_ENABLED"

func TestReadConfig_AccountsModeIsRequired(t *testing.T) {
	// t.Setenv restores the variable after the test; unset it for this one.
	t.Setenv(accountAPIEnabledEnv, "")
	require.NoError(t, os.Unsetenv(accountAPIEnabledEnv))

	_, err := ReadConfig(false)

	assert.ErrorContains(t, err, accountAPIEnabledEnv)
}

func TestReadConfig_AccountsMode(t *testing.T) {
	tests := []struct {
		value string
		want  bool
	}{
		{value: "true", want: true},
		{value: "false", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			t.Setenv(accountAPIEnabledEnv, tt.value)

			conf, err := ReadConfig(false)

			require.NoError(t, err)
			assert.Equal(t, tt.want, conf.Account_Api.Enabled)
		})
	}
}
