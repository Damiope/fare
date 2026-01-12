package config

import (
	"os"
	"reflect"
	"testing"
	"time"
)

/*
Helper functions
*/

func setEnv(t *testing.T, key, value string) {
	t.Helper()
	if err := os.Setenv(key, value); err != nil {
		t.Fatalf("failed to set env %s: %v", key, err)
	}
}

func unsetEnv(t *testing.T, key string) {
	t.Helper()
	if err := os.Unsetenv(key); err != nil {
		t.Fatalf("failed to unset env %s: %v", key, err)
	}
}

/*
GetEnv
*/

func TestGetEnv(t *testing.T) {
	key := "TEST_STRING_ENV"
	defer unsetEnv(t, key)

	setEnv(t, key, "value")

	result := GetEnv(key, "default")

	if result != "value" {
		t.Errorf("expected value, got %s", result)
	}
}

func TestGetEnv_Default(t *testing.T) {
	result := GetEnv("NON_EXISTENT_ENV", "default")

	if result != "default" {
		t.Errorf("expected default, got %s", result)
	}
}

/*
GetEnvInt
*/

func TestGetEnvInt(t *testing.T) {
	key := "TEST_INT_ENV"
	defer unsetEnv(t, key)

	setEnv(t, key, "42")

	result := GetEnvInt(key, 10)

	if result != 42 {
		t.Errorf("expected 42, got %d", result)
	}
}

func TestGetEnvInt_Invalid(t *testing.T) {
	key := "TEST_INT_INVALID"
	defer unsetEnv(t, key)

	setEnv(t, key, "abc")

	result := GetEnvInt(key, 10)

	if result != 10 {
		t.Errorf("expected default 10, got %d", result)
	}
}

/*
GetEnvBool
*/

func TestGetEnvBool(t *testing.T) {
	key := "TEST_BOOL_ENV"
	defer unsetEnv(t, key)

	setEnv(t, key, "true")

	result := GetEnvBool(key, false)

	if result != true {
		t.Errorf("expected true, got %v", result)
	}
}

func TestGetEnvBool_Default(t *testing.T) {
	result := GetEnvBool("NON_EXISTENT_BOOL", true)

	if result != true {
		t.Errorf("expected default true, got %v", result)
	}
}

/*
GetEnvDuration
*/

func TestGetEnvDuration(t *testing.T) {
	key := "TEST_DURATION_ENV"
	defer unsetEnv(t, key)

	setEnv(t, key, "5s")

	result := GetEnvDuration(key, time.Second)

	if result != 5*time.Second {
		t.Errorf("expected 5s, got %v", result)
	}
}

func TestGetEnvDuration_Invalid(t *testing.T) {
	key := "TEST_DURATION_INVALID"
	defer unsetEnv(t, key)

	setEnv(t, key, "invalid")

	result := GetEnvDuration(key, time.Second)

	if result != time.Second {
		t.Errorf("expected default, got %v", result)
	}
}

/*
GetEnvSlice
*/

func TestGetEnvSlice(t *testing.T) {
	key := "TEST_SLICE_ENV"
	defer unsetEnv(t, key)

	setEnv(t, key, "a,b,c")

	result := GetEnvSlice(key, []string{}, ",")

	expected := []string{"a", "b", "c"}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

/*
GetEnvMap
*/

func TestGetEnvMap(t *testing.T) {
	key := "TEST_MAP_ENV"
	defer unsetEnv(t, key)

	setEnv(t, key, "a=1,b=2")

	result := GetEnvMap(key, nil, ",", "=")

	expected := map[string]string{
		"a": "1",
		"b": "2",
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

/*
ValidateEnv
*/

func TestValidateEnv_Success(t *testing.T) {
	key := "REQUIRED_ENV"
	defer unsetEnv(t, key)

	setEnv(t, key, "present")

	err := ValidateEnv([]string{key})

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestValidateEnv_Failure(t *testing.T) {
	err := ValidateEnv([]string{"MISSING_ENV"})

	if err == nil {
		t.Errorf("expected error, got nil")
	}
}

/*
Environment detection
*/

func TestEnvironmentSettings(t *testing.T) {
	key := "APP_ENV"
	defer unsetEnv(t, key)

	setEnv(t, key, "production")

	settings := GetEnvironmentSettings()

	if !settings.IsProduction {
		t.Errorf("expected production environment")
	}
}
