package main

import (
	"Docker-secrets-demo/handler"
	"log"
	"net/http"
)

func main() {

	/*
		Port specification
	*/
	port := "8080"

	/*
	  The secrets are now available under /var/secrets/ with the
	  filenames being the one injected via the compose.yml file.
	    - This approach is useful if you need to read larger files.
	  The alternative approach is to inject secrets as environment variables.
	    - This approach is useful if you just need short secrets, such as passwords.
	  Both are configured via docker compose.
	  The handlers below show both variants.
	*/
	router := http.NewServeMux()
	router.HandleFunc("/fileaccess", handler.DemoHandlerDirectFileAccess)
	router.HandleFunc("/envvariable", handler.DemoHandlerPathViaEnvVariable)
	log.Println("Service listening on port " + port)
	log.Println("See endpoint '/fileaccess' for direct file access")
	log.Println("See endpoint '/envvariable' for passing secrets via environment variable")
	log.Fatal(http.ListenAndServe(":"+port, router))

}
