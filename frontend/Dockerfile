FROM node:20-alpine

WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY . .

EXPOSE 5173

ENV VITE_PROXY_TARGET=http://backend:8080

CMD ["npm", "run", "dev"]
