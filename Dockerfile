# Production image: builds the frontend, then a self-contained Go binary with
# the SPA and tracker embedded, then a minimal runtime. Used for `docker build`.
# Releases use Dockerfile.release instead, which just wraps the prebuilt binary.

# --- Stage 1: frontend (SPA + tracker bundle) ---
FROM node:26.15.1-alpine3.25@sha256:5f34ae846dc28d3666d2929d94301a3cf79ca946c36f467525ee869dfb171e33 AS frontend

RUN npm install -g pnpm@12.31.0
WORKDIR /src
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml .npmrc ./
COPY packages/analytics/package.json packages/analytics/
COPY libs/email-editor/editor/package.json libs/email-editor/editor/
COPY libs/liquid/package.json libs/liquid/
COPY libs/message-links/package.json libs/message-links/
COPY libs/sms/package.json libs/sms/
# pnpm-workspace.yaml's patchedDependencies: the install fails without the patch files.
COPY patches/ patches/

RUN pnpm install --frozen-lockfile
COPY . .
RUN pnpm build:tracker && pnpm build

# --- Stage 2: Go binary with embedded assets ---
FROM golang:1.27.5-alpine3.25@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS gobuild

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Embed targets: the tracker's scripts, all of one build, + built SPA from the frontend stage.
COPY --from=frontend /src/packages/analytics/dist/t.js /src/packages/analytics/dist/display.js /src/packages/analytics/dist/solver.js internal/server/assets/
COPY --from=frontend /src/dist/ internal/server/assets/spa/
ARG VERSION=docker
ARG COMMIT=
ARG DATE=
RUN cp CHANGELOG.md internal/domain/instance/upgradenote/CHANGELOG.md \
    && CGO_ENABLED=0 go build -tags embed_spa,embed_changelog \
    -ldflags "-s -w -X github.com/getsphericon/sphericon/internal/kernel/buildinfo.Version=${VERSION} -X github.com/getsphericon/sphericon/internal/kernel/buildinfo.Commit=${COMMIT} -X github.com/getsphericon/sphericon/internal/kernel/buildinfo.Date=${DATE}" \
    -o /sphericon ./cmd/sphericon

# --- Stage 3: the runtime files scratch lacks ---
FROM alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e AS rootfs
RUN apk add --no-cache ca-certificates tzdata \
    && mkdir -p /rootfs/etc/ssl/certs /rootfs/usr/share \
    && cp /etc/ssl/certs/ca-certificates.crt /rootfs/etc/ssl/certs/ \
    && cp -R /usr/share/zoneinfo /rootfs/usr/share/ \
    && mkdir -m 1777 /rootfs/tmp \
    && mkdir -p /rootfs/var/lib/sphericon/uploads \
    && mkdir -m 700 /rootfs/var/lib/sphericon/keys

# --- Stage 4: runtime ---
# scratch: no shell and no package manager, only the static binary (CGO_ENABLED=0), the CA roots
# for outbound TLS, the zoneinfo a TZ setting reads, an empty /tmp and the directories of uploads and keys.
FROM scratch
COPY LICENSE LICENSING.md /usr/share/licenses/sphericon/
COPY packages/analytics/LICENSE /usr/share/licenses/sphericon/packages/analytics/
COPY --from=rootfs /rootfs/ /
# The directories the volumes of uploaded pictures (compose.yaml) and of the Instance's own keys
# (SPHERICON_DATA_DIR) mount on: a new volume takes its owner, so the unprivileged process can write
# there.
COPY --from=rootfs --chown=10001:10001 /rootfs/var/lib/sphericon /var/lib/sphericon
COPY --from=gobuild /sphericon /usr/local/bin/sphericon
# Run unprivileged from an empty directory, never as root in /.
WORKDIR /app
USER 10001:10001
# Containers are production deployments: enforce the strict secret checks by default.
ENV SPHERICON_ENV=production
EXPOSE 3000
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD ["sphericon", "healthcheck"]
ENTRYPOINT ["sphericon"]
