package main

import (
	"context"
	"fmt"
	"time"
)

func contextoWithCancel() {
	// Contexto para cancelar un proceso/rutina de forma manual
	ctx, cancel := context.WithCancel(context.Background())

	go func(ctx context.Context) {
		for {
			select {
			case <-ctx.Done():
				fmt.Println("Tiempo agotado")
				return
			default:
				fmt.Println("Trabajando ....") // Simulacion de trabajo que toma tiempo
				time.Sleep(500 * time.Millisecond)
			}
		}
	}(ctx)

	time.Sleep(2 * time.Second) // Simulacion de trabajo en el flujo principal

	cancel() // Se cancela el contexto y se cancela la rutina

	time.Sleep(1 * time.Second)
}

func contextoWithTimeout() {
	// Contexto para cancelar un proceso/rutina despues de un tiempo.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)

	defer cancel()

	done := make(chan string)

	go func() {
		time.Sleep(3 * time.Second)
	}()

	select {
	case <-ctx.Done():
		fmt.Println("Tiempo agotado", ctx.Err())
	case resultado := <-done:
		fmt.Println("Resultado:", resultado)
	}
}

func ejemploConComando() {
	// Un ejemplo para detener la ejecucion de un comando
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "sleep", "5") // Ejemplo de comando que tarda mucho tiempo

	err := cmd.Run()

	if err != nil {
		fmt.Println("Comando cancelado:", err)
	} else {
		fmt.Println("Comando finalizado con éxito")
	}
}

func contextoWithValue() {
	padre := context.WithValue(context.Background(), "key", "value")

	ctx := context.WithValue(padre, "userId", 1)

	fmt.Println("Value found:", ctx.Value("key"))
}

func main() {
	// Llamar al ejemplo
}
