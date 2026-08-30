FROM alpine:latest

ADD paddled /usr/local/bin/
ADD padlectl /usr/local/bin/

ARG PADLE_IMG_VER
ENV PADLE_IMG_VER ${PADLE_IMG_VER:-v0.13}
RUN echo $FLOCK_IMG_VER

# Define default command.
CMD ["/usr/local/bin/paddled"]
