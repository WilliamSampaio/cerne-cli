package main

import (
	"errors"
	"fmt"
	"io"

	"github.com/WilliamSampaio/cerne-cli/internal/skillinstall"
)

const skillHelp = `Instala skills oficiais do Cerne no perfil do agente.

Uso:
  cerne skill install <codex|claude|gemini>
  cerne skill install <codex|claude|gemini> <cerne-context|cerne-product-discovery|cerne-git-workflow>
  cerne skill install --help
  cerne skill --help

Autorização:
  Este comando é a autorização explícita para modificar somente o perfil do
  usuário atual do agente informado. init, restore e workflow setup não
  instalam skills por implicação.

Pacote:
  Usa o pacote oficial cerne-skills incorporado ao binário, sem rede. O
  manifesto, a skill solicitada, o adaptador do agente e o schema
  cerne.context.v1 são validados antes de alterar o destino.

Destinos:
  codex:  ~/.codex/skills/cerne-context
  claude: ~/.claude/skills/cerne-context
  codex:  ~/.codex/skills/cerne-product-discovery
  claude: ~/.claude/skills/cerne-product-discovery
  codex:  ~/.codex/skills/cerne-git-workflow
  claude: ~/.claude/skills/cerne-git-workflow
  gemini: ~/.gemini/skills/cerne-git-workflow

Saídas:
  Sucesso e ajuda usam stdout. Falhas usam stderr.
  Status 0: instalada, já instalada ou atualizada; 1: falha operacional;
  2: uso inválido.

Efeitos:
  Cria auditoria privada em ~/.cerne/audit. Recusa destino desconhecido,
  symlinks e pacote incompatível; reinstalação da mesma versão é no-op.

Exemplos:
  cerne skill install codex
  cerne skill install claude cerne-product-discovery
  cerne skill install gemini cerne-git-workflow
`

func runSkill(args []string, stdout, stderr io.Writer, messages localizer) int {
	if len(args) == 1 && args[0] == "--help" || len(args) == 2 && args[0] == "install" && args[1] == "--help" {
		fmt.Fprint(stdout, messages.text(messageSkillHelp))
		return 0
	}
	if (len(args) != 2 && len(args) != 3) || args[0] != "install" || !skillinstall.SupportedRuntime(args[1]) {
		fmt.Fprint(stderr, messages.text("skill.usage"))
		return 2
	}
	skill := skillinstall.SkillName
	if len(args) == 3 {
		skill = args[2]
	}
	if len(args) == 3 && !skillinstall.SupportsSkill(args[1], skill) {
		fmt.Fprint(stderr, messages.text("skill.usage"))
		return 2
	}
	skills := []string{skill}
	if len(args) == 2 {
		skills = skillinstall.SupportedSkills(args[1])
	}
	for _, skill := range skills {
		result, err := skillinstall.Install(args[1], skillinstall.Options{Skill: skill})
		if err != nil {
			var failure skillinstall.Failure
			if errors.As(err, &failure) {
				id := messageID("skill.failure." + failure.Code)
				if _, ok := messages.find(id); !ok {
					id = "skill.failure.default"
				}
				fmt.Fprint(stderr, messages.text(id))
			} else {
				fmt.Fprint(stderr, messages.text("skill.failure.default"))
			}
			return 1
		}
		switch result.Outcome {
		case "already":
			fmt.Fprint(stdout, messages.text("skill.already", result.Skill))
		case "upgraded":
			fmt.Fprint(stdout, messages.text("skill.upgraded", result.Skill))
		default:
			fmt.Fprint(stdout, messages.text("skill.installed", result.Skill))
		}
		fmt.Fprint(stdout, messages.text("skill.result", result.Runtime, result.Version, result.Destination))
	}
	return 0
}
