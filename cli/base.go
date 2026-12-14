package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/qa3boos/tap/client"
)

func InitiateCLI(port int) {
	con, err := client.InitiateClient(port)
	if err != nil {
		fmt.Println("Error Initiating client:\n", err)
	}
	defer con.Close()

	reader := bufio.NewReader(con)
	response, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Print(response)
	}
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if scanner.Scan() {
			if len(scanner.Text()) > 1024 {
				fmt.Print("Error, messages can't be longer than 1024 characters")
				continue
			}
			msg := strings.TrimSpace(scanner.Text()) + "\n"
			response, err := client.SendMsg(con, msg)
			if err != nil {
				fmt.Println(err)
			}
			fmt.Print(response)
			if response == "OK bye\n" {
				break
			}
		}
		if err = scanner.Err(); err != nil {
			fmt.Println(err)
		}
	}
}
