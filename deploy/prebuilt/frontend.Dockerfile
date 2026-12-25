FROM caddy:2.10-alpine
COPY --chmod=0644 Caddyfile /etc/caddy/Caddyfile
COPY dist/ /srv/
EXPOSE 80
