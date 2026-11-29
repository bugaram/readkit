FROM golang:1.27-alpine AS build
WORKDIR /src
ARG VERSION=dev
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w -X readkit/internal/core.Version=${VERSION}" -o /out/readkit ./cmd/readkit

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/readkit /readkit
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/readkit"]
