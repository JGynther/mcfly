FROM golang:1.27 AS build

WORKDIR /src
COPY main.go .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /minecraft main.go

FROM gcr.io/distroless/java25-debian13

# PaperMC 26.4.1 beta 90
ADD --chmod=0644 --checksum=sha256:4fe63c65668d856c61fb827bdeaaad4388b3ef42a5ee7be0b49bf7aebe0dc52d \
    https://fill-data.papermc.io/v1/objects/4fe63c65668d856c61fb827bdeaaad4388b3ef42a5ee7be0b49bf7aebe0dc52d/paper-26.4.1-90.jar \
    /opt/minecraft/paper.jar

COPY config /etc/minecraft/
COPY --from=build /minecraft /minecraft

EXPOSE 25565/tcp
STOPSIGNAL SIGTERM
ENTRYPOINT ["/minecraft"]
