package configs

import (
	"os"
	"testing"

	"github.com/spf13/viper"
)

func TestEnvironmentConfigurationWithoutDotEnv(t *testing.T) {
	original, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(original); viper.Reset() })
	viper.Reset()
	t.Setenv("APP_PORT", "9123")
	_ = NewViperConfig() // A missing optional .env does not disable environment variables.
	if got := viper.GetString("APP_PORT"); got != "9123" {
		t.Fatalf("APP_PORT = %q", got)
	}
}
