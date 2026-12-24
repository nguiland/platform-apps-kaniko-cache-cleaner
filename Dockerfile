FROM --platform=$BUILDPLATFORM golang:1.27.0-alpine3.23 AS builder

ARG TARGETOS
ARG TARGETARCH

WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /kaniko-cache-cleaner .

FROM gcr.io/distroless/static-debian12@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=builder /kaniko-cache-cleaner /kaniko-cache-cleaner
ENTRYPOINT ["/kaniko-cache-cleaner"]
