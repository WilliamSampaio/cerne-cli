package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSkillInstallCommand(t *testing.T) {
	binary := buildCLI(t)

	t.Run("help", func(t *testing.T) {
		status, stdout, stderr := executeCLI(t, binary, t.TempDir(), nil, "skill", "--help")
		if status != 0 || stderr != "" || !strings.Contains(stdout, "cerne skill install <codex|claude|gemini>") ||
			!strings.Contains(stdout, "cerne skill install <codex|claude|gemini> <cerne-context|cerne-product-discovery|cerne-git-workflow>") {
			t.Fatalf("help: status=%d stdout=%q stderr=%q", status, stdout, stderr)
		}
		status, stdout, stderr = executeCLI(t, binary, t.TempDir(), nil, "skill", "install", "--help")
		if status != 0 || stderr != "" || !strings.Contains(stdout, "cerne skill install <codex|claude|gemini>") ||
			!strings.Contains(stdout, "cerne skill install <codex|claude|gemini> <cerne-context|cerne-product-discovery|cerne-git-workflow>") {
			t.Fatalf("install help: status=%d stdout=%q stderr=%q", status, stdout, stderr)
		}
	})

	t.Run("default installs all supported skills", func(t *testing.T) {
		for _, agent := range []string{"codex", "claude", "gemini"} {
			home := t.TempDir()
			status, stdout, stderr := executeCLI(t, binary, t.TempDir(), skillHomeEnvironment(home), "skill", "install", agent)
			if status != 0 || stderr != "" || !strings.Contains(stdout, "Agent: "+agent+"\n") || !strings.Contains(stdout, "Version: 0.5.0\n") {
				t.Fatalf("%s: status=%d stdout=%q stderr=%q", agent, status, stdout, stderr)
			}
			root := map[string]string{"codex": ".codex", "claude": ".claude", "gemini": ".gemini"}[agent]
			want := []string{"cerne-git-workflow"}
			if agent != "gemini" {
				want = append([]string{"cerne-context", "cerne-product-discovery"}, want...)
			}
			for _, skill := range want {
				target := filepath.Join(home, root, "skills", skill)
				if !strings.Contains(stdout, "Installed skill: "+skill+"\n") || !strings.Contains(stdout, "Destination: "+target+"\n") {
					t.Fatalf("%s/%s não apareceu no output: %q", agent, skill, stdout)
				}
				if !strings.Contains(readTestFile(t, filepath.Join(target, "SKILL.md")), "name: "+skill) {
					t.Fatalf("%s/%s skill não instalada", agent, skill)
				}
			}
		}
	})

	t.Run("named product discovery skill", func(t *testing.T) {
		for _, agent := range []string{"codex", "claude"} {
			home := t.TempDir()
			status, stdout, stderr := executeCLI(t, binary, t.TempDir(), skillHomeEnvironment(home), "skill", "install", agent, "cerne-product-discovery")
			target := filepath.Join(home, map[string]string{"codex": ".codex", "claude": ".claude"}[agent], "skills", "cerne-product-discovery")
			if status != 0 || stderr != "" || !strings.Contains(stdout, "Installed skill: cerne-product-discovery\n") ||
				!strings.Contains(stdout, "Agent: "+agent+"\n") || !strings.Contains(stdout, "Destination: "+target+"\n") {
				t.Fatalf("%s: status=%d stdout=%q stderr=%q", agent, status, stdout, stderr)
			}
			if !strings.Contains(readTestFile(t, filepath.Join(target, "SKILL.md")), "name: cerne-product-discovery") {
				t.Fatalf("%s product discovery skill not installed", agent)
			}
		}
	})

	t.Run("named git workflow skill", func(t *testing.T) {
		for _, agent := range []string{"codex", "claude", "gemini"} {
			home := t.TempDir()
			status, stdout, stderr := executeCLI(t, binary, t.TempDir(), skillHomeEnvironment(home), "skill", "install", agent, "cerne-git-workflow")
			target := filepath.Join(home, map[string]string{
				"codex":  ".codex",
				"claude": ".claude",
				"gemini": ".gemini",
			}[agent], "skills", "cerne-git-workflow")
			if status != 0 || stderr != "" || !strings.Contains(stdout, "Installed skill: cerne-git-workflow\n") ||
				!strings.Contains(stdout, "Agent: "+agent+"\n") || !strings.Contains(stdout, "Destination: "+target+"\n") {
				t.Fatalf("%s: status=%d stdout=%q stderr=%q", agent, status, stdout, stderr)
			}
			if !strings.Contains(readTestFile(t, filepath.Join(target, "SKILL.md")), "name: cerne-git-workflow") {
				t.Fatalf("%s git workflow skill não instalada", agent)
			}
		}
	})

	t.Run("invalid usage", func(t *testing.T) {
		for _, args := range [][]string{
			{"skill", "install"},
			{"skill", "install", "generic"},
			{"skill", "install", "Codex"},
			{"skill", "install", "codex", "extra"},
			{"skill", "install", "gemini", "cerne-context"},
			{"skill", "install", "gemini", "cerne-product-discovery"},
			{"skill", "install", "codex", "Cerne-Git-Workflow"},
		} {
			home := t.TempDir()
			status, stdout, stderr := executeCLI(t, binary, t.TempDir(), skillHomeEnvironment(home), args...)
			if status != 2 || stdout != "" || stderr != "error: invalid argument\nusage: cerne skill install <codex|claude|gemini> [cerne-context|cerne-product-discovery|cerne-git-workflow]\n" {
				t.Fatalf("%v: status=%d stdout=%q stderr=%q", args, status, stdout, stderr)
			}
			if _, err := os.Stat(filepath.Join(home, ".cerne", "audit")); !os.IsNotExist(err) {
				t.Fatalf("%v criou audit em uso inválido: %v", args, err)
			}
		}
	})
}

