FROM golang:1:19 as build

ADD padled /usr/local/bin/
ADD padlectl /usr/local/bin/

ARG PADLE_IMG_VER
ENV PADLE_IMG_VER ${PADLE_IMG_VER:-v0.13}
RUN echo $PADLE_IMG_VER

# Define default command.
CMD ["/usr/local/bin/padled"]
