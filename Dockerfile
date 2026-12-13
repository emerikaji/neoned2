FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY src/go.mod src/go.sum* ./
RUN go mod download

COPY src .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -ldflags="-s -w" -o /out/neoned .

FROM scratch
COPY --from=build /out/neoned /neoned
COPY --from=build /app/web /web
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt

USER 1001:1001
EXPOSE 8080

ENTRYPOINT ["/neoned"]
