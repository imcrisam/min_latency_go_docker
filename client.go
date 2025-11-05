package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"time"
)

const (
	MESSAGE = "ping"
	BUFFER_SIZE = 1024
)

var (
	// HOST y PORT pueden ser sobrescritos por variables de entorno
	HOST = getEnv("SERVER_HOST", "localhost")
	PORT = getEnv("SERVER_PORT", "9999")
	// Variable de entorno para identificar el entorno/región
	ENVIRONMENT = getEnv("ENVIRONMENT", "local")
	// Número de últimas pruebas a mostrar (default: 10)
	SHOW_LAST = getEnvInt("SHOW_LAST_TESTS", 10)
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

type LatencyResult struct {
	attempt int
	latency time.Duration
	success bool
}

func main() {
	// Número de pruebas a realizar
	numTests := 100
	if len(os.Args) > 1 {
		if n, err := strconv.Atoi(os.Args[1]); err == nil {
			numTests = n
		}
	}

	fmt.Printf("🎯 Cliente de prueba de latencia\n")
	fmt.Printf("📡 Conectando a %s:%s\n", HOST, PORT)
	fmt.Printf("🔢 Realizando %d pruebas...\n\n", numTests)

	results := make([]LatencyResult, 0, numTests)
	var totalLatency time.Duration
	successCount := 0

	// Realizar múltiples pruebas (solo mostrar las últimas N)
	for i := 1; i <= numTests; i++ {
		result := measureLatency(i)
		results = append(results, result)
		
		if result.success {
			totalLatency += result.latency
			successCount++
			
			// Mostrar solo las últimas N pruebas
			if i > numTests - SHOW_LAST {
				fmt.Printf("✅ Prueba #%d: %.3f ms (%.0f μs)\n", 
					result.attempt,
					float64(result.latency.Microseconds())/1000.0,
					float64(result.latency.Microseconds()))
			} else if i == numTests - SHOW_LAST {
				fmt.Printf("... (mostrando solo las últimas %d pruebas) ...\n\n", SHOW_LAST)
			}
		} else {
			// Los errores siempre se muestran
			fmt.Printf("❌ Prueba #%d: ERROR\n", result.attempt)
		}

		// Pequeña pausa entre pruebas
		time.Sleep(10 * time.Millisecond)
	}

	// Calcular estadísticas
	if successCount > 0 {
		avgLatency := totalLatency / time.Duration(successCount)
		minLatency := findMin(results)
		maxLatency := findMax(results)

		fmt.Println("\n" + "=================================================================")
		fmt.Printf("📊 RESULTADOS FINALES [%s]\n", ENVIRONMENT)
		fmt.Println("=================================================================")
		fmt.Printf("✓ Pruebas exitosas: %d/%d (%.1f%%)\n", 
			successCount, numTests, float64(successCount)/float64(numTests)*100)
		fmt.Printf("⚡ Latencia promedio: %.3f ms (%.0f μs)\n",
			float64(avgLatency.Microseconds())/1000.0,
			float64(avgLatency.Microseconds()))
		fmt.Printf("🚀 Latencia mínima: %.3f ms (%.0f μs)\n",
			float64(minLatency.Microseconds())/1000.0,
			float64(minLatency.Microseconds()))
		fmt.Printf("🐌 Latencia máxima: %.3f ms (%.0f μs)\n",
			float64(maxLatency.Microseconds())/1000.0,
			float64(maxLatency.Microseconds()))
		
		if avgLatency.Microseconds() < 1000 {
			fmt.Println("\n🎉 ¡OBJETIVO CUMPLIDO! Latencia < 1 ms")
		} else {
			fmt.Println("\n⚠️  Latencia superior a 1 ms")
		}
	} else {
		fmt.Println("\n❌ Todas las pruebas fallaron")
	}
}

func measureLatency(attempt int) LatencyResult {
	result := LatencyResult{attempt: attempt, success: false}

	// Conectar al servidor
	conn, err := net.Dial("tcp", HOST+":"+PORT)
	if err != nil {
		log.Printf("Error al conectar: %v", err)
		return result
	}
	defer conn.Close()

	// Optimizaciones TCP
	if tcpConn, ok := conn.(*net.TCPConn); ok {
		tcpConn.SetNoDelay(true)
		tcpConn.SetReadDeadline(time.Now().Add(1 * time.Second))
		tcpConn.SetWriteDeadline(time.Now().Add(1 * time.Second))
	}

	// INICIAR MEDICIÓN
	startTime := time.Now()

	// Enviar mensaje
	_, err = conn.Write([]byte(MESSAGE))
	if err != nil {
		log.Printf("Error al enviar: %v", err)
		return result
	}

	// Recibir respuesta
	buffer := make([]byte, BUFFER_SIZE)
	n, err := conn.Read(buffer)
	if err != nil {
		log.Printf("Error al recibir: %v", err)
		return result
	}

	// DETENER MEDICIÓN
	endTime := time.Now()
	latency := endTime.Sub(startTime)

	if n > 0 {
		result.latency = latency
		result.success = true
	}

	return result
}

func findMin(results []LatencyResult) time.Duration {
	min := time.Duration(1<<63 - 1) // Max duration
	for _, r := range results {
		if r.success && r.latency < min {
			min = r.latency
		}
	}
	return min
}

func findMax(results []LatencyResult) time.Duration {
	var max time.Duration
	for _, r := range results {
		if r.success && r.latency > max {
			max = r.latency
		}
	}
	return max
}