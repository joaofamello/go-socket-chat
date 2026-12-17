package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
)

type Message struct {
	SenderName string
	MessageText string
}

// estrutura que guarda as conexões com o servidor
type ChatGroup struct {
	Connections []net.Conn
}

func main () {
	// sobe o servidor para ouvir na porta 8080
	listener, err := net.Listen("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("Erro ao subir o servidor")
		return
	}

	// fecha o listener após o encerramento do programa
	defer listener.Close()

	// instancia o grupo das conexões com o servidor que vão participar do chat vazio
	chatGroup := &ChatGroup{
		Connections: []net.Conn{},
	}

	
	fmt.Println("Servidor rodando na porta 8080")

	for {
		// faz com que o servidor aceite as conexões com ele
		connection, err := listener.Accept()
		if err != nil {
			fmt.Println("Erro ao aceitar a conexão")
			return
		}

		// caso a connection seja diferente de nil, adiciona o cliente na lista de conexões
		chatGroup.Connections = append(chatGroup.Connections, connection)
		go handleConnection(connection, chatGroup)
	}
}

func handleConnection(connection net.Conn, chat *ChatGroup) {
	// fecha a conexão uma vez que o programa finalize
	defer connection.Close()

	fmt.Println("Novo cliente conectado")

	// cria um scanner pra ler tudo que o cliente envia a partir da conexão
	scanner := bufio.NewScanner(connection)

	// fica escutando o que o cliente envia
	for scanner.Scan() {
		clientMsg := scanner.Text()
		fmt.Println("Mensagem recebida: " + clientMsg)

		message, err := FromJsonString(clientMsg)
		if err != nil {
			return
		}

		fmt.Printf("Mensagem recebida do usuário: [%s] - Mensagem [%s]\n", message.SenderName, message.MessageText)

		for _, userConn := range chat.Connections {

			if userConn == connection {
				continue
			}
			
			fmt.Printf("Mensagem [%s] - enviada para [%s]\n", message.MessageText, userConn.RemoteAddr())
			_, err = userConn.Write([]byte(message.ToJsonString()))
			if err != nil {
				fmt.Println("Erro ao enviar a mensagem ao cliente.\n")
				break
			}
		}
		
	}
}

func FromJsonString(data string) (Message, error) {
	var message Message

	if len(data) <= 0 {
		return Message{}, fmt.Errorf("invalid data")
	}

	// essa função recebe algum dado em formato de bytes e converte para JSON e armazena no ponteiro &message
	err := json.Unmarshal([]byte(data), &message)
	if err != nil {
		return Message{}, fmt.Errorf("invalid data")
	}

	return message, nil
}

func (m Message) ToJsonString() string {
	data, err := json.Marshal(m)
	if err != nil {
		return ""
	}

	return fmt.Sprintf("%s\n", string(data))
}