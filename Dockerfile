FROM golang:1.23-alpine3.20 AS builder
WORKDIR /
ADD . .
RUN go build -o bin/merchant_portal /cmd/main.go

FROM alpine:3.20.0
WORKDIR /
ENV ZONEINFO=/zoneinfo.zip
COPY --from=builder /usr/local/go/lib/time/zoneinfo.zip /zoneinfo.zip
COPY --from=builder /config/example_config.yaml /config/config.yaml
COPY --from=builder /internal/constant/query/schemas /internal/constant/query/schemas
COPY --from=builder /tradeweb.public.example.pem /tradeweb.public.example.pem
COPY --from=builder /bin/merchant_portal .
COPY --from=builder /assets/logo.png /assets/logo.png

RUN ["apk","update"]
RUN ["apk","add","bash"]
RUN ["apk","add","lsof"]
RUN ["apk","add","curl"]

HEALTHCHECK --timeout=3s CMD curl --fail http://localhost:8000/metrics || exit 1

ENTRYPOINT [ "./merchant_portal" ]