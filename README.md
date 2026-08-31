# soc-toolkit-go

> Boîte à outils SOC (détection, réponse, forensique) écrite en Go — projet
> d'apprentissage du langage, construit outil par outil, en conditions réelles
> d'un poste d'administrateur systèmes & réseaux orienté cybersécurité.

## Pourquoi Go ?

Go est le langage de l'infra et de la sécurité moderne (Docker, la majorité
des outils d'observabilité et de sécurité open source). L'apprendre en
construisant des outils SOC utiles au quotidien plutôt qu'avec des exercices
abstraits.

## Outils

| Outil | Statut | Description |
|---|---|---|
| [`logparser`](./cmd/logparser) | 🚧 En cours | Parseur de logs (Wazuh/GLPI) pour extraire les événements suspects |

*(cette table s'agrandit à mesure que les outils sont ajoutés)*

## Structure du dépôt

```
cmd/<outil>/     -> un binaire indépendant par outil
internal/        -> code partagé entre plusieurs outils
docs/<outil>/    -> captures d'écran, notes, README détaillé par outil
```

## Lancer un outil

```bash
go run ./cmd/logparser mon-fichier.log
```

## À propos

Projet mené par RANDRIAMBOLOLONA Mamindraibe Floret Josilde, Administrateur
Systèmes & Réseaux, dans le cadre du renforcement du SOC et de la montée en
compétence sur Go.
