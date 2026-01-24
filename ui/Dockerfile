# Build stage
FROM node:20-alpine AS builder

WORKDIR /app

# Copy package files
COPY package*.json ./

# Install dependencies
RUN npm ci

# Copy source code
COPY . .

# Build the application
RUN npm run build

# Production stage
FROM nginx:alpine

# Copy custom nginx config
COPY nginx.conf /etc/nginx/conf.d/default.conf

# Copy built assets from builder
COPY --from=builder /app/dist /usr/share/nginx/html

# Add non-root user
RUN addgroup -g 1000 litegate && \
    adduser -u 1000 -G litegate -s /bin/sh -D litegate && \
    chown -R litegate:litegate /usr/share/nginx/html && \
    chown -R litegate:litegate /var/cache/nginx && \
    chown -R litegate:litegate /var/log/nginx && \
    touch /var/run/nginx.pid && \
    chown -R litegate:litegate /var/run/nginx.pid

# Expose port
EXPOSE 80

# Health check
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD wget -q --spider http://localhost:80/ || exit 1

# Start nginx
CMD ["nginx", "-g", "daemon off;"]
