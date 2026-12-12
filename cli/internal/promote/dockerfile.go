package promote

import (
	"os"
	"path/filepath"
	"strings"
)

func nodeTooling(pkg string) (install, runner, pnpmLine string) {
	install, runner = "npm install", "npm"
	switch pkg {
	case "pnpm":
		install, runner, pnpmLine = "pnpm install", "pnpm", "RUN npm install -g pnpm"
	case "yarn":
		install, runner = "yarn install", "yarn"
	}
	return
}

func viteDockerfile(pkg string) string {
	install, runner, pnpm := nodeTooling(pkg)
	return `# Build stage
FROM node:20-alpine AS builder

WORKDIR /app

# Copy package files
COPY package*.json ./
` + pnpm + `
RUN ` + install + ` --frozen-lockfile

# Copy source
COPY . .

# Build
RUN ` + runner + ` run build

# Production stage
FROM nginx:alpine

# Copy built files
COPY --from=builder /app/dist /usr/share/nginx/html

# Copy nginx config
RUN echo 'server { \
    listen 3000; \
    server_name localhost; \
    root /usr/share/nginx/html; \
    index index.html; \
    location / { \
        try_files $uri $uri/ /index.html; \
    } \
}' > /etc/nginx/conf.d/default.conf

EXPOSE 3000

CMD ["nginx", "-g", "daemon off;"]
`
}

func nestDockerfile(pkg string) string {
	install, runner, pnpm := nodeTooling(pkg)
	return `# Build stage
FROM node:20-alpine AS builder

WORKDIR /app

# Copy package files
COPY package*.json ./
` + pnpm + `
RUN ` + install + ` --frozen-lockfile

# Copy source
COPY . .

# Build
RUN ` + runner + ` run build

# Production stage
FROM node:20-alpine

WORKDIR /app

# Copy built files and dependencies
COPY --from=builder /app/dist ./dist
COPY --from=builder /app/node_modules ./node_modules
COPY --from=builder /app/package*.json ./

# Copy prisma if exists
COPY --from=builder /app/prisma ./prisma 2>/dev/null || true

EXPOSE 3000

CMD ["node", "dist/main.js"]
`
}

func nextDockerfile() string {
	return `# Build stage
FROM node:20-alpine AS builder

WORKDIR /app

# Copy package files
COPY package*.json ./
RUN npm install --frozen-lockfile

# Copy source
COPY . .

# Build
RUN npm run build

# Production stage
FROM node:20-alpine

WORKDIR /app

ENV NODE_ENV=production

# Copy built files
COPY --from=builder /app/.next ./.next
COPY --from=builder /app/node_modules ./node_modules
COPY --from=builder /app/package*.json ./
COPY --from=builder /app/public ./public

EXPOSE 3000

CMD ["npm", "start"]
`
}

func nodeDockerfile(pkg string) string {
	install, runner, pnpm := nodeTooling(pkg)
	return `FROM node:20-alpine

WORKDIR /app

# Copy package files
COPY package*.json ./
` + pnpm + `
RUN ` + install + ` --frozen-lockfile

# Copy source
COPY . .

# Build if build script exists
RUN ` + runner + ` run build 2>/dev/null || true

EXPOSE 3000

CMD ["` + runner + `", "start"]
`
}

// GenerateDockerfile writes dir/Dockerfile for a project type unless one exists (generate_dockerfile).
func (c *Ctx) GenerateDockerfile(dir, kind, service string) bool {
	dir = strings.TrimSuffix(dir, "/")
	if fileExists(c.Path(dir, "Dockerfile")) {
		c.Info("Dockerfile already exists for %s", service)
		return true
	}
	pkg := "npm"
	if fileExists(c.Path(dir, "pnpm-lock.yaml")) {
		pkg = "pnpm"
	} else if fileExists(c.Path(dir, "yarn.lock")) {
		pkg = "yarn"
	}
	var content string
	switch kind {
	case "vite":
		content = viteDockerfile(pkg)
	case "nestjs":
		content = nestDockerfile(pkg)
	case "nextjs":
		content = nextDockerfile()
	case "nodejs":
		content = nodeDockerfile(pkg)
	default:
		c.Warn("Unknown service type: %s", kind)
		return false
	}
	return os.WriteFile(filepath.Join(c.Path(dir), "Dockerfile"), []byte(content), 0o644) == nil
}
