FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 go build -o /haddock .

FROM alpine:3
RUN apk add --no-cache ca-certificates
COPY --from=build /haddock /haddock
ENTRYPOINT ["/haddock"]
