package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"
)

const (
	// Configuración del servidor
	HOST = "0.0.0.0"
	PORT = "9999"
	BUFFER_SIZE = 1024
	RESPONSE = "respuesta"
)

var (
	// Variable de entorno para identificar el entorno
	ENVIRONMENT = getEnv("ENVIRONMENT", "local")
	// Número de últimas peticiones a mostrar (default: 10)
	SHOW_LAST = getEnvInt("SHOW_LAST_TESTS", 10)
	// Mutex para sincronizar el acceso al contador
	requestMutex sync.Mutex
)

// Helper para leer variables de entorno con valor por defecto
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// Helper para leer variables de entorno numéricas
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func main() {
	// Crear socket TCP
	listener, err := net.Listen("tcp", HOST+":"+PORT)
	if err != nil {
		log.Fatalf("Error al iniciar servidor: %v", err)
	}
	defer listener.Close()

	fmt.Printf("🚀 Servidor de latencia mínima iniciado en %s:%s [%s]\n", HOST, PORT, ENVIRONMENT)
	fmt.Printf("📊 Mostrando solo las últimas %d peticiones\n", SHOW_LAST)
	fmt.Println("⏱️  Esperando conexiones...")

	// Manejo de señales para cierre graceful
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\n🛑 Cerrando servidor...")
		listener.Close()
		os.Exit(0)
	}()

	// Contador de peticiones
	requestCount := 0
	showedLimitMessage := false

	// Loop principal - acepta conexiones
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Error al aceptar conexión: %v", err)
			continue
		}

		// Manejar cada conexión en una goroutine
		go handleConnection(conn, &requestCount, &showedLimitMessage)
	}
}

func handleConnection(conn net.Conn, requestCount *int, showedLimitMessage *bool) {
	defer conn.Close()

	// Optimizaciones TCP
	if tcpConn, ok := conn.(*net.TCPConn); ok {
		// Deshabilitar algoritmo de Nagle para reducir latencia
		tcpConn.SetNoDelay(true)
		// Configurar timeouts
		tcpConn.SetReadDeadline(time.Now().Add(10 * time.Second))
		tcpConn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	}

	buffer := make([]byte, BUFFER_SIZE)
	
	for {
		// Leer datos del cliente
		n, err := conn.Read(buffer)
		if err != nil {
			if err.Error() != "EOF" {
				log.Printf("Error al leer: %v", err)
			}
			return
		}

		if n > 0 {
			// Incrementar contador de forma segura
			requestMutex.Lock()
			*requestCount++
			currentCount := *requestCount
			shouldShowLimitMessage := !*showedLimitMessage && currentCount == SHOW_LAST
			if shouldShowLimitMessage {
				*showedLimitMessage = true
			}
			requestMutex.Unlock()

			timestamp := time.Now().Format("15:04:05.000000")
			received := string(buffer[:n])

			// Mostrar mensaje informativo cuando se alcanza el límite
			if shouldShowLimitMessage && SHOW_LAST > 0 {
				fmt.Printf("\n... (mostrando solo las últimas %d peticiones) ...\n\n", SHOW_LAST)
			}

			// Determinar si se debe mostrar este log
			shouldLog := SHOW_LAST == 0 || currentCount <= SHOW_LAST || currentCount > (currentCount - SHOW_LAST)

			// Registrar la petición recibida (solo si está dentro del límite)
			if shouldLog {
				fmt.Printf("[%s] Petición #%d recibida: %s\n", timestamp, currentCount, received)
			}

			// Responder inmediatamente
			responseTime := time.Now()
			_, err = conn.Write([]byte(RESPONSE))
			if err != nil {
				log.Printf("Error al enviar respuesta: %v", err)
				return
			}

			// Log de respuesta enviada (solo si está dentro del límite)
			if shouldLog {
				fmt.Printf("[%s] Respuesta enviada (latencia servidor: %v)\n", 
					responseTime.Format("15:04:05.000000"),
					time.Since(responseTime))
			}
		}
	}
}