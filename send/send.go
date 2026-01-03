package main 

import(
amqp "github.com/rabbitmq/amqp091-go"
"context"
"log"
"time"

)

func main(){
conn,err := amqp.Dial("amqp://guest:guest@localhost:5672/")
if err != nil {
    panic(err)
}
defer conn.Close()
ch, err := conn.Channel()
if err != nil {
    panic(err)
}
defer ch.Close()
q, err := ch.QueueDeclare(
    "hello", // name
    false,   // durable
    false,   // delete when unused
    false,   // exclusive
    false,   // no-wait
    nil,     // arguments
)

if err != nil {
    panic(err)
}
ctx,cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
body := "Hello World!"
err = ch.PublishWithContext(ctx,
    "",     // exchange
    q.Name, // routing key
    false,  // mandatory
    false,  // immediate
    amqp.Publishing{
        ContentType: "text/plain",
        Body:        []byte(body),
    })
if err != nil {
    panic(err)
}
log.Printf(" [x] Sent %s", body)
}

func failOnError(err error, msg string) {
if err != nil {
    log.Fatalf("%s: %s", msg, err)
}
}