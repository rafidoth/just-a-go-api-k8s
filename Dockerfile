FROM golang:1.25.0


WORKDIR /home
COPY ./ /home

RUN cd /home && go build -o app

CMD ["/home/app"]