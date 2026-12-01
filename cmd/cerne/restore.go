package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/WilliamSampaio/cerne-cli/internal/gitexec"
	"github.com/WilliamSampaio/cerne-cli/internal/workflowexec"
	"github.com/WilliamSampaio/cerne-cli/internal/workspace"
)

const restoreHelp = `Restaura um workspace Cerne a partir de um repositório knowledge.

Uso:
  cerne restore <origem-knowledge> --clone <origem-source>
  cerne restore <origem-knowledge> --source <caminho-local>
  cerne restore --help

Comportamento:
  Knowledge é sempre clonado. --clone também clona source; --source vincula a
  raiz de um working tree Git local sem copiá-lo nem alterá-lo. O nome e o
  caminho portátil do source são lidos de knowledge/cerne.json.

Segurança:
  O destino deve estar ausente e nunca é substituído. A restauração usa staging
  privado, valida repositórios independentes e não executa setup de workflow.
  Cada tentativa válida cria um registro redigido em ~/.cerne/audit antes do Git.

Saídas:
  Sucesso e ajuda usam stdout. Falhas usam stderr.
  Status 0: sucesso ou ajuda; 1: falha operacional; 2: uso ou origem inválida.

Efeitos:
  Não faz push, merge, fetch adicional, instalação, deploy ou execução de
  provider. Autenticação e redirects seguem a configuração externa do Git.

Exemplos:
  cerne restore git@host:org/knowledge.git --clone git@host:org/source.git
  cerne restore ../knowledge.git --source ../source-existente
`

type restoreArguments struct {
	KnowledgeOrigin string
	SourceMode      workspace.SourceMode
	SourceValue     string
}

func parseRestoreArgs(args []string) (restoreArguments, bool) {
	if len(args) != 3 || strings.HasPrefix(args[0], "--") || args[0] == "" || args[2] == "" || strings.HasPrefix(args[2], "--") {
		return restoreArguments{}, false
	}
	parsed := restoreArguments{KnowledgeOrigin: args[0], SourceValue: args[2]}
	switch args[1] {
	case "--clone":
		parsed.SourceMode = workspace.SourceClone
	case "--source":
		parsed.SourceMode = workspace.SourceLocal
	default:
		return restoreArguments{}, false
	}
	return parsed, true
}

func runRestore(args []string, stdout, stderr io.Writer, messages localizer) int {
	if len(args) == 1 && args[0] == "--help" {
		fmt.Fprint(stdout, messages.text(messageRestoreHelp))
		return 0
	}
	parsed, ok := parseRestoreArgs(args)
	if !ok {
		fmt.Fprint(stderr, messages.text("restore.invalid-argument"), messages.text("restore.usage"))
		return 2
	}
	current, err := currentDirectory()
	if err != nil {
		fmt.Fprint(stderr, messages.text("common.cwd"))
		return 1
	}
	knowledgeOrigin, err := gitexec.ClassifyCloneOrigin(current, parsed.KnowledgeOrigin)
	if err != nil {
		return restoreUsageError(stderr, messages, "restore.invalid-knowledge-origin")
	}
	sourceInput := parsed.SourceValue
	if parsed.SourceMode == workspace.SourceClone {
		sourceOrigin, err := gitexec.ClassifyCloneOrigin(current, parsed.SourceValue)
		if err != nil {
			return restoreUsageError(stderr, messages, "restore.invalid-source-origin")
		}
		sourceInput = sourceOrigin.Location
	}
	clone, err := gitexec.FindClone()
	if err != nil {
		fmt.Fprint(stderr, messages.text("common.git"))
		return 1
	}
	inspect, err := gitexec.FindLinkInspector()
	if err != nil {
		fmt.Fprint(stderr, messages.text("common.git"))
		return 1
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprint(stderr, messages.text("common.home"))
		return 1
	}
	result, err := workspace.Restore(current, home, workspace.RestoreRequest{
		KnowledgeOrigin: knowledgeOrigin.Location, SourceMode: parsed.SourceMode, SourceInput: sourceInput,
	}, adaptLink(inspect), clone, workflowexec.Resolve)
	if err != nil {
		var failure workspace.RestoreFailure
		if errors.As(err, &failure) {
			renderFailure(stderr, messages, "restore", failure.Code, failure.Cause, "", failure.Correction)
		} else {
			fmt.Fprint(stderr, messages.text("restore.failure.default"))
		}
		return 1
	}
	fmt.Fprint(stdout, messages.text("restore.result", result.Name, result.KnowledgePath))
	if result.SourceMode == workspace.SourceClone {
		fmt.Fprint(stdout, messages.text("restore.source.cloned", result.SourcePath))
	} else {
		fmt.Fprint(stdout, messages.text("restore.source.linked", result.SourcePath))
		if result.ManifestChanged {
			fmt.Fprint(stdout, messages.text("restore.manifest.changed"))
		}
	}
	return 0
}

func restoreUsageError(stderr io.Writer, messages localizer, cause messageID) int {
	fmt.Fprint(stderr, messages.text(cause), messages.text("restore.usage"))
	return 2
}
