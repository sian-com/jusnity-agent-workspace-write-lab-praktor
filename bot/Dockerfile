# 教材用の架空のチャットボット（Go の標準ライブラリだけで作る）
FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/chatbot .

FROM alpine:3.22
RUN adduser -D -H -u 10001 -s /sbin/nologin botuser
COPY --from=build /out/chatbot /usr/local/bin/chatbot
USER 10001
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/chatbot"]
