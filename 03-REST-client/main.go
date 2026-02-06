package main

import (
	"REST-client/structs"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

/*
This executes the different forms of client-side requests to a REST service.
Note that this requires you to run the previous REST-demo (e.g., as binary or in different IDE instance)
*/
func main() {
	// Selectively comment either one if you want to explore them in isolation
	implicitClientGET()
	explicitClientGET()
	implicitClientPOST()
}

// URL under which the server listens (should be correct if you are running it on the same machine)
const LOCATION_URL = "http://localhost:8080/location"

/*
Example for an explicit client and request specification for a GET request
*/
func explicitClientGET() {

	// Create an explicit request that can be further configured ...
	r, err := http.NewRequest(http.MethodGet, "http://localhost:8080/location", nil)
	if err != nil {
		panic(err)
	}

	// TODO: You can modify the request (e.g., richer header configuration) before sending it.

	// Instantiate explicit client
	c := http.Client{}
	// Close client properly at the end (release sockets)
	defer c.CloseIdleConnections()
	// Perform request with client (client can be reused for multiple requests)
	resp, err := c.Do(r)
	if err != nil {
		log.Println("Error during request execution: ", err)
	}

	// If you need to print the received response 'raw', you can use io.ReadAll().
	// - Should not be used in production code!
	// - r.Body can only be consumed once (since it is a stream). If you use io.ReadAll(), you CANNOT decode it with decode.Decode() afterwards!
	/*res, err3 := io.ReadAll(resp.Body)
	if err3 != nil {
		panic(err3)
	}
	// Exemplary print
	fmt.Println(string(res))*/

	// Decode body of received request
	decoder := json.NewDecoder(resp.Body)

	// Location struct to parse into
	loc := structs.Loc{}

	// Perform actual decoding
	err = decoder.Decode(&loc)
	if err != nil {
		log.Println("Error during json decoding: ", err)
	}

	// TODO: Now you can do anything with the populated struct ...
	// ... for example printing, storing, etc.
	fmt.Println("Now you can access the struct content as usual ...")
	fmt.Println("Name: ", loc.Navn)

	// To support development: Print decoded struct in JSON representation (just for readability; only used during development)
	out, errMarshal := json.MarshalIndent(loc, "", "  ")
	if errMarshal != nil {
		panic(errMarshal)
	}
	
	fmt.Println("Response (pretty-printed) of explicit GET request:", string(out))
}

/*
Example for implicit GET request (client and request are combined)
*/
func implicitClientGET() {

	// Request is immediately executed
	resp, err := http.Get("http://localhost:8080/location")
	if err != nil {
		// Using fatal here to terminate execution; handling depends on context
		// (server should not use controlled termination, not fatal)
		log.Fatalln("Error during request execution: ", err)
		return
	}

	// Prepare decoder and target struct instance
	decoder := json.NewDecoder(resp.Body)
	loc := structs.Loc{}

	// Decode response into target struct
	err = decoder.Decode(&loc)
	if err != nil {
		log.Fatalln("Error during json decoding: ", err)
	}

	// Again, this is just exemplifying pretty printing of the struct as JSON
	// (useful for logging and debugging, not for production!)
	out, errMarshal := json.MarshalIndent(loc, "", "  ")
	if errMarshal != nil {
		log.Fatalln("Error during pretty-printing:", errMarshal)
	}

	fmt.Println("Response (pretty-printed) of implicit GET request:", string(out))
}

func implicitClientPOST() {

	// Create populated struct
	location := structs.Loc{Navn: "Kapp", Postkode: "2849", Land: "Norge", Koordinater: structs.Coords{Lat: 60.71428, Lon: 10.85768}}

	// Encode as JSON (Marshal is used to encode to string, as opposed to some stream (e.g., ResponseWriter)
	encodedStruct, err := json.Marshal(location)
	if err != nil {
		log.Fatalln("Error during json encoding: ", err)
	}

	resp, err := http.Post(LOCATION_URL, "application/json", strings.NewReader(string(encodedStruct)))
	if err != nil {
		panic(err)
	}
	// Close the reader of the body properly
	defer resp.Body.Close()

	// Note: some IDEs will prompt you to handle Close() errors as well, but in practice there is little you can do at that stage
	//       other than printing to console or hard stop the execution (which would like happen anyway).
	//       If you want to handle it, use an unnamed function as shown in the pattern below:
	/*
		defer func(Body io.ReadCloser) {
			err := Body.Close()
			if err != nil {
				// Print to console or log it ...
			}
		}(resp.Body)
	*/

	fmt.Println("Response from POST request:", resp.Status)

}
