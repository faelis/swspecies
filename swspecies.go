package main

import (
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const (
	// ASCII art representing Star Wars, sourced from https://emojicombos.com/star-wars-ascii-art
	ascii = `⠀⠀⠀⠀⠀⠀⠀⠀⠀⣀⣤⣤⣤⣤⣤⣤⣤⣤⣤⣤⣤⣤⣤⣤⣤⣤⣤⣤⣤⠀⢀⣤⣤⣤⣤⣤⣤⣤⠀⠀⠀⠀⢠⣤⣤⣤⣤⣤⣤⣤⣤⣤⣤⣀⠀⠀⠀⠀⠀⠀
⠀⠀⠀⠀⠀⠀⠀⠀⣾⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⠀⣼⣿⣿⣿⣿⣿⣿⣿⣇⠀⠀⠀⢸⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣷⡀⠀⠀⠀⠀
⠀⠀⠀⠀⠀⠀⠀⠀⣿⣿⣿⣿⣿⣟⠛⠛⠛⠛⠛⣿⣿⣿⣿⡟⠛⠛⠛⠛⠛⢠⣿⣿⣿⣿⠿⣿⣿⣿⣿⡀⠀⠀⢸⣿⣿⣿⣿⡏⠉⠉⢉⣿⣿⣿⣿⡇⠀⠀⠀⠀
⠀⠀⠀⠀⠀⠀⠀⠀⠙⢿⣿⣿⣿⣿⣷⡀⠀⠀⠀⣿⣿⣿⣿⡇⠀⠀⠀⠀⠀⣾⣿⣿⣿⡟⠀⢻⣿⣿⣿⣧⠀⠀⢸⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⠟⠀⠀⠀⠀⠀
⣤⣤⣤⣤⣤⣤⣤⣤⣤⣬⣿⣿⣿⣿⣿⣷⠀⠀⠀⣿⣿⣿⣿⡇⠀⠀⠀⠀⢰⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡆⠀⢸⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣧⣤⣤⣤⣤⣤⣤
⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⠏⠀⠀⠀⣿⣿⣿⣿⡇⠀⠀⠀⢀⣿⣿⣿⣿⡿⠿⠿⠿⠿⣿⣿⣿⣿⡀⢸⣿⣿⣿⣿⡇⠙⢿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿
⠿⠿⠿⠿⠿⠿⠿⠿⠿⠿⠿⠿⠟⠛⠁⠀⠀⠀⠀⠿⠿⠿⠿⠇⠀⠀⠀⠸⠿⠿⠿⠟⠀⠀⠀⠀⠀⠻⠿⠿⠿⠇⠸⠿⠿⠿⠿⠇⠀⠀⠙⠛⠿⠿⠿⠿⠿⠿⠿⠿
⢻⣿⣿⣿⣿⡄⢠⣿⣿⣿⣿⣿⡆⠀⣾⣿⣿⣿⡟⠀⢀⣾⣿⣿⣿⣿⣿⣿⡄⠀⠀⠀⠀⣿⣿⣿⣿⣿⣿⣿⣿⣷⣶⣦⣄⠀⠀⠀⠀⣠⣶⣶⣿⣿⣿⣿⣿⣿⣿⣿
⠈⣿⣿⣿⣿⣷⣼⣿⣿⣿⣿⣿⣿⣸⣿⣿⣿⣿⠁⠀⣼⣿⣿⣿⣿⣿⣿⣿⣷⠀⠀⠀⠀⣿⣿⣿⣿⣿⠿⠿⢿⣿⣿⣿⣿⣇⠀⠀⣸⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿
⠀⢸⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡏⠀⢠⣿⣿⣿⣿⠏⢿⣿⣿⣿⣇⠀⠀⠀⣿⣿⣿⣿⣿⣀⣀⣀⣼⣿⣿⣿⡟⠀⠀⢹⣿⣿⣿⣿⣿⣄⠀⠀⠀⠀⠀
⠀⠀⢿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⠀⠀⣾⣿⣿⣿⣟⣀⣸⣿⣿⣿⣿⡀⠀⠀⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡿⠟⠁⠀⠀⠀⠙⢿⣿⣿⣿⣿⣧⠀⠀⠀⠀
⠀⠀⠘⣿⣿⣿⣿⣿⣿⠋⣿⣿⣿⣿⣿⣿⠇⠀⢸⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣧⠀⠀⣿⣿⣿⣿⣿⢿⣿⣿⣿⣿⣿⣶⣶⣶⣶⣶⣶⣾⣿⣿⣿⣿⣿⠇⠀⠀⠀
⠀⠀⠀⢻⣿⣿⣿⣿⡏⠀⢹⣿⣿⣿⣿⡟⠀⢀⣿⣿⣿⣿⡟⠛⠛⠛⠛⣿⣿⣿⣿⡆⠀⣿⣿⣿⣿⣿⠀⠙⢿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⠟⠀⠀⠀⠀
⠀⠀⠀⠈⠉⠉⠉⠉⠀⠀⠀⠉⠉⠉⠉⠁⠀⠈⠉⠉⠉⠉⠀⠀⠀⠀⠀⠉⠉⠉⠉⠉⠀⠉⠉⠉⠉⠉⠀⠀⠀⠉⠉⠉⠉⠉⠉⠉⠉⠉⠉⠉⠉⠉⠁⠀⠀⠀⠀⠀`
)

// List of Star Wars species with their language and homeworld sourced from https://starwars.fandom.com/wiki/Species
var species = []string{
	"Human species speaks Galactic Basic language and live on Coruscant",
	"Droid have no language and no homeworld",
	"Wookie species speaks Shyriiwook language and live on Kashyyyk",
	"Rodian species speaks Galatic Basic language and live on Rodia",
	"Hutt species speaks Huttese language and live on Nal Hutta",
	"Yoda's species and homeworld are unknown",
	"Trandoshan species speaks Dosh language and live on Trandosha",
	"Mon Calamari species speaks Mon Calamarian language and live on Mon Cala",
	"Ewok species speaks Ewokese language and live on Endor",
	"Sullustan species speaks Sullutese language and live on Sullust",
	"Neimodian species speaks Neimoidia language and live on Cato Neimoidia",
	"Gungan species speaks Gungan basic language and live on Naboo",
	"Toydarian species speaks Toydarian language and live on Toydaria",
	"Dug species speaks Dugese language and live on Malastare",
	"Twi'lek species speaks Twi'leki language and live on Ryloth",
	"Aleena species speaks Aleena language and live on Aleen Minor",
	"Vulptereen species speaks vulpterish language and live on Vulpter",
	"Xexto species speaks Xextese language and live on Troiken",
	"Toong species speaks Tundan language and live on Tund",
	"Cerean species speaks Cerean language and live on Cerea",
	"Nautolan species speaks Nautila language and live on Glee Anselm",
	"Zabrak species speaks Zabraki language and live on Iridonia",
	"Tholothian species speaks unknown language and live on Tholoth",
	"Iktotchi species speaks Iktotchese language and live on Iktotch",
	"Quermian species speaks Quermian language and live on Quermia",
	"Kel Dor species speaks Kel Dor language and live on Dorin",
	"Chagrian species speaks Chagria language and live on Champala",
	"Geonosian species speaks Geonosian language and live on Geonosis",
	"Mirialan species speaks Mirialan language and live on Mirial",
	"Clawdite species speaks Clawdite language and live on Zolan",
	"Besalisk species speaks besalisk language and live on Ojom",
	"Kaminoan species speaks Kaminoan language and live on Kamino",
	"Skakoan species speaks Skakoan language and live on Skako",
	"Muun species speaks Muun language and live on Muunilinst",
	"Togruta species speaks Togruti language and live on Shili",
	"Kaleesh species speaks Kaleesh language and live on Kalee",
	"Pau'an species speaks Utapese language and live on Utapau",
}

func main() {
	// Check if the number of arguments is valid
	if len(os.Args) >= 3 {
		usage()
		os.Exit(1)
	}

	// Check if the endpoint is valid
	var endpoint string
	if len(os.Args) == 1 {
		endpoint = "127.0.0.1:8080"
	} else if os.Args[1] == "-h" || os.Args[1] == "--help" || os.Args[1] == "help" {
		usage()
		os.Exit(0)
	} else if ok, err := endpointValidation(os.Args[1]); !ok {
		log.Fatal(err)
	} else {
		endpoint = os.Args[1]
	}

	fmt.Println(ascii)
	log.Println("running on http://" + endpoint)

	// Start the server
	http.HandleFunc("/", SWHandler)
	if err := http.ListenAndServe(endpoint, nil); err != nil {
		log.Fatal(err)
	}
}

func usage() {
	// Print usage
	fmt.Println("usage: swspecies [<ip>:<port>] (default: 127.0.0.1:8080)")
}

func endpointValidation(endpoint string) (bool, error) {
	// Check if the endpoint is valid through regex
	validEndpoint := regexp.MustCompile(`^([0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}|localhost):[0-9]{1,5}$`)
	if !validEndpoint.MatchString(endpoint) {
		return false, errors.New("endpoint must be in the format <ip>:<port>")
	}
	// Check if the ip and port are valid
	ip := strings.Split(endpoint, ":")[0]
	if ip != "localhost" {
		for o := range strings.SplitSeq(ip, ".") {
			octet, err := strconv.Atoi(o)
			if err != nil {
				return false, errors.New("octet must be a integer")
			}
			if octet < 0 || octet > 255 {
				return false, errors.New("ip must be between 0.0.0.0 and 255.255.255.255")
			}
		}
	}
	port, err := strconv.Atoi(strings.Split(endpoint, ":")[1])
	if err != nil {
		return false, errors.New("port must be a integer")
	}
	if port < 1024 || port > 65535 {
		return false, errors.New("port must be between 1024 and 65535")
	}
	return true, nil
}

func SWHandler(w http.ResponseWriter, r *http.Request) {
	// Check if the request method is valid
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		log.Println("Method", r.Method, "not allowed")
		return
	}
	// Check if the request path is valid
	if r.URL.Path != "/" {
		http.Error(w, "Not found", http.StatusNotFound)
		log.Println("Path", r.URL.Path, "not found")
		return
	}

	// Return a random species
	i := rand.IntN(len(species))
	log.Println("request from host", r.RemoteAddr, "on", r.RequestURI, "returning", strings.Join([]string{"\"", species[i], "\""}, ""))
	// io.WriteString(w, ascii+"\n")
	// io.WriteString(w, species[i]+"\n")
	fmt.Fprintf(w, "%s\n", ascii)
	fmt.Fprintf(w, "%s\n", species[i])
}
