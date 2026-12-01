FROM nginx:stable-alpine
ENV BLOG_API_PORT=8080
COPY default.conf.template /etc/nginx/templates/default.conf.template
COPY public/ /usr/share/nginx/html/
