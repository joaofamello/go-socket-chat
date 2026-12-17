package main

import (
	"bufio"
	"client/ui"
	"fmt"
	"net"
	"os"

	tea "charm.land/bubbletea/v2"
)

func main() {

	// estabelece uma conexão com o servidor da porta 8080
	serverConnection, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("Erro ao se conectar ao servidor")
		return
	}

	// fecha a conexão com o servidor após o fim do programa
	defer serverConnection.Close()
	
	var user string
	fmt.Println("Escreva o seu nome para entrar no chat: ")
	userNameInput := bufio.NewScanner(os.Stdin)
	if userNameInput.Scan() {
		user = userNameInput.Text()
	}

	model := ui.InitModel(serverConnection, user)
	p := tea.NewProgram(model)

	// função assincrona que envia a mensagem para o servidor
	go func() {
		serverScanner := bufio.NewScanner(serverConnection)

		// fica recebendo as mensagens que o cliente quer enviar ao servidor
		for serverScanner.Scan() {
			text := serverScanner.Text()
			message, _ := ui.FromJsonString(text)

			p.Send(message)
		}
	}()

	if _, err := p.Run(); err != nil {
		fmt.Println("Erro ao inicializar UI")
		return
	}
}
