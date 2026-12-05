FROM node:22-alpine AS assets
WORKDIR /app
RUN corepack enable
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY . .
RUN pnpm build

FROM golang:1.27-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=assets /app/public/build ./public/build
RUN CGO_ENABLED=0 go build -o /app/server .

FROM alpine:3.22
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata
COPY --from=build /app/server ./server
COPY --from=build /app/database ./database
COPY --from=build /app/resources ./resources
COPY --from=build /app/bootstrap ./bootstrap
COPY --from=build /app/public ./public
ENV APP_ENV=production APP_DEBUG=false SERVER_HOST=0.0.0.0 SERVER_PORT=8000 PORT=8000
CMD ["./server"]
