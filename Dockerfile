FROM golang:1.27
RUN apt-get update && apt-get install -y --no-install-recommends sqlite3 && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY . .
RUN go build -o greenport . && chmod +x entrypoint.sh && mkdir /data
ENV GREENPORT_DB=/data/greenport.db
ENV SEED_TEST_DATA=false
CMD ["./entrypoint.sh"]
