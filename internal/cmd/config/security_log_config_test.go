package config

import (
	"errors"
	"gopkg.in/yaml.v3"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
	"unibee/utility"
)

func captureConfigLogOutput(t *testing.T, call func()) string {
	t.Helper()
	file, err := os.CreateTemp(t.TempDir(), "config-log-*")
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	func() { os.Stdout = file; defer func() { os.Stdout = old }(); call() }()
	if _, err = file.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	content, err := io.ReadAll(file)
	_ = file.Close()
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestSecurityConfigLogDoesNotDumpOrMutateConfiguration(t *testing.T) {
	inst := GetConfigInstance()
	previous := *inst
	t.Cleanup(func() { *inst = previous })
	desired := Config{Env: "prod", Mode: "cloud"}
	secret := utility.GenerateSecureRandomAlphanumeric(32)
	desired.Server.JwtKey = secret
	desired.OAuth.TokenSecret = secret
	content, err := yaml.Marshal(desired)
	if err != nil {
		t.Fatal(err)
	}
	if err := yaml.Unmarshal(content, inst); err != nil {
		t.Fatal(err)
	}
	if inst.Env != desired.Env || inst.Mode != desired.Mode || inst.Server.JwtKey != secret || inst.OAuth.TokenSecret != secret {
		t.Fatal("YAML test configuration did not load")
	}
	before := *inst
	failure := errors.New("invalid configuration value: " + secret)
	originalError := failure.Error()
	output := captureConfigLogOutput(t, func() {
		printConfigStartupSummary()
		printNacosConfigLoadResult(nil)
		printNacosConfigLoadResult(failure)
	})
	if strings.Contains(output, secret) {
		t.Fatal("configuration secret logged")
	}
	for _, message := range []string{"Configuration loaded for env=prod mode=cloud", "Nacos configuration loaded", "Nacos configuration load failed"} {
		if !strings.Contains(output, message) {
			t.Fatal("configuration status missing")
		}
	}
	if !reflect.DeepEqual(*inst, before) || failure.Error() != originalError {
		t.Fatal("logging changed loaded configuration or error")
	}
}
