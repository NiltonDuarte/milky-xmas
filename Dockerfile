FROM golang:1.26-alpine AS build
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY src ./src
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/milky-bot ./src/cmd/discord \
 && CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/milky-backup ./src/cmd/backup

# CA certificates, time zones, and a user without privileges (65532). No shell.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/ /
COPY tuning.yaml /tuning.yaml
ENV MILKY_TUNING_CONFIG=/tuning.yaml MILKY_GIFT_DB=/data/gifts.sqlite
USER 65532:65532
ENTRYPOINT ["/milky-bot"]
