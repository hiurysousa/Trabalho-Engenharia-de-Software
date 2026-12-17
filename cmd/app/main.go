// Command app exibe um exemplo simples de uso do gerenciador de tarefas.
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"

	"github.com/hiurysousa/Trabalho-Engenharia-de-Software/internal/task"
)

func main() {
	resumo, err := run()
	if err != nil {
		fmt.Println("erro:", err)
		os.Exit(1)
	}

	fmt.Println(resumo)
}

func run() (string, error) {
	tarefa, err := task.New("Apresentar trabalho de Go", task.PriorityHigh, time.Now())
	if err != nil {
		return "", err
	}

	if err = tarefa.Complete(time.Now()); err != nil {
		return "", err
	}

	return fmt.Sprintf("Sessão %s\n - %s", uuid.NewString()[:8], tarefa.Summary()), nil
}
