

package main




import "strings"
import "fmt"
import "bufio"
import "os"







type cliCommand struct {
	name string
	description string
	callback func (*config) error


}

type config struct {
	commands map[string]cliCommand
	Next string
	Previous string
	Args []string
	Pokedex map[string]Pokemon
}




func cleanInput(text string) []string {

	text = strings.ToLower(text)
	newSlice := strings.Fields(text)

	return newSlice
}



func startRepl(cfg *config){
	scanner := bufio.NewScanner(os.Stdin)
	cfg.commands = make(map[string]cliCommand)



	y := cliCommand {
		"exit",
		"Exit the Pokedex" ,
		commandExit,}

	z  := cliCommand {
		"help",
		"Displays a help message",
		commandHelp,
	}

	w := cliCommand {
		"map",
		"Maps the location",
		commandMap,


	}

	x := cliCommand {
		"mapb",
		"Previous map",
		commandMapb,

	}

	mu := cliCommand{
		"explore",
		"Explore a location area",
		commandExplore,
	}

	catch := cliCommand{
		"catch",
		"Catch a pokemon",
		commandCatch,


	}


	cfg.commands["exit"] = y
	cfg.commands["help"] = z
	cfg.commands["map"] = w
	cfg.commands["mapb"] = x
	cfg.commands["explore"] = mu
	cfg.commands["catch"] = catch

	for {



		fmt.Print("Pokedex > ")
		if scanner.Scan() != true {
		break
		}
		input := scanner.Text()
		words := cleanInput(input)
		if len(words) == 0 {
			continue
		}

		val, ok := cfg.commands[words[0]]
		cfg.Args = words[1:]





		if ok == true {
			x := val.callback(cfg)
			if x != nil {
				fmt.Println(x)

			}

		}

		if ok != true {
			fmt.Println("Unknown command")
		}




	}






}
