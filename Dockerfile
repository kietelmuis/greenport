FROM golang:1.27
WORKDIR /app
COPY . .
RUN go build -o greenport .
ENV GREENPORT_DB=/data/greenport.db
CMD ["./greenport"]
