FROM docker.io/library/golang:1-alpine AS server-builder
RUN apk add upx
WORKDIR /build
ENV GO111MODULE=on
ENV PATH=$PATH:$GOPATH/bin
RUN go install github.com/dmarkham/enumer@latest
RUN go install github.com/swaggo/swag/cmd/swag@latest
COPY . .
RUN go generate ./...
RUN swag init -g server.go
RUN go build -v -ldflags="-s -w" -o portfolio
RUN upx -9 -k portfolio

FROM docker.io/library/node:26-alpine AS ui-builder
WORKDIR /build
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build
RUN npm prune --omit=dev

FROM docker.io/library/node:26-alpine
WORKDIR /srv/portfolio
COPY --from=server-builder /build/portfolio /bin/portfolio
COPY --from=ui-builder /build/dist ./dist
COPY --from=ui-builder /build/node_modules ./node_modules
COPY package.json ssr-server.mjs ./
CMD ["/bin/portfolio"]
