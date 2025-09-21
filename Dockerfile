FROM golang:1.25
WORKDIR /app
COPY . .
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /sms-reminders
CMD ["/sms-reminders"]