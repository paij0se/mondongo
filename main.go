package main

import (
	"log"
	"math/rand"
	"os"
	"os/signal"
	"time"

	"github.com/joho/godotenv"
	"github.com/twilio/twilio-go"
	openapi "github.com/twilio/twilio-go/rest/api/v2010"
)

var frases = []string{
	"Un día a la vez.",
	"La disciplina gana cuando la motivación falla.",
	"Pequeños pasos, grandes resultados.",
	"Hazlo aunque no tengas ganas.",
	"Consistencia > Intensidad.",
	"Tu futuro te está mirando: no lo decepciones.",
	"La acción cura el miedo.",
	"Lo perfecto es enemigo de lo hecho.",
	"Si no te reta, no te cambia.",
	"Hoy suma, aunque sea 1%.",
	"La constancia fabrica suerte.",
	"Tu único rival eres tú de ayer.",
	"Menos excusas, más práctica.",
	"Empieza: el momento perfecto no llega.",
	"La energía sigue a la acción.",
	"Cansado, pero no vencido.",
	"Progreso, no perfección.",
	"La disciplina es amor propio en acción.",
	"Tu hábito te está construyendo.",
	"Hazlo difícil hasta que sea fácil.",
	"Respira, enfócate, ejecuta.",
	"Tu yo del futuro te lo agradecerá.",
	"Las rachas se protegen con un día más.",
	"Ganas o aprendes.",
	"Tu ritmo, tu regla; pero no pares.",
	"Sé el tipo de persona que cumple lo que promete.",
	"Pequeñas victorias diarias.",
	"Cero drama, solo acción.",
	"Si caes siete, levántate ocho.",
	"Hoy es un buen día para empezar.",
}

func sendSMS(client *twilio.RestClient, from, to, body string) error {
	params := &openapi.CreateMessageParams{}
	params.SetFrom(from)
	params.SetTo(to)
	params.SetBody(body)
	_, err := client.Api.CreateMessage(params)
	return err
}

func main() {
	_ = godotenv.Load() // opcional; si no hay .env, usa variables del sistema

	accountSid := os.Getenv("TWILIO_ACCOUNT_SID")
	authToken := os.Getenv("TWILIO_AUTH_TOKEN")
	from := os.Getenv("T_PHONE")
	to := os.Getenv("PHONE")

	client := twilio.NewRestClientWithParams(twilio.ClientParams{
		Username: accountSid,
		Password: authToken,
	})

	// Semilla aleatoria
	rand.New(rand.NewSource(time.Now().UnixNano()))

	// Envío inmediato al iniciar
	msg := frases[rand.Intn(len(frases))]
	if err := sendSMS(client, from, to, msg); err != nil {
		log.Printf("Error enviando SMS inicial: %v", err)
	} else {
		log.Printf("SMS enviado: %q", msg)
	}

	// Ticker cada 24 horas
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	// Manejo de Ctrl+C / SIGTERM para cerrar limpio
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)

	for {
		select {
		case <-ticker.C:
			msg := frases[rand.Intn(len(frases))]
			if err := sendSMS(client, from, to, msg); err != nil {
				log.Printf("Error enviando SMS: %v", err)
			} else {
				log.Printf("SMS enviado: %q", msg)
			}
		case <-quit:
			log.Println("Saliendo…")
			return
		}
	}
}
