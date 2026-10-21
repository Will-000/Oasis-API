FROM golang:1.27

WORKDIR /app

# Add go.sum later
COPY go.mod ./
RUN go mod download

COPY . .
RUN go build -v -o /usr/local/bin/app ./cmd/server

CMD ["app"]
