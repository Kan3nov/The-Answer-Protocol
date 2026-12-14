package main

/*import (
	"github.com/qa3boos/tap/server"
)*/
import (
	yamlparser "github.com/qa3boos/tap/server/yamlParser"
	"fmt"
)

/*func main() {
	port := 8000
	server.StartServer(port, 2)
}*/


func main(){
	config, err:= yamlparser.LoadConfig("server/config/config.yaml")
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(config.World.Locations["start"].Name)
	fmt.Println(config.Items)
}