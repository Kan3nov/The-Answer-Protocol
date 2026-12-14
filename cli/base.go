package cliclient

import (
	"bufio"
	"fmt"
	"os"

	"github.com/qa3boos/tap/client"
)

func InitiateCLI(port int) (err error) {
	con, err := client.InitiateClient(port)
	if err != nil {
		return
	}
	scanner := bufio.NewScanner(os.Stdin)
	for {
		if scanner.Scan() {
			msg := scanner.Text()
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
