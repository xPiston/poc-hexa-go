<div align="center">

# POC — Architecture hexagonale avec Go

*Le même domaine métier, en Go idiomatique, assemblé sans conteneur d'injection*

![Go](https://img.shields.io/badge/Go-1.27-00add8?style=flat-square&logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-4169e1?style=flat-square&logo=postgresql&logoColor=white)
![React](https://img.shields.io/badge/React-18-61dafb?style=flat-square&logo=react&logoColor=black)
![Image](https://img.shields.io/badge/image-scratch-2496ed?style=flat-square&logo=docker&logoColor=white)

[Pourquoi ce POC](#pourquoi-ce-poc) • [Stack](#stack) • [Lancer la démo](#lancer-la-démo) • [Tests](#tests) • [Organisation](#organisation)

</div>

Même projet que [la version Symfony](https://github.com/xPiston/poc-hexa-symfony) et
[la version Quarkus](https://github.com/xPiston/poc-hexa-quarkus) (elles-mêmes portées depuis une
[version Laravel](https://github.com/xPiston/poc-hexa-laravel)), mais côté Go. L'intérêt de
l'exercice : le domaine et les use cases (`internal/domain` et `internal/application`) portent
exactement les mêmes règles métier que les trois autres versions — machine à états, disponibilité,
liste d'attente, pénalité d'annulation — traduites en Go idiomatique, sans qu'aucune ligne n'emprunte
à un framework. Seuls les adapters diffèrent : `database/sql` + pgx à la place de
Doctrine/Hibernate, des handlers `net/http` (stdlib, routage par pattern) et des commandes Cobra
côté adapters entrants, et une composition root en Go pur pour brancher les ports sur leurs
implémentations.

## Pourquoi ce POC

**Le métier ne sait ni quel langage ni quel framework l'entoure.** C'est le but de l'architecture
hexagonale, et le fait de le faire tourner à l'identique sous quatre piles techniques (Laravel,
Symfony, Quarkus, Go) le montre bien. Ici le cœur va plus loin qu'ailleurs : `internal/domain` et
`internal/application` n'importent aucun paquet tiers, et le domaine génère même ses UUID v4 avec
`crypto/rand`.

**Une composition root sans conteneur.** Le domaine, les use cases et les services de domaine sont
de simples types Go, assemblés par de simples appels de constructeur dans
`internal/infrastructure/config/container.go`. Go n'a pas de conteneur d'injection de dépendances,
et n'en a pas besoin : c'est la version la plus dépouillée du même branchement que
`config/services.yaml` côté Symfony.

**Un seul binaire, deux adapters entrants.** Sans argument, `cmd/bookingd` démarre le serveur HTTP ;
avec un argument (`booking:create`, `booking:expire-pending`), il exécute la commande puis quitte.
Exactement comme le même exécutable PHP sert `php-fpm` et le scheduler dans le docker-compose
Symfony.

> [!TIP]
> Le test qui résume le POC : le domaine et les use cases se testent sans base et sans serveur. Le
> binaire, lui, tient dans une image `scratch` — pas de runtime à embarquer, pas de shell, et donc
> pas d'`entrypoint.sh`.

## Stack

| Composant | Version / choix |
| --- | --- |
| Langage | Go 1.27 |
| Framework | aucun : stdlib `net/http` (routage par pattern, Go ≥ 1.22) |
| Base | PostgreSQL via `database/sql` + [pgx](https://github.com/jackc/pgx) |
| Console | [Cobra](https://github.com/spf13/cobra) |
| Front | React 18 + Vite + Tailwind (même frontend que les autres versions) |
| Tests | `testing` + [testify](https://github.com/stretchr/testify) + [testcontainers-go](https://github.com/testcontainers/testcontainers-go) |
| Image | `scratch` (binaire statique, `CGO_ENABLED=0`) |
| Déploiement | Docker Compose |

## Lancer la démo

```bash
docker compose up --build
```

| Service | URL |
| --- | --- |
| API | http://localhost:8091 |
| Front | http://localhost:5176 |
| Mails (Mailpit) | http://localhost:8028 |

Comptes de démo (mot de passe `password`) : `alice@booking.test`, `bob@booking.test`,
`carol@booking.test`.

Pas d'`entrypoint.sh` ni d'image de base avec un shell : l'image finale
(`docker/bookingd/Dockerfile`) est construite sur `scratch` et les migrations + le seed de démo
tournent automatiquement au démarrage (voir `internal/infrastructure/config.Load`). Le conteneur
`scheduler` réutilise le même binaire avec `booking:expire-pending --every=5m` : pas besoin d'un
`while true; do ...; sleep` shell externe, une simple boucle Go (`time.Ticker`) suffit.

> [!TIP]
> Les ports sont décalés par rapport aux versions Laravel/Symfony/Quarkus pour pouvoir lancer
> plusieurs implémentations en même temps. Ils se règlent dans `docker-compose.yml`.

### Ce qu'il faut regarder dans la démo

1. Connectez-vous avec Alice et ouvrez le planning de la **Salle Everest** : demain, de 11 h à 12 h,
   est occupé.
2. Cliquez dessus. La ressource est complète, donc l'application propose la **liste d'attente** au
   lieu d'afficher une erreur.
3. Bob est déjà en liste d'attente sur ce créneau (c'est le jeu de données de démonstration).
4. Annulez la réservation d'Alice de 11 h : elle est à moins de 24 h, donc **annulée avec pénalité**,
   et Bob est **promu et notifié** dans la même opération. Le mail est visible dans Mailpit.

## Développement local

```bash
go run ./cmd/bookingd
```

Nécessite un PostgreSQL accessible via `DB_URL` (défaut :
`postgres://app:secret@localhost:5432/app?sslmode=disable`).

## Tests

```bash
go test ./...
```

Une seule commande fait tourner les trois niveaux (Testcontainers provisionne PostgreSQL pour les
tests d'intégration/API, Docker doit juste être disponible) :

| Niveau | Où | Ce qu'il touche |
| --- | --- | --- |
| Domaine et use cases | `internal/domain/booking`, `internal/application/booking` | Rien : adapters en mémoire, aucune base ni serveur démarré. |
| Intégration | `internal/infrastructure/persistence/postgres` | Une vraie base (conteneur jetable, un par exécution de la suite). |
| API | `internal/ui/http` | Le contrat REST de bout en bout (`httptest.Server` + client HTTP standard). |

## Organisation

```text
cmd/bookingd/          point d'entree unique (serveur HTTP ou commande CLI selon les arguments)
internal/
  domain/booking/      metier pur (repris des versions Laravel/Symfony/Quarkus)
  application/booking/ use cases (repris des versions Laravel/Symfony/Quarkus)
  infrastructure/      adapters sortants (postgres, notify, clock, security) + composition root
  ui/                  adapters entrants (handlers HTTP, commandes Cobra)
migrations/            schema SQL embarque (embed.FS)
frontend/              la MEME SPA React que les autres versions
```

Le seul fichier qui relie les ports (interfaces du domaine) à leurs implémentations est
`internal/infrastructure/config/container.go` — l'équivalent du `config/services.yaml` côté
Symfony / `CompositionRoot.java` côté Quarkus.

Deux adapters entrants exposent les mêmes use cases : l'API HTTP (`internal/ui/http`) et la CLI
Cobra (`internal/ui/cli`), toutes deux servies par le même binaire — avec `--every`, la commande
boucle au lieu de rendre la main.

## Les autres versions

Le même projet, porté sur d'autres piles techniques. Le domaine et les use cases sont les mêmes
partout ; seuls les adapters changent.

| Version | Dépôt |
| --- | --- |
| Laravel | [poc-hexa-laravel](https://github.com/xPiston/poc-hexa-laravel) |
| Symfony | [poc-hexa-symfony](https://github.com/xPiston/poc-hexa-symfony) |
| Quarkus | [poc-hexa-quarkus](https://github.com/xPiston/poc-hexa-quarkus) |
| AdonisJS | [poc-hexa-adonis](https://github.com/xPiston/poc-hexa-adonis) |
| Laravel for Rust | [poc-hexa-laravel-rust](https://github.com/xPiston/poc-hexa-laravel-rust) |
