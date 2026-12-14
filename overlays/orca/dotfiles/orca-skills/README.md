Copie ici les skills d'Orca depuis l'hôte, avant de construire l'image :

```sh
mkdir -p orca-skills/orca-cli orca-skills/orca-computer-use orca-skills/orchestration orca-skills/orca-chat-visuals orca-skills/orca-per-workspace-env orca-skills/orca-plugin-authoring orca-skills/orca-linear orca-skills/orca-jira
cp ~/.agents/skills/orca-cli/SKILL.md orca-skills/orca-cli/
cp ~/.agents/skills/orca-computer-use/SKILL.md orca-skills/orca-computer-use/
cp ~/.agents/skills/orchestration/SKILL.md orca-skills/orchestration/
cp ~/.agents/skills/orca-chat-visuals/SKILL.md orca-skills/orca-chat-visuals/
cp ~/.agents/skills/orca-per-workspace-env/SKILL.md orca-skills/orca-per-workspace-env/
cp ~/.agents/skills/orca-plugin-authoring/SKILL.md orca-skills/orca-plugin-authoring/
cp ~/.agents/skills/orca-linear/SKILL.md orca-skills/orca-linear/
cp ~/.agents/skills/orca-jira/SKILL.md orca-skills/orca-jira/
```

Le dossier n'est pas versionné dans la surcharge : les skills appartiennent à Orca. Le nom `orca-skills` évite `skills/`, que
git ignore à la racine du dépôt de la-boiste.
