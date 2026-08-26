FROM golang:1.26
WORKDIR /src
ENV GOPROXY=off GOSUMDB=off
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .
RUN go build -mod=vendor -o /pigflow ./cmd/pigflow
CMD ["/pigflow"]
