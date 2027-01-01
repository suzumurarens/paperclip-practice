FROM golang:1.27.5@sha256:3e9fdd830830e9c6005d172aefd8a14aa1fd193c9975c6cb244b7810173f6d1a AS go-build
WORKDIR /src
COPY api/go.mod api/main.go api/analyze.go api/web.go ./
RUN CGO_ENABLED=0 go build -trimpath -o /out/api .

FROM rust:1.101.0-alpine@sha256:8d4d01b8a90fa378730b35ca7a07c6dae02c95a3b4ca5e4905807206f26ae997 AS rust-build
WORKDIR /src
COPY text/Cargo.toml text/Cargo.lock ./
COPY text/src ./src
RUN cargo build --release --locked --bin top-words

FROM node:24.24.0@sha256:94e2ee3f505eff24c7ce2b866a6df9285f9652c42c9beefd1070ec3effc13e1f AS web-build
WORKDIR /src
RUN npm install --global pnpm@12.31.0
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/tsconfig.json web/tsconfig.build.json ./
COPY web/src ./src
COPY web/public ./public
RUN pnpm run build

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=go-build --chmod=755 /out/api /api
COPY --from=rust-build --chmod=755 /src/target/release/top-words /top-words
COPY --from=web-build --chmod=755 /src/public/ /web/
COPY --from=web-build --chmod=755 /src/dist/ /web/
ENV TOP_WORDS_BIN=/top-words WEB_DIR=/web
USER 65532:65532
ENTRYPOINT ["/api"]
