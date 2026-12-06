FROM chromedp/headless-shell:latest

RUN apt-get update && \
    apt-get install -y --no-install-recommends ca-certificates \
    fontconfig \
    fonts-liberation \
    fonts-dejavu \
    fonts-noto \
    fonts-noto-color-emoji && \
    update-ca-certificates && \
    rm -rf /var/lib/apt/lists/*

COPY welcomer-headless-shell/fonts/*.ttf /usr/share/fonts/truetype/custom/
RUN fc-cache -f

CMD ["/headless-shell/run.sh"]

LABEL org.opencontainers.image.source=https://github.com/WelcomerTeam/Welcomer