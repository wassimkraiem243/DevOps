FROM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /backend .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /backend /backend
EXPOSE 8080
USER nonroot
ENTRYPOINT ["/backend"]