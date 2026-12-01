package main

import (
	"errors"
	"fmt"
	"io"

	"github.com/WilliamSampaio/cerne-cli/internal/workflowexec"
	"github.com/WilliamSampaio/cerne-cli/internal/workspace"
)

const workflowHelp = `Inicializa o workflow já declarado no manifesto do workspace.

Uso:
  cerne workflow setup
  cerne workflow setup --runtime <codex|claude>
  cerne workflow --help

Localização:
  Procura o workspace ancestral mais próximo por knowledge/cerne.json.

Comportamento:
  Executa somente o provider declarado e já instalado dentro de knowledge.
  Um layout pronto não é alterado. Um layout parcial é recusado.
  --runtime codex|claude prepara descoberta local para Spec Kit na raiz do
  workspace sem persistir agente no manifesto.

Saídas:
  Sucesso e ajuda usam stdout. Falhas usam stderr.
  Status 0: concluído, já pronto ou ajuda; 1: falha operacional; 2: uso inválido.

Efeitos:
  Registra tentativas em knowledge/runs. Não instala agentes externos, não troca
  o provider, não altera source e não autoriza rede, Git remoto ou credenciais.
  Para instalar a skill global, use cerne skill install <agent>.

Exemplo:
  cerne workflow setup
  cerne workflow setup --runtime claude
`

func runWorkflow(args []string, stdout, stderr io.Writer, messages localizer) int {
	if len(args) == 1 && args[0] == "--help" {
		fmt.Fprint(stdout, messages.text(messageWorkflowHelp))
		return 0
	}
	parsed, ok := parseWorkflowSetupArgs(args)
	if !ok {
		fmt.Fprint(stderr, messages.text("workflow.usage"))
		return 2
	}
	if parsed.RuntimeDeprecated {
		fmt.Fprint(stderr, messages.text("workflow.agent-deprecated", parsed.Runtime))
	}
	current, err := currentDirectory()
	if err != nil {
		fmt.Fprint(stderr, messages.text("common.cwd"))
		return 1
	}
	result, err := workspace.SetupWorkflowWithRuntime(current, workflowexec.Resolve, parsed.Runtime)
	if err != nil {
		var failure workspace.WorkflowFailure
		if errors.As(err, &failure) {
			renderFailure(stderr, messages, "workflow", failure.Code, failure.Cause, "", failure.Correction)
		} else {
			fmt.Fprint(stderr, messages.text("workflow.failure.default"))
		}
		return 1
	}
	if result.State == workspace.WorkflowPending {
		fmt.Fprint(stderr, messages.text("workflow.executor.missing", result.Executor, result.Provider))
		return 1
	}
	fmt.Fprint(stdout, messages.text("workflow.result", result.Provider, result.KnowledgePath))
	if result.State == workspace.WorkflowUnchanged {
		fmt.Fprint(stdout, messages.text("workflow.unchanged"))
	} else {
		fmt.Fprint(stdout, messages.text("workflow.completed"))
	}
	if result.Runtime != "" && result.Discovery == workspace.WorkflowDiscoveryReady {
		fmt.Fprint(stdout, messages.text("agent.discovery", result.Runtime))
	}
	return 0
}

type workflowSetupArguments struct {
	Runtime           string
	RuntimeDeprecated bool
}

func parseWorkflowSetupArgs(args []string) (workflowSetupArguments, bool) {
	if len(args) == 1 && args[0] == "setup" {
		return workflowSetupArguments{}, true
	}
	if len(args) == 3 && args[0] == "setup" && (args[2] == "codex" || args[2] == "claude") {
		switch args[1] {
		case "--runtime":
			return workflowSetupArguments{Runtime: args[2]}, true
		case "--agent":
			return workflowSetupArguments{Runtime: args[2], RuntimeDeprecated: true}, true
		}
	}
	return workflowSetupArguments{}, false
}

func workflowSetupCommand(runtime string) string {
	if runtime == "" {
		return "cerne workflow setup"
	}
	return "cerne workflow setup --runtime " + runtime
}

func workflowState(messages localizer, state workspace.WorkflowState) string {
	return messages.text(messageID("workflow.state." + string(state)))
}

func workflowCause(messages localizer, err error) string {
	var failure workspace.WorkflowFailure
	if errors.As(err, &failure) {
		return localizedFailureCause(messages, "workflow", failure.Code, failure.Cause)
	}
	return messages.text("failure.operational")
}
