FROM golang:1.21-bullseye
RUN apt-get update && apt-get install -y python3 python3-pip
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN pip3 install pandas
RUN go build -o main .
EXPOSE 3000
CMD ["./main"]
