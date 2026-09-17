# Image du meme coeur hexagonal + adapters Go. Pendant Go du
# docker/quarkus/Dockerfile et du docker/php/Dockerfile : pas d'entrypoint.sh
# ici non plus, les migrations et le seed de demo tournent automatiquement au
# demarrage (voir infrastructure/config.Load).
#
# Construire (depuis la racine du projet) :
#   docker build -f docker/bookingd/Dockerfile -t poc-hexa-go .
#
# Lancer :
#   docker run -i --rm -p 8080:8080 poc-hexa-go
#
# Adapter entrant CLI (meme binaire, memes ports entrants) :
#   docker run -i --rm poc-hexa-go booking:expire-pending

FROM golang:1.27-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO_ENABLED=0 : binaire statique -> l'image finale peut etre "scratch",
# sans le moindre runtime a embarquer (contrairement a la JVM ou PHP-FPM).
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/bookingd ./cmd/bookingd

FROM scratch

COPY --from=build /out/bookingd /bookingd

EXPOSE 8080
ENTRYPOINT ["/bookingd"]
