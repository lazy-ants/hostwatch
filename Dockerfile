FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/hostwatch ./cmd/hostwatch

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/hostwatch /hostwatch
ENTRYPOINT ["/hostwatch"]
