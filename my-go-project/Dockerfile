# stage 1

FROM golang:1.22-alpine AS builder

# create a workspace name as /src
WORKDIR /src

# copy the go.mod and the source code into the container
COPY go.mod ./
COPY main.go ./

# compile the code into a single executable file named "my-go-app"
# CGO_ENABLED=0 make sure the file run safely on any linux version

RUN CGO_ENABLED=0 GOOS=linux go build -o my-go-app .


# stage 2

FROM alpine:latest AS runner

COPY --from=builder /src/my-go-app .

EXPOSE 8080

CMD ["./my-go-app"]
