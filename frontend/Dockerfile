# Stage 1: Build React app
FROM node:22-alpine AS builder

WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY . .
# Empty base URL uses same-origin relative paths (/api/v1/calculate) via Nginx
ENV VITE_API_BASE_URL=""
RUN npm run build

# Stage 2: Serve static assets with Nginx
FROM nginx:1.27-alpine

COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=builder /app/dist /usr/share/nginx/html

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]