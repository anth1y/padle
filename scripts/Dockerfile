FROM golang:1:19 as build

ADD flockd /usr/local/bin/
ADD flockctl /usr/local/bin/

ARG FLOCK_IMG_VER
ENV FLOCK_IMG_VER ${FLOCK_IMG_VER:-v0.13}
RUN echo $FLOCK_IMG_VER

# Define default command.
CMD ["/usr/local/bin/flockd"]
