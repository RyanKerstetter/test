FROM golang:1.22

WORKDIR /app

COPY go.mod ./

RUN go mod download || true

COPY . .

RUN apt-get update && apt-get install -y git && \
    git init && \
    git config --global user.name "Mango User" && \
    git config --global user.email "mango@example.com" \
    && git add -A && \
    git commit -m "pre-edit"