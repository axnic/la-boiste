Copie ici les skills d'Orca depuis l'hôte, avant de construire l'image :

```sh
mkdir -p orca-skills/orca-cli orca-skills/orca-computer-use orca-skills/orchestration
cp ~/.agents/skills/orca-cli/SKILL.md orca-skills/orca-cli/
cp ~/.agents/skills/orca-computer-use/SKILL.md orca-skills/orca-computer-use/
cp ~/.agents/skills/orchestration/SKILL.md orca-skills/orchestration/
```

Le dossier n'est pas versionné dans la surcharge : les skills appartiennent à Orca. Le nom `orca-skills` évite `skills/`, que
git ignore à la racine du dépôt de la-boiste.
