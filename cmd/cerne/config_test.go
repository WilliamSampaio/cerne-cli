package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIConfigLanguage(t *testing.T) {
	binary := buildCLI(t)
	home := t.TempDir()
	environment := skillHomeEnvironment(home)

	status, stdout, stderr := executeCLI(t, binary, t.TempDir(), environment, "config", "set", "language", "en")
	if status != 0 || stdout != "Saved language: en\n" || stderr != "" {
		t.Fatalf("set: status=%d stdout=%q stderr=%q", status, stdout, stderr)
	}
	if got := readTestFile(t, filepath.Join(home, ".cerne", "config.json")); got != "{\n  \"language\": \"en\"\n}\n" {
		t.Fatalf("config = %q", got)
	}

	status, stdout, stderr = executeCLI(t, binary, t.TempDir(), environment, "config", "get", "language")
	if status != 0 || stdout != "Saved language: en\n" || stderr != "" {
		t.Fatalf("get: status=%d stdout=%q stderr=%q", status, stdout, stderr)
	}
	status, stdout, stderr = executeCLI(t, binary, t.TempDir(), environment, "--help")
	if status != 0 || !strings.HasPrefix(stdout, "Cerne manages workspaces") || stderr != "" {
		t.Fatalf("english help: status=%d stdout=%q stderr=%q", status, stdout, stderr)
	}

	status, stdout, stderr = executeCLI(t, binary, t.TempDir(), environment, "config", "unset", "language")
	if status != 0 || stdout != "Language preference removed.\n" || stderr != "" {
		t.Fatalf("unset: status=%d stdout=%q stderr=%q", status, stdout, stderr)
	}
	status, stdout, stderr = executeCLI(t, binary, t.TempDir(), environment, "config", "get", "language")
	if status != 0 || stdout != "Language is not set. Current default: en\n" || stderr != "" {
		t.Fatalf("get unset: status=%d stdout=%q stderr=%q", status, stdout, stderr)
	}
}

func TestCLILanguagePrecedenceDoesNotChangePreference(t *testing.T) {
	binary := buildCLI(t)
	home := t.TempDir()
	environment := skillHomeEnvironment(home)
	status, _, stderr := executeCLI(t, binary, t.TempDir(), environment, "config", "set", "language", "pt-BR")
	if status != 0 || stderr != "" {
		t.Fatalf("set: status=%d stderr=%q", status, stderr)
	}

	englishEnvironment := replaceEnvironment(environment, "CERNE_LANG", "en")
	status, stdout, stderr := executeCLI(t, binary, t.TempDir(), englishEnvironment, "--help")
	if status != 0 || !strings.HasPrefix(stdout, "Cerne manages workspaces") || stderr != "" {
		t.Fatalf("environment: status=%d stdout=%q stderr=%q", status, stdout, stderr)
	}
	status, stdout, stderr = executeCLI(t, binary, t.TempDir(), englishEnvironment, "--lang", "pt-BR", "--help")
	if status != 0 || !strings.HasPrefix(stdout, "Cerne administra workspaces") || stderr != "" {
		t.Fatalf("flag: status=%d stdout=%q stderr=%q", status, stdout, stderr)
	}
	status, stdout, stderr = executeCLI(t, binary, t.TempDir(), environment, "config", "get", "language")
	if status != 0 || stdout != "Idioma salvo: pt-BR\n" || stderr != "" {
		t.Fatalf("saved: status=%d stdout=%q stderr=%q", status, stdout, stderr)
	}
}

func TestCLIRejectsInvalidLanguageWithoutChangingConfig(t *testing.T) {
	binary := buildCLI(t)
	home := t.TempDir()
	environment := skillHomeEnvironment(home)
	status, stdout, stderr := executeCLI(t, binary, t.TempDir(), environment, "config", "set", "language", "es")
	if status != 2 || stdout != "" || stderr != "error: invalid language: \"es\"\ncorrection: use en or pt-BR\n" {
		t.Fatalf("set: status=%d stdout=%q stderr=%q", status, stdout, stderr)
	}
	if _, err := os.Stat(filepath.Join(home, ".cerne")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("uso inválido criou configuração: %v", err)
	}
	status, stdout, stderr = executeCLI(t, binary, t.TempDir(), environment, "--lang", "es", "--help")
	if status != 2 || stdout != "" || stderr != "error: invalid language: \"es\"\ncorrection: use en or pt-BR\n" {
		t.Fatalf("flag: status=%d stdout=%q stderr=%q", status, stdout, stderr)
	}
}
