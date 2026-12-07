FROM golang:1.27-alpine AS build
WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -o /volt-server ./cmd/server

FROM alpine:3.21
WORKDIR /app
COPY --from=build /volt-server /usr/local/bin/volt-server
COPY index.html catalog.html product.html cart.html order.html about.html contacts.html compare.html admin.html robots.txt sitemap.xml ./
COPY assets/ assets/
COPY css/ css/
COPY js/ js/
COPY vendor/ vendor/
ENV PORT=8080 DATA_DIR=/data STATIC_DIR=/app
VOLUME /data
EXPOSE 8080
CMD ["volt-server"]
