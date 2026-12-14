package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/qa3boos/tap/client"
)

func InitiateCLI(port int) (err error) {
	con, err := client.InitiateClient(port)
	if err != nil {
		return
	}
	fmt.Println("Client: Connected")
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Client> ")
		if scanner.Scan() {
			msg := strings.TrimSpace(scanner.Text()) + "\n"
			response, err := client.SendMsg(con, msg)
			if err != nil {
				return err
			}
			fmt.Print(response)
		}
	}
	scanner.Err()
	return err
}