func TestWorkspaceCommandsDoNotInstallGlobalSkills(t *testing.T) {
	binary := buildCLI(t)

	t.Run("init and workflow setup", func(t *testing.T) {
		parent, home := t.TempDir(), t.TempDir()
		tools := buildWorkflowTools(t, "speckit", false)
		env := skillHomeEnvironment(home)
		env = replaceEnvironment(env, "PATH", tools)
		status, stdout, stderr := executeCLI(t, binary, parent, env, "init", "app", "--workflow", "speckit", "--runtime", "codex")
		if status != 0 || stderr != "" || !strings.Contains(stdout, "Discovery: ready") {
			t.Fatalf("init: status=%d stdout=%q stderr=%q", status, stdout, stderr)
		}
		assertNoGlobalSkills(t, home)

		status, stdout, stderr = executeCLI(t, binary, filepath.Join(parent, "app"), env, "workflow", "setup", "--runtime", "claude")
		if status != 0 || stderr != "" || !strings.Contains(stdout, "Discovery: ready") {
			t.Fatalf("workflow setup: status=%d stdout=%q stderr=%q", status, stdout, stderr)
		}
		assertNoGlobalSkills(t, home)
	})

	t.Run("restore", func(t *testing.T) {
		parent, home := t.TempDir(), t.TempDir()
		knowledge := createRestoreGitRepository(t, map[string]string{
			"cerne.json":       `{"name":"example","source":"../source"}`,
			"product/.gitkeep": "", "specs/.gitkeep": "", "decisions/.gitkeep": "",
			"policies/.gitkeep": "", "runs/.gitkeep": "",
		})
		source := createRestoreGitRepository(t, map[string]string{"README.md": "source\n"})
		status, stdout, stderr := executeCLI(t, binary, parent, skillHomeEnvironment(home), "restore", knowledge, "--source", source)
		if status != 0 || stderr != "" || !strings.Contains(stdout, "Linked source:") {
			t.Fatalf("restore: status=%d stdout=%q stderr=%q", status, stdout, stderr)
		}
		assertNoGlobalSkills(t, home)
	})
}
