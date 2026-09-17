# POC — Architecture hexagonale avec Go

Même projet que [la version Symfony](../poc-hexa-symfony) et [la version Quarkus](../poc-hexa-quarkus)
(elles-mêmes portées depuis une [version Laravel](https://github.com/xPiston/poc-hexa-laravel)), mais
côté Go. L'intérêt de l'exercice : le domaine et les use cases (`internal/domain` et
`internal/application`) portent exactement les mêmes règles métier que les trois autres versions —
machine à états, disponibilité, liste d'attente, pénalité d'annulation — traduites en Go idiomatique,
sans qu'aucune ligne n'emprunte a un framework. Seuls les adapters diffèrent : `database/sql` + pgx à
la place de Doctrine/Hibernate, des handlers `net/http` (stdlib, routage par pattern) et des commandes
Cobra côté adapters entrants, et une composition root en Go pur (pas de conteneur DI : Go n'en a pas
besoin) pour brancher les ports sur leurs implémentations.

Autrement dit, le métier ne sait pas quel langage ni quel framework l'entoure : c'est le but de
l'architecture hexagonale, et le fait de le faire tourner à l'identique sous quatre piles techniques
(Laravel, Symfony, Quarkus, Go) le montre bien.

## Stack

Go 1.27, `database/sql` + [pgx](https://github.com/jackc/pgx), PostgreSQL, stdlib `net/http` (routage
par pattern, Go ≥ 1.22), [Cobra](https://github.com/spf13/cobra) pour la CLI, React + Vite + Tailwind
(même frontend que les autres versions), `testing` + [testify](https://github.com/stretchr/testify) +
[testcontainers-go](https://github.com/testcontainers/testcontainers-go), Docker.

## Lancer

```bash
docker compose up --build
```

- API : http://localhost:8091
- Front : http://localhost:5176
- Mails (Mailpit) : http://localhost:8028

Comptes de démo (mot de passe `password`) : `alice@booking.test`, `bob@booking.test`,
`carol@booking.test`.

Les ports sont décalés par rapport aux versions Laravel/Symfony/Quarkus pour pouvoir lancer plusieurs
implémentations en même temps. Ils se règlent dans `docker-compose.yml`.

Pas d'`entrypoint.sh` ni d'image de base avec un shell : l'image finale (`docker/bookingd/Dockerfile`)
est construite sur `scratch` (binaire Go statique, `CGO_ENABLED=0`) et les migrations + le seed de démo
tournent automatiquement au démarrage (voir `internal/infrastructure/config.Load`). Le conteneur
`scheduler` réutilise le même binaire avec `booking:expire-pending --every=5m` : pas besoin d'un
`while true; do ...; sleep` shell externe, une simple boucle Go (`time.Ticker`) suffit.

## Développement local (sans Docker)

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

- `internal/domain/booking` et `internal/application/booking` — domaine pur et use cases, adapters en
  mémoire, aucune base ni serveur démarré ;
- `internal/infrastructure/persistence/postgres` — repository PostgreSQL sur une vraie base
  (conteneur jetable, un par exécution de la suite) ;
- `internal/ui/http` — contrat de l'API REST de bout en bout (`httptest.Server` + client HTTP standard).

## Organisation

```
cmd/bookingd/          point d'entree unique (serveur HTTP ou commande CLI selon les arguments)
internal/
  domain/booking/      metier pur (repris des versions Laravel/Symfony/Quarkus)
  application/booking/ use cases (repris des versions Laravel/Symfony/Quarkus)
  infrastructure/      adapters sortants (postgres, notify, clock, security) + composition root
  ui/                  adapters entrants (handlers HTTP, commandes Cobra)
migrations/            schema SQL embarque (embed.FS)
```

Le seul fichier qui relie les ports (interfaces du domaine) à leurs implémentations est
`internal/infrastructure/config/container.go` — l'équivalent du `config/services.yaml` côté Symfony /
`CompositionRoot.java` côté Quarkus. Ici encore plus radicalement qu'ailleurs : le domaine, les use
cases et les services de domaine sont de simples types Go, assemblés par de simples appels de
constructeur — Go n'a pas de conteneur d'injection de dépendances, et n'en a pas besoin.

Deux adapters entrants exposent les mêmes use cases : l'API HTTP (`internal/ui/http`) et la CLI Cobra
(`internal/ui/cli`), toutes deux servies par le même binaire (`cmd/bookingd`) — sans argument il
démarre le serveur HTTP, avec un argument (`booking:create`, `booking:expire-pending`) il exécute la
commande puis quitte (sauf `--every`, qui boucle), exactement comme le même exécutable PHP sert
`php-fpm` et le scheduler dans le docker-compose Symfony, ou le même jar sert les deux rôles côté
Quarkus.
