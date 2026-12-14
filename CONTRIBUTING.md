# Contribuer à la-boiste

## Certificat d'origine (DCO)

la-boiste utilise le [Developer Certificate of Origin](https://developercertificate.org/) : pas de CLA, mais chaque
commit porte une ligne `Signed-off-by` qui atteste que vous avez le droit de le proposer sous la licence MIT du projet.

```sh
git commit -s
```

Le `Signed-off-by` est un engagement **humain**. Il n'a de sens que si une personne a écrit le commit, ou l'a relu et le
garantit :

- un commit écrit sans IA : signé par son auteur ;
- un commit écrit ou aidé par une IA : signé seulement par la personne qui l'a relu, compris et en répond. Une IA ne
  signe jamais à votre place, et un commit généré puis envoyé sans relecture n'est pas accepté ;
- la contribution assistée par IA reste à déclarer avec un trailer `Assisted-by: <fournisseur>:<modèle>` dans le message du commit.

## Avant d'ouvrir une demande de fusion

```sh
mise install
mise run test     # go vet et tests unitaires
```

Les tests d'intégration (`mise run test:integration`) et le test de bout en bout (`tests/e2e/`) demandent Docker ;
`tests/e2e/README.md` explique comment cibler un seul scénario.

## Messages de commit

Les messages suivent le format [gitsym](https://github.com/axnic/gitsym) : `@[portée]: verbe à l'impératif, en anglais`
(par exemple `@[cli]: Reword the status messages`). Une portée parmi `cli`, `docs`, `images`, `tests`, `all`.

## Licence

En contribuant, vous acceptez que votre contribution soit publiée sous la [licence MIT](LICENSE).
