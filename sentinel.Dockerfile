FROM redis:7-alpine

RUN mkdir -p /data && chown redis:redis /data

COPY sentinel.conf /data/sentinel.conf
RUN chown redis:redis /data/sentinel.conf

COPY start-sentinel.sh /usr/local/bin/
RUN chmod +x /usr/local/bin/start-sentinel.sh

USER redis
ENTRYPOINT []
CMD ["/usr/local/bin/start-sentinel.sh"]
